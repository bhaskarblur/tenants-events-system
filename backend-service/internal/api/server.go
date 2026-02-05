package api

import (
	"context"
	"database/sql"
	"net/http"
	"virallens/internal/api/handlers"
	"virallens/internal/api/middlewares"
	"virallens/internal/api/routes"
	"virallens/internal/config"
	"virallens/internal/llm"
	"virallens/internal/pubsub"
	"virallens/internal/repository"
	"virallens/internal/webhook"

	"github.com/gin-gonic/gin"
)

type Server struct {
	router     *gin.Engine
	config     *config.Config
	server     *http.Server
	webhookMgr *webhook.Manager
}

func NewServer(
	cfg *config.Config,
	db *sql.DB,
	ps pubsub.PubSub,
	limiter middlewares.RateLimiter,
	webhookMgr *webhook.Manager,
	llmClient llm.Client,
) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", cfg.FrontendURL)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-API-Key")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Initialize repositories
	tenantRepo := repository.NewTenantRepository(db)
	eventRepo := repository.NewEventRepository(db)
	webhookRepo := repository.NewWebhookRepository(db)

	// Initialize handlers
	tenantHandler := handlers.NewTenantHandler(tenantRepo)
	eventHandler := handlers.NewEventHandler(eventRepo, llmClient)
	webhookHandler := handlers.NewWebhookHandler(webhookRepo)
	websocketHandler := handlers.NewWebSocketHandler(eventRepo)

	// Initialize middlewares
	authMiddleware := middlewares.AuthMiddleware(tenantRepo)
	rateLimitMiddleware := middlewares.RateLimitMiddleware(limiter)

	// Setup routes
	routes.SetupRoutes(
		router,
		tenantHandler,
		eventHandler,
		webhookHandler,
		websocketHandler,
		authMiddleware,
		rateLimitMiddleware,
	)

	return &Server{
		router:     router,
		config:     cfg,
		webhookMgr: webhookMgr,
	}
}

func (s *Server) Start() error {
	s.server = &http.Server{
		Addr:    ":" + s.config.Port,
		Handler: s.router,
	}
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.server != nil {
		return s.server.Shutdown(ctx)
	}
	return nil
}
