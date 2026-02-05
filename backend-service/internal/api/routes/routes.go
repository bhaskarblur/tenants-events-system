package routes

import (
	"virallens/internal/api/handlers"
	"virallens/internal/api/middlewares"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all API routes
func SetupRoutes(
	router *gin.Engine,
	tenantHandler *handlers.TenantHandler,
	eventHandler *handlers.EventHandler,
	webhookHandler *handlers.WebhookHandler,
	websocketHandler *handlers.WebSocketHandler,
	authMiddleware gin.HandlerFunc,
	rateLimitMiddleware gin.HandlerFunc,
) {
	// Apply CORS middleware globally
	router.Use(middlewares.CORSMiddleware())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// API v1 group
	api := router.Group("/api/v1")
	{
		// Public tenant routes
		api.POST("/tenants", tenantHandler.CreateTenant)
		api.GET("/tenants", tenantHandler.ListTenants)
		api.POST("/login", tenantHandler.Login) // Login endpoint

		// WebSocket route (requires auth but NOT rate limiting)
		wsProtected := api.Group("")
		wsProtected.Use(authMiddleware)
		{
			wsProtected.GET("/ws", websocketHandler.HandleWebSocket)
		}

		// Protected routes (require API key and rate limiting)
		protected := api.Group("")
		protected.Use(authMiddleware)
		protected.Use(rateLimitMiddleware)
		{
			// Event routes
			protected.POST("/events", eventHandler.IngestEvent)
			protected.GET("/events", eventHandler.GetEvents)

			// Webhook routes
			protected.POST("/webhooks", webhookHandler.CreateWebhook)
			protected.GET("/webhooks", webhookHandler.ListWebhooks)
			protected.DELETE("/webhooks/:id", webhookHandler.DeleteWebhook)
		}
	}
}
