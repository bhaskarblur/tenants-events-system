package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"virallens/internal/api"
	"virallens/internal/config"
	"virallens/internal/llm"
	"virallens/internal/services"
	"virallens/internal/webhook"
	"virallens/pkg/postgres"
	"virallens/pkg/redis"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	_ = godotenv.Load()

	// Load configuration
	cfg := config.Load()

	// Initialize database with connection pooling
	pgCfg := postgres.DefaultConfig(cfg.DatabaseURL)
	db, err := postgres.NewClient(pgCfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := postgres.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Redis with connection pooling
	redisCfg := redis.DefaultConfig(cfg.RedisURL)
	redisClient, err := redis.NewClient(redisCfg)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	// Initialize PubSub (needed for SSE real-time streaming)
	ps := redis.NewPubSub(redisClient)

	// Initialize rate limiter service
	limiter := services.NewRateLimitService(redisClient, cfg.RateLimitRequests, cfg.RateLimitWindow)

	// Initialize webhook manager
	webhookMgr := webhook.NewManager(db)
	go webhookMgr.Start(context.Background(), ps)

	// Initialize summarization service (Gemini)
	var llmClient llm.Client
	if cfg.GeminiKey != "" {
		llmClient = services.NewSummarizationService(cfg.GeminiKey, cfg.GeminiModel)
	}

	// Initialize API server
	server := api.NewServer(cfg, db, ps, limiter, webhookMgr, llmClient)

	// Start server
	go func() {
		log.Printf("Starting server on :%s", cfg.Port)
		if err := server.Start(); err != nil {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
