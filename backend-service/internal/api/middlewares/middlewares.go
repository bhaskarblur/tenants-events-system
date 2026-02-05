package middlewares

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"virallens/internal/models"
	"virallens/internal/repository"

	"github.com/gin-gonic/gin"
)

// RateLimiter interface for rate limiting services
type RateLimiter interface {
	CheckLimit(ctx context.Context, tenantID string) (int, error)
	GetRemaining(ctx context.Context, tenantID string) int
}

// AuthMiddleware validates API keys and sets tenant context
func AuthMiddleware(tenantRepo *repository.TenantRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check header first, then query parameter (for SSE)
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			apiKey = c.Query("api_key")
		}

		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "API key required"})
			c.Abort()
			return
		}

		tenant, err := tenantRepo.GetByAPIKey(apiKey)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid API key"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate API key"})
			}
			c.Abort()
			return
		}

		c.Set("tenant", tenant)
		c.Next()
	}
}

// RateLimitMiddleware checks rate limits per tenant using the new service
func RateLimitMiddleware(limiter RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenant, exists := c.Get("tenant")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		tenantID := tenant.(*models.Tenant).ID

		remaining, err := limiter.CheckLimit(c.Request.Context(), tenantID)
		if err != nil {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Rate limit exceeded"})
			c.Abort()
			return
		}

		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
		c.Next()
	}
}

// CORSMiddleware handles CORS headers
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-API-Key")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
