package handlers

import (
	"net/http"
	"virallens/internal/api/dtos"
	"virallens/internal/models"
	"virallens/internal/repository"

	"github.com/gin-gonic/gin"
)

type WebhookHandler struct {
	webhookRepo *repository.WebhookRepository
}

func NewWebhookHandler(webhookRepo *repository.WebhookRepository) *WebhookHandler {
	return &WebhookHandler{webhookRepo: webhookRepo}
}

func (h *WebhookHandler) CreateWebhook(c *gin.Context) {
	tenant := c.MustGet("tenant").(*models.Tenant)

	var req dtos.CreateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{Error: err.Error()})
		return
	}

	webhook, err := h.webhookRepo.Create(tenant.ID, req.URL, req.EventTypes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create webhook"})
		return
	}

	c.JSON(http.StatusCreated, webhook)
}

func (h *WebhookHandler) ListWebhooks(c *gin.Context) {
	tenant := c.MustGet("tenant").(*models.Tenant)

	webhooks, err := h.webhookRepo.List(tenant.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list webhooks"})
		return
	}

	c.JSON(http.StatusOK, webhooks)
}

func (h *WebhookHandler) DeleteWebhook(c *gin.Context) {
	id := c.Param("id")

	if err := h.webhookRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, dtos.ErrorResponse{Error: "Failed to delete webhook"})
		return
	}

	c.JSON(http.StatusOK, dtos.DeleteWebhookResponse{
		Success: true,
		Message: "Webhook deleted successfully",
	})
}
