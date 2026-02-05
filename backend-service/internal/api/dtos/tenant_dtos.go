package dtos

import "virallens/internal/models"

// CreateTenantRequest represents the request body for creating a tenant
type CreateTenantRequest struct {
	Name string `json:"name" binding:"required"`
}

// CreateTenantResponse represents the response after creating a tenant
type CreateTenantResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	APIKey    string `json:"api_key"`
	CreatedAt string `json:"created_at"`
}

// LoginRequest represents login credentials
type LoginRequest struct {
	Name   string `json:"name" binding:"required"`
	APIKey string `json:"api_key" binding:"required"`
}

// LoginResponse represents login result with tenant info
type LoginResponse struct {
	Success bool           `json:"success"`
	Tenant  *models.Tenant `json:"tenant,omitempty"`
	Message string         `json:"message,omitempty"`
}

// ListTenantsResponse represents a list of tenants (without API keys)
type ListTenantsResponse struct {
	Tenants []TenantInfo `json:"tenants"`
}

// TenantInfo represents tenant information (without API key)
type TenantInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}
