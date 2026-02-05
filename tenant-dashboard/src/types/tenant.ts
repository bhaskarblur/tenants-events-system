// Tenant types matching backend models
export interface Tenant {
  id: string;
  name: string;
  api_key: string;
  created_at: string;
  updated_at: string;
}

export interface CreateTenantRequest {
  name: string;
}

export interface LoginRequest {
  name: string;
  api_key: string;
}

export interface Session {
  tenant: Tenant;
  apiKey: string;
}
