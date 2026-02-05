package webhook

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
	"virallens/internal/models"
	"virallens/internal/pubsub"
	"virallens/internal/repository"
)

const (
	maxRetries       = 3
	maxWorkers       = 10
	jobQueueSize     = 1000
	requestTimeout   = 10 * time.Second
	circuitThreshold = 5
	circuitResetTime = 60 * time.Second
)

// Job represents a webhook delivery job
type Job struct {
	Webhook   *models.Webhook
	Event     *models.Event
	Retries   int
	CreatedAt time.Time
}

// CircuitBreaker tracks webhook endpoint health
type CircuitBreaker struct {
	mu              sync.RWMutex
	failures        map[string]int
	lastFailureTime map[string]time.Time
	isOpen          map[string]bool
}

func newCircuitBreaker() *CircuitBreaker {
	return &CircuitBreaker{
		failures:        make(map[string]int),
		lastFailureTime: make(map[string]time.Time),
		isOpen:          make(map[string]bool),
	}
}

func (cb *CircuitBreaker) recordSuccess(url string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	cb.failures[url] = 0
	cb.isOpen[url] = false
}

func (cb *CircuitBreaker) recordFailure(url string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	cb.failures[url]++
	cb.lastFailureTime[url] = time.Now()
	
	if cb.failures[url] >= circuitThreshold {
		cb.isOpen[url] = true
		log.Printf("[Circuit Breaker] Opened circuit for %s after %d failures", url, cb.failures[url])
	}
}

func (cb *CircuitBreaker) canAttempt(url string) bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	
	if !cb.isOpen[url] {
		return true
	}
	
	// Check if circuit should be reset
	if time.Since(cb.lastFailureTime[url]) > circuitResetTime {
		cb.mu.RUnlock()
		cb.mu.Lock()
		cb.isOpen[url] = false
		cb.failures[url] = 0
		cb.mu.Unlock()
		cb.mu.RLock()
		
		log.Printf("[Circuit Breaker] Reset circuit for %s", url)
		return true
	}
	
	return false
}

// Manager manages webhook delivery with worker pool and retry logic
type Manager struct {
	webhookRepo    *repository.WebhookRepository
	jobQueue       chan *Job
	circuitBreaker *CircuitBreaker
	wg             sync.WaitGroup
	ctx            context.Context
	cancel         context.CancelFunc
	httpClient     *http.Client
}

// NewManager creates a new webhook manager
func NewManager(db *sql.DB) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &Manager{
		webhookRepo:    repository.NewWebhookRepository(db),
		jobQueue:       make(chan *Job, jobQueueSize),
		circuitBreaker: newCircuitBreaker(),
		ctx:            ctx,
		cancel:         cancel,
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
	}
}

// Start starts the webhook manager with worker pool
func (m *Manager) Start(ctx context.Context, ps pubsub.PubSub) {
	// Start workers (fan-out)
	for i := 0; i < maxWorkers; i++ {
		m.wg.Add(1)
		go m.worker(i)
	}
	
	// Subscribe to events and enqueue jobs
	sub := ps.Subscribe(ctx, "events")
	defer sub.Close()
	
	ch := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			m.Shutdown()
			return
		case <-m.ctx.Done():
			return
		case msg := <-ch:
			var event models.Event
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				log.Printf("[Webhook Manager] Failed to unmarshal event: %v", err)
				continue
			}
			
			go m.enqueueJobs(&event)
		}
	}
}

// enqueueJobs finds matching webhooks and creates jobs
func (m *Manager) enqueueJobs(event *models.Event) {
	webhooks, err := m.webhookRepo.GetMatchingWebhooks(event.TenantID, event.EventType)
	if err != nil {
		log.Printf("[Webhook Manager] Failed to get webhooks: %v", err)
		return
	}
	
	for _, webhook := range webhooks {
		job := &Job{
			Webhook:   webhook,
			Event:     event,
			Retries:   0,
			CreatedAt: time.Now(),
		}
		
		select {
		case m.jobQueue <- job:
			// Job enqueued successfully
		default:
			log.Printf("[Webhook Manager] Job queue full, dropping webhook for %s", webhook.URL)
		}
	}
}

// worker processes jobs from the queue (fan-out pattern)
func (m *Manager) worker(id int) {
	defer m.wg.Done()
	
	log.Printf("[Worker %d] Started", id)
	
	for {
		select {
		case <-m.ctx.Done():
			log.Printf("[Worker %d] Shutting down", id)
			return
		case job := <-m.jobQueue:
			m.processJob(id, job)
		}
	}
}

// processJob attempts to deliver a webhook with retry logic
func (m *Manager) processJob(workerID int, job *Job) {
	webhook := job.Webhook
	event := job.Event
	
	// Check circuit breaker
	if !m.circuitBreaker.canAttempt(webhook.URL) {
		log.Printf("[Worker %d] Circuit breaker open for %s, skipping", workerID, webhook.URL)
		return
	}
	
	// Attempt delivery with retries
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 1s, 2s, 4s
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			log.Printf("[Worker %d] Retry %d/%d for %s after %v", workerID, attempt, maxRetries, webhook.URL, backoff)
			time.Sleep(backoff)
		}
		
		success, err := m.deliver(workerID, webhook, event)
		if success {
			m.circuitBreaker.recordSuccess(webhook.URL)
			log.Printf("[Worker %d] ✓ Delivered webhook to %s (attempt %d)", workerID, webhook.URL, attempt+1)
			return
		}
		
		log.Printf("[Worker %d] ✗ Failed to deliver webhook to %s (attempt %d/%d): %v", 
			workerID, webhook.URL, attempt+1, maxRetries+1, err)
		
		// If this is the last attempt, record failure
		if attempt == maxRetries {
			m.circuitBreaker.recordFailure(webhook.URL)
		}
	}
	
	log.Printf("[Worker %d] Permanently failed to deliver webhook to %s after %d attempts", 
		workerID, webhook.URL, maxRetries+1)
}

// deliver attempts a single webhook delivery
func (m *Manager) deliver(workerID int, webhook *models.Webhook, event *models.Event) (bool, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return false, fmt.Errorf("failed to marshal event: %w", err)
	}
	
	req, err := http.NewRequest("POST", webhook.URL, bytes.NewBuffer(payload))
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Event-Type", event.EventType)
	req.Header.Set("X-Tenant-ID", event.TenantID)
	req.Header.Set("X-Event-ID", event.ID)
	req.Header.Set("User-Agent", "Virallens-Webhook/1.0")
	
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	
	// Success: 2xx status codes
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return true, nil
	}
	
	return false, fmt.Errorf("non-2xx status code: %d", resp.StatusCode)
}

// Shutdown gracefully shuts down the manager
func (m *Manager) Shutdown() {
	log.Println("[Webhook Manager] Initiating graceful shutdown...")
	
	// Close job queue
	close(m.jobQueue)
	
	// Cancel context to signal workers
	m.cancel()
	
	// Wait for all workers to finish with timeout
	done := make(chan struct{})
	go func() {
		m.wg.Wait()
		close(done)
	}()
	
	select {
	case <-done:
		log.Println("[Webhook Manager] All workers shut down gracefully")
	case <-time.After(30 * time.Second):
		log.Println("[Webhook Manager] Shutdown timeout, forcing exit")
	}
}

// Stats returns webhook delivery statistics
func (m *Manager) Stats() map[string]interface{} {
	m.circuitBreaker.mu.RLock()
	defer m.circuitBreaker.mu.RUnlock()
	
	openCircuits := 0
	for _, open := range m.circuitBreaker.isOpen {
		if open {
			openCircuits++
		}
	}
	
	return map[string]interface{}{
		"queue_size":     len(m.jobQueue),
		"queue_capacity": jobQueueSize,
		"workers":        maxWorkers,
		"open_circuits":  openCircuits,
	}
}
