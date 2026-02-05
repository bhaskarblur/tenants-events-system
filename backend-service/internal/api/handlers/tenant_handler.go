package handlers

import (
	"net/http"
	"regexp"
	"strings"
	"virallens/internal/api/dtos"
	"virallens/internal/repository"

	"github.com/gin-gonic/gin"
)

type TenantHandler struct {
	tenantRepo *repository.TenantRepository
}

func NewTenantHandler(tenantRepo *repository.TenantRepository) *TenantHandler {
	return &TenantHandler{tenantRepo: tenantRepo}
}

func (h *TenantHandler) CreateTenant(c *gin.Context) {
	var req dtos.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{Error: err.Error()})
		return
	}

	// Validate tenant name: lowercase, no spaces, alphanumeric + underscore/hyphen
	tenantName := strings.TrimSpace(req.Name)
	if tenantName == "" {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{Error: "Tenant name cannot be empty"})
		return
	}

	// Check for uppercase or spaces
	if tenantName != strings.ToLower(tenantName) {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{Error: "Tenant name must be lowercase"})
		return
	}

	if strings.Contains(tenantName, " ") {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{Error: "Tenant name cannot contain spaces"})
		return
	}

	// Validate format: alphanumeric, underscore, hyphen only
	validName := regexp.MustCompile(`^[a-z0-9_-]+$`)
	if !validName.MatchString(tenantName) {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{Error: "Tenant name can only contain lowercase letters, numbers, underscores, and hyphens"})
		return
	}

	tenant, err := h.tenantRepo.Create(tenantName)
	if err != nil {
		// Check for duplicate name error
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			c.JSON(http.StatusConflict, dtos.ErrorResponse{Error: "Tenant name already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, dtos.ErrorResponse{Error: "Failed to create tenant"})
		return
	}

	c.JSON(http.StatusCreated, tenant)
}

func (h *TenantHandler) ListTenants(c *gin.Context) {
	tenants, err := h.tenantRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list tenants"})
		return
	}

	c.JSON(http.StatusOK, tenants)
}

// Login validates tenant credentials (name + API key)
func (h *TenantHandler) Login(c *gin.Context) {
	var req dtos.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.LoginResponse{
			Success: false,
			Message: "Invalid request format",
		})
		return
	}

	// Get tenant by API key
	tenant, err := h.tenantRepo.GetByAPIKey(req.APIKey)
	if err != nil {
		c.JSON(http.StatusUnauthorized, dtos.LoginResponse{
			Success: false,
			Message: "Invalid credentials",
		})
		return
	}

	// Verify name matches
	if tenant.Name != req.Name {
		c.JSON(http.StatusUnauthorized, dtos.LoginResponse{
			Success: false,
			Message: "Invalid credentials",
		})
		return
	}

	c.JSON(http.StatusOK, dtos.LoginResponse{
		Success: true,
		Tenant:  tenant,
		Message: "Login successful",
	})
}
