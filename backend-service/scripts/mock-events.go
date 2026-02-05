package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Tenant represents a tenant with ID and API key
type Tenant struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	APIKey string `json:"api_key"`
}

// Event represents the event payload
type Event struct {
	TenantID  string                 `json:"tenant_id"`
	EventType string                 `json:"event_type"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata"`
}

var eventTypes = []string{
	"user.signup",
	"user.login",
	"payment.processed",
	"payment.failed",
	"subscription.created",
	"subscription.cancelled",
	"order.created",
	"order.shipped",
	"product.viewed",
	"cart.abandoned",
	"email.sent",
	"notification.delivered",
}

var emailDomains = []string{"gmail.com", "yahoo.com", "outlook.com", "company.com"}
var cities = []string{"New York", "San Francisco", "London", "Tokyo", "Berlin", "Paris"}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var countries = []string{"US", "UK", "JP", "DE", "FR", "CA"}
var plans = []string{"free", "pro", "enterprise"}
var paymentMethods = []string{"credit_card", "paypal", "stripe"}

func main() {
	// Get configuration from environment
	tenantsFile := getEnv("TENANTS_FILE", "tenants.json")
	baseURL := getEnv("BASE_URL", "http://localhost:8080")
	ratePerSec := getEnvInt("RATE_PER_SEC", 500) // events per second per tenant
	duration := getEnvInt("DURATION_SEC", 10)    // run for N seconds

	// Load tenants from JSON file
	tenants, err := loadTenants(tenantsFile)
	if err != nil {
		log.Fatalf("Failed to load tenants: %v", err)
	}

	log.Printf("🚀 Starting high-throughput mock event generation...")
	log.Printf("Base URL: %s", baseURL)
	log.Printf("Tenants: %d", len(tenants))
	log.Printf("Rate: %d events/sec per tenant", ratePerSec)
	log.Printf("Duration: %d seconds", duration)
	log.Printf("Expected total: ~%d events\n", len(tenants)*ratePerSec*duration)

	rand.Seed(time.Now().UnixNano())

	// Counters
	var successCount, errorCount int64
	startTime := time.Now()

	// Use worker pool for each tenant
	var wg sync.WaitGroup
	for _, tenant := range tenants {
		wg.Add(1)
		go func(t Tenant) {
			defer wg.Done()
			generateEventsForTenant(baseURL, t.APIKey, t.ID, ratePerSec, duration, &successCount, &errorCount)
		}(tenant)
	}

	// Progress reporter
	done := make(chan bool)
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				elapsed := time.Since(startTime).Seconds()
				success := atomic.LoadInt64(&successCount)
				errors := atomic.LoadInt64(&errorCount)
				rate := float64(success) / elapsed
				log.Printf("📊 Progress: %d sent, %d errors | Rate: %.0f events/sec | Elapsed: %.1fs",
					success, errors, rate, elapsed)
			case <-done:
				return
			}
		}
	}()

	// Wait for all workers to finish
	wg.Wait()
	close(done)

	elapsed := time.Since(startTime)
	success := atomic.LoadInt64(&successCount)
	errors := atomic.LoadInt64(&errorCount)
	actualRate := float64(success) / elapsed.Seconds()

	log.Printf("\n=== Summary ===")
	log.Printf("✅ Successful: %d events", success)
	log.Printf("❌ Failed: %d events", errors)
	log.Printf("⏱️  Duration: %.2f seconds", elapsed.Seconds())
	log.Printf("📈 Actual rate: %.0f events/sec", actualRate)
	log.Printf("🎯 Target rate: %d events/sec", ratePerSec*len(tenants))
}

func loadTenants(filePath string) ([]Tenant, error) {
	log.Printf("📂 Loading tenants from file: %s", filePath)
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read tenants file: %w", err)
	}

	var tenants []Tenant
	if err := json.Unmarshal(data, &tenants); err != nil {
		return nil, fmt.Errorf("failed to parse tenants JSON: %w", err)
	}

	log.Printf("✅ Loaded %d tenant(s)", len(tenants))
	for i, t := range tenants {
		log.Printf("   [%d] ID: %s, Name: %s, APIKey: %s...", i+1, t.ID, t.Name, t.APIKey[:10])
	}

	return tenants, nil
}

func generateEventsForTenant(baseURL, apiKey, tenantID string, ratePerSec, duration int, successCount, errorCount *int64) {
	log.Printf("🎯 Starting event generation for tenant: %s (rate: %d/sec)", tenantID[:8], ratePerSec)

	// Calculate interval between events
	intervalNs := time.Second.Nanoseconds() / int64(ratePerSec)
	ticker := time.NewTicker(time.Duration(intervalNs))
	defer ticker.Stop()

	timeout := time.After(time.Duration(duration) * time.Second)
	eventNum := 0

	for {
		select {
		case <-timeout:
			log.Printf("✅ Completed event generation for tenant %s: %d events sent", tenantID[:8], eventNum)
			return
		case <-ticker.C:
			event := generateRandomEvent(tenantID)
			if err := sendEvent(baseURL, apiKey, event); err != nil {
				atomic.AddInt64(errorCount, 1)
				if eventNum < 5 { // Log first few errors
					log.Printf("❌ Error sending event: %v", err)
				}
			} else {
				atomic.AddInt64(successCount, 1)
				eventNum++
				if eventNum%100 == 0 { // Log every 100 events
					log.Printf("📤 Tenant %s: %d events sent", tenantID[:8], eventNum)
				}
			}
		}
	}
}

func generateRandomEvent(tenantID string) Event {
	eventType := eventTypes[rand.Intn(len(eventTypes))]
	event := Event{
		TenantID:  tenantID,
		EventType: eventType,
		Timestamp: time.Now().UTC(),
		Metadata:  make(map[string]interface{}),
	}

	// Generate metadata based on event type
	switch {
	case strings.HasPrefix(eventType, "user."):
		event.Metadata["user_id"] = fmt.Sprintf("user-%d", rand.Intn(1000))
		event.Metadata["email"] = fmt.Sprintf("user%d@%s", rand.Intn(1000), emailDomains[rand.Intn(len(emailDomains))])
		if eventType == "user.signup" {
			event.Metadata["signup_method"] = []string{"email", "google", "github"}[rand.Intn(3)]
			event.Metadata["country"] = countries[rand.Intn(len(countries))]
			event.Metadata["plan"] = plans[rand.Intn(len(plans))]
		} else if eventType == "user.login" {
			event.Metadata["ip_address"] = fmt.Sprintf("192.168.%d.%d", rand.Intn(256), rand.Intn(256))
			event.Metadata["device"] = []string{"desktop", "mobile", "tablet"}[rand.Intn(3)]
			event.Metadata["browser"] = []string{"chrome", "firefox", "safari"}[rand.Intn(3)]
		}

	case strings.HasPrefix(eventType, "payment."):
		event.Metadata["payment_id"] = fmt.Sprintf("pay-%d", rand.Intn(100000))
		event.Metadata["amount"] = float64(rand.Intn(500)) + rand.Float64()
		event.Metadata["currency"] = "USD"
		event.Metadata["payment_method"] = paymentMethods[rand.Intn(len(paymentMethods))]
		if eventType == "payment.failed" {
			event.Metadata["error_code"] = []string{"insufficient_funds", "card_declined", "expired_card"}[rand.Intn(3)]
		}

	case strings.HasPrefix(eventType, "subscription."):
		event.Metadata["subscription_id"] = fmt.Sprintf("sub-%d", rand.Intn(10000))
		event.Metadata["plan"] = plans[rand.Intn(len(plans))]
		event.Metadata["user_id"] = fmt.Sprintf("user-%d", rand.Intn(1000))
		if eventType == "subscription.created" {
			event.Metadata["billing_cycle"] = []string{"monthly", "yearly"}[rand.Intn(2)]
			event.Metadata["price"] = float64([]int{9, 29, 99}[rand.Intn(3)])
		}

	case strings.HasPrefix(eventType, "order."):
		event.Metadata["order_id"] = fmt.Sprintf("ord-%d", rand.Intn(100000))
		event.Metadata["user_id"] = fmt.Sprintf("user-%d", rand.Intn(1000))
		event.Metadata["total"] = float64(rand.Intn(500)) + rand.Float64()
		event.Metadata["items_count"] = rand.Intn(10) + 1
		if eventType == "order.shipped" {
			event.Metadata["carrier"] = []string{"USPS", "FedEx", "UPS", "DHL"}[rand.Intn(4)]
			event.Metadata["tracking_number"] = fmt.Sprintf("TRACK%d", rand.Intn(1000000))
			event.Metadata["destination"] = cities[rand.Intn(len(cities))]
		}

	case eventType == "product.viewed":
		event.Metadata["product_id"] = fmt.Sprintf("prod-%d", rand.Intn(1000))
		event.Metadata["product_name"] = fmt.Sprintf("Product %d", rand.Intn(100))
		event.Metadata["category"] = []string{"electronics", "clothing", "books", "home"}[rand.Intn(4)]
		event.Metadata["price"] = float64(rand.Intn(500)) + rand.Float64()

	case eventType == "cart.abandoned":
		event.Metadata["cart_id"] = fmt.Sprintf("cart-%d", rand.Intn(10000))
		event.Metadata["user_id"] = fmt.Sprintf("user-%d", rand.Intn(1000))
		event.Metadata["items_count"] = rand.Intn(5) + 1
		event.Metadata["total_value"] = float64(rand.Intn(300)) + rand.Float64()

	case eventType == "email.sent":
		event.Metadata["email_id"] = fmt.Sprintf("email-%d", rand.Intn(100000))
		event.Metadata["recipient"] = fmt.Sprintf("user%d@%s", rand.Intn(1000), emailDomains[rand.Intn(len(emailDomains))])
		event.Metadata["template"] = []string{"welcome", "receipt", "password_reset", "notification"}[rand.Intn(4)]
		event.Metadata["provider"] = []string{"sendgrid", "mailgun", "ses"}[rand.Intn(3)]

	case eventType == "notification.delivered":
		event.Metadata["notification_id"] = fmt.Sprintf("notif-%d", rand.Intn(100000))
		event.Metadata["user_id"] = fmt.Sprintf("user-%d", rand.Intn(1000))
		event.Metadata["channel"] = []string{"push", "email", "sms"}[rand.Intn(3)]
		event.Metadata["title"] = []string{"New message", "Order update", "Payment received"}[rand.Intn(3)]
	}

	return event
}

func sendEvent(baseURL, apiKey string, event Event) error {
	url := fmt.Sprintf("%s/api/v1/events", baseURL)

	jsonData, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		var errMsg map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errMsg)
		return fmt.Errorf("API returned status %d: %v", resp.StatusCode, errMsg)
	}

	return nil
}

func getAPIKeys() []string {
	apiKeysStr := os.Getenv("API_KEYS")
	if apiKeysStr == "" {
		return nil
	}

	keys := strings.Split(apiKeysStr, ",")
	result := make([]string, 0, len(keys))
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key != "" {
			result = append(result, key)
		}
	}
	return result
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := fmt.Sscanf(value, "%d", &defaultValue); err == nil && intVal == 1 {
			return defaultValue
		}
	}
	return defaultValue
}
