#!/bin/bash
set -e

echo "🌱 Seeding Virallens Database..."
echo ""

# Generate API keys
API_KEY_1="vl_$(uuidgen | tr -d '-' | tr '[:upper:]' '[:lower:]')"
API_KEY_2="vl_$(uuidgen | tr -d '-' | tr '[:upper:]' '[:lower:]')"
API_KEY_3="vl_$(uuidgen | tr -d '-' | tr '[:upper:]' '[:lower:]')"
API_KEY_4="vl_$(uuidgen | tr -d '-' | tr '[:upper:]' '[:lower:]')"
API_KEY_5="vl_$(uuidgen | tr -d '-' | tr '[:upper:]' '[:lower:]')"

# Create SQL script
docker exec -i virallens-postgres psql -U postgres -d virallens << EOF
-- Create tenants table if not exists
CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) UNIQUE NOT NULL,
    api_key VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Ensure unique constraint exists
CREATE UNIQUE INDEX IF NOT EXISTS tenants_name_unique ON tenants(name);
CREATE UNIQUE INDEX IF NOT EXISTS tenants_api_key_unique ON tenants(api_key);

-- Insert tenants (or update if exists)
INSERT INTO tenants (name, api_key) VALUES ('techcorp', '$API_KEY_1')
ON CONFLICT (name) DO UPDATE SET api_key = EXCLUDED.api_key, updated_at = NOW();

INSERT INTO tenants (name, api_key) VALUES ('financeapp', '$API_KEY_2')
ON CONFLICT (name) DO UPDATE SET api_key = EXCLUDED.api_key, updated_at = NOW();

INSERT INTO tenants (name, api_key) VALUES ('healthcaresys', '$API_KEY_3')
ON CONFLICT (name) DO UPDATE SET api_key = EXCLUDED.api_key, updated_at = NOW();

INSERT INTO tenants (name, api_key) VALUES ('ecommercehub', '$API_KEY_4')
ON CONFLICT (name) DO UPDATE SET api_key = EXCLUDED.api_key, updated_at = NOW();

INSERT INTO tenants (name, api_key) VALUES ('analyticspro', '$API_KEY_5')
ON CONFLICT (name) DO UPDATE SET api_key = EXCLUDED.api_key, updated_at = NOW();
EOF

echo ""
echo "✅ Database seeded successfully!"
echo ""

# Export tenants to JSON file for mock-events.go
echo "📄 Generating tenants.json..."
docker exec virallens-postgres psql -U postgres -d virallens -t -A -c \
  "SELECT json_agg(json_build_object('id', id::text, 'name', name, 'api_key', api_key)) 
   FROM (SELECT id, name, api_key FROM tenants ORDER BY name) t;" | tr -d '\n' > tenants.json

echo "✅ Created tenants.json with $(cat tenants.json | jq '. | length') tenants"
echo ""

# Pretty print the JSON
echo "=== tenants.json ===" 
cat tenants.json | jq '.'
echo ""

echo ""
echo "=== Login Credentials ==="
echo "techcorp: $API_KEY_1"
echo "financeapp: $API_KEY_2"
echo "healthcaresys: $API_KEY_3"
echo "ecommercehub: $API_KEY_4"
echo "analyticspro: $API_KEY_5"
