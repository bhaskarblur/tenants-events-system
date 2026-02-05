package postgres

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

// Config holds PostgreSQL connection configuration
type Config struct {
	ConnectionString string
	MaxOpenConns     int
	MaxIdleConns     int
	ConnMaxLifetime  time.Duration
	ConnMaxIdleTime  time.Duration
}

// DefaultConfig returns default PostgreSQL configuration
func DefaultConfig(connStr string) *Config {
	return &Config{
		ConnectionString: connStr,
		MaxOpenConns:     25,
		MaxIdleConns:     5,
		ConnMaxLifetime:  time.Hour,
		ConnMaxIdleTime:  time.Minute * 10,
	}
}

// NewClient creates a new PostgreSQL client with connection pooling
func NewClient(cfg *Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.ConnectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	// Verify connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// Migrate runs database migrations
func Migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS tenants (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		api_key VARCHAR(255) UNIQUE NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_tenants_api_key ON tenants(api_key);

	CREATE TABLE IF NOT EXISTS events (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
		event_type VARCHAR(255) NOT NULL,
		timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
		metadata JSONB NOT NULL DEFAULT '{}',
		summary TEXT,
		seen BOOLEAN NOT NULL DEFAULT false,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
		search_vector tsvector GENERATED ALWAYS AS (
			to_tsvector('english', 
				coalesce(event_type, '') || ' ' || 
				coalesce(metadata::text, '') || ' ' ||
				coalesce(summary, '')
			)
		) STORED
	);

	CREATE INDEX IF NOT EXISTS idx_events_tenant_id ON events(tenant_id);
	CREATE INDEX IF NOT EXISTS idx_events_type ON events(tenant_id, event_type);
	CREATE INDEX IF NOT EXISTS idx_events_timestamp ON events(tenant_id, timestamp DESC);
	CREATE INDEX IF NOT EXISTS idx_events_created_at ON events(tenant_id, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_events_search ON events USING GIN(search_vector);

	CREATE TABLE IF NOT EXISTS webhooks (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
		url TEXT NOT NULL,
		event_types TEXT[] NOT NULL,
		active BOOLEAN NOT NULL DEFAULT true,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_webhooks_tenant_id ON webhooks(tenant_id);
	CREATE INDEX IF NOT EXISTS idx_webhooks_active ON webhooks(active);
	`

	_, err := db.Exec(schema)
	return err
}
