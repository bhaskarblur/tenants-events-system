#!/bin/bash
set -e

echo "🚀 Starting Virallens Infrastructure..."
echo ""

# Start infrastructure
echo "📦 Starting PostgreSQL, Redis, and Backend API..."
docker compose up -d

echo ""
echo "⏳ Waiting for services to be healthy..."
sleep 10

# Check PostgreSQL
echo "🔍 Checking PostgreSQL..."
until docker compose exec postgres pg_isready -U postgres > /dev/null 2>&1; do
  echo "  Waiting for PostgreSQL..."
  sleep 2
done
echo "✅ PostgreSQL is ready"

# Check Redis
echo "🔍 Checking Redis..."
until docker compose exec redis redis-cli -a virallens_redis_2026 ping > /dev/null 2>&1; do
  echo "  Waiting for Redis..."
  sleep 2
done
echo "✅ Redis is ready"

# Check Backend
echo "🔍 Checking Backend API..."
sleep 3
until curl -s http://localhost:8080/health > /dev/null 2>&1; do
  echo "  Waiting for Backend API..."
  sleep 2
done
echo "✅ Backend API is ready"

echo ""
echo "✅ All services are healthy!"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📊 Services Running:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "  🐘 PostgreSQL:  localhost:5432"
echo "  🔴 Redis:       localhost:6380"
echo "  🚀 Backend API: localhost:8080"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "📝 Next Steps:"
echo ""
echo "1️⃣  Check existing tenants:"
echo "   docker compose exec postgres psql -U postgres -d virallens -c \"SELECT name, api_key FROM tenants;\""
echo ""
echo "2️⃣  Create tenants if needed:"
echo "   curl -X POST http://localhost:8080/api/v1/tenants \\"
echo "     -H \"Content-Type: application/json\" \\"
echo "     -d '{\"name\": \"my-tenant\"}'"
echo ""
echo "3️⃣  Update tenants.json with your API keys for mock events"
echo ""
echo "4️⃣  Generate mock events:"
echo "   TENANTS_FILE=tenants.json BASE_URL=http://localhost:8080 \\"
echo "   RATE_PER_SEC=50 DURATION_SEC=10 \\"
echo "   go run scripts/mock-events.go"
echo ""
echo "5️⃣  Start the frontend dashboard:"
echo "   cd ../tenant-dashboard"
echo "   npm install  # First time only"
echo "   npm run dev"
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🛑 To stop all services:"
echo "   docker compose down"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
