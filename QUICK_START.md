# 🚀 Virallens Quick Start Guide

A comprehensive guide to get your tenant analytics system running in under 5 minutes.

---

## 📋 Prerequisites

Before you begin, ensure you have the following installed:

- **Docker Desktop** (running) - [Download here](https://www.docker.com/products/docker-desktop)
- **Go 1.24+** - [Download here](https://golang.org/dl/)
- **Node.js 22+** - [Download here](https://nodejs.org/)
- **Git** (optional) - For cloning the repository

**Verify installations:**
```bash
docker --version    # Should show: Docker version 20.x or higher
go version         # Should show: go version go1.24 or higher
node --version     # Should show: v22.x or higher
npm --version      # Should show: 10.x or higher
```

---

## 🏗️ Architecture Overview

```
┌─────────────────┐     ┌──────────────┐     ┌─────────────┐
│  Frontend App   │────▶│ Backend API  │────▶│  PostgreSQL │
│  (React+Vite)   │◀────│  (Go/Gin)    │◀────│  (Docker)   │
│  Port: 5173     │  WS │  Port: 8080  │     │  Port: 5432 │
└─────────────────┘     └──────────────┘     └─────────────┘
                              │
                              ▼
                        ┌─────────────┐
                        │    Redis    │
                        │  (Docker)   │
                        │  Port: 6380 │
                        └─────────────┘
```

**Note:** WS = WebSocket for bidirectional real-time event streaming

---

## 🎯 Step 1: Start Infrastructure with Helper Script

**Easiest Method - Use start-all.sh:**

```bash
cd backend-service

# Make script executable (first time only)
chmod +x scripts/start-all.sh

# Start everything automatically
./scripts/start-all.sh
```

**What start-all.sh does:**
- ✅ Starts PostgreSQL, Redis, and Backend API via docker compose
- ✅ Waits for all services to be healthy
- ✅ Checks PostgreSQL readiness
- ✅ Checks Redis connectivity  
- ✅ Checks Backend API health endpoint
- ✅ Displays connection info and next steps

**Expected output:**
```
🚀 Starting Virallens Infrastructure...

📦 Starting PostgreSQL, Redis, and Backend API...
[+] Running 3/3
 ✔ Container virallens-postgres  Started
 ✔ Container virallens-redis     Started  
 ✔ Container virallens-backend   Started

⏳ Waiting for services to be healthy...
✅ PostgreSQL is ready
✅ Redis is ready
✅ Backend API is ready

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
📊 Services Running:
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  🐘 PostgreSQL:  localhost:5432
  🔴 Redis:       localhost:6380
  🚀 Backend API: localhost:8080
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

**Alternative - Manual Docker Compose:**

```bash
cd backend-service

# Start all services
docker compose up -d

# Check status
docker compose ps

# View logs
docker compose logs -f backend
```

**Services started:**
| Service | Port | Description |
|---------|------|-------------|
| Backend API | `localhost:8080` | Go API server with WebSocket support |
| PostgreSQL | `localhost:5432` | Event and tenant database |
| Redis | `localhost:6380` | PubSub for real-time events |

**🔍 Troubleshooting:**
- **Port conflicts?** Check if ports are already in use:
  ```bash
  lsof -i :8080  # Backend
  lsof -i :5432  # PostgreSQL
  lsof -i :6380  # Redis
  ```
- **Docker not running?** Start Docker Desktop and wait for it to fully initialize
- **Services not healthy?** Check logs:
  ```bash
  docker compose logs backend
  docker compose logs postgres
  docker compose logs redis
  ```
- **Need to reset?**
  ```bash
  docker compose down -v  # Stop and remove volumes
  docker compose up -d    # Start fresh
  ```

---

## 🌱 Step 2: Create Tenants

**Option A: Create via API**

**Option A: Create via API**

```bash
curl -X POST http://localhost:8080/api/v1/tenants \
  -H "Content-Type: application/json" \
  -d '{"name": "test-tenant"}'
```

**Expected response:**
```json
{
  "id": "41e648c6-0dca-4e33-98e3-8ca4ec845033",
  "name": "test-tenant",
  "api_key": "9ee355e2-64ca-4c65-b18d-586495936558",
  "created_at": "2026-02-05T12:00:00Z"
}
```

**💾 Save the `id` and `api_key`!** You'll need them for:
1. Frontend login (tenant name + API key)
2. Mock event generation (tenants.json)
3. API testing

**Option B: Check Existing Tenants**

```bash
# List all tenants in database
docker compose exec postgres psql -U postgres -d virallens -c \
  "SELECT id, name, api_key FROM tenants;"
```

**Create tenants.json for Mock Events:**

```bash
# Edit backend-service/tenants.json
cat > tenants.json <<EOF
[
  {
    "id": "41e648c6-0dca-4e33-98e3-8ca4ec845033",
    "name": "test-tenant",
    "api_key": "9ee355e2-64ca-4c65-b18d-586495936558"
  }
]
EOF
```

**🔍 Troubleshooting:**
- **Connection refused?** Ensure Docker services are running (Step 1)
- **Need to reset database?**
  ```bash
  docker compose down -v  # Remove volumes
  docker compose up -d    # Start fresh
  ```

---

## 🎭 Step 3: Generate Mock Events

Simulate real-time tenant activity with configurable parameters:

```bash
cd backend-service

# Method 1: Using environment variables (recommended)
TENANTS_FILE=tenants.json \
BASE_URL=http://localhost:8080 \
RATE_PER_SEC=50 \
DURATION_SEC=10 \
go run scripts/mock-events.go
```

**What this does:**
- Loads tenant credentials from `tenants.json`
- Generates realistic events (user.signup, payment.*, subscription.*, order.*, etc.)
- Creates random metadata (user IDs, emails, amounts, tracking numbers)
- Adjusts rate automatically when hitting rate limits (429 errors)
- Runs for specified duration, then summarizes results

**Expected output:**
```
🚀 Starting high-throughput mock event generation...
Base URL: http://localhost:8080
Tenants: 2
Rate: 50 events/sec per tenant
Duration: 10 seconds
Expected total: ~1000 events

🎯 Starting event generation for tenant: 41e648c6 (rate: 50/sec)

📊 Progress: 200 sent, 0 errors | Rate: 20 events/sec | Elapsed: 10.0s

=== Summary ===
✅ Successful: 200 events
❌ Failed: 0 events
⏱️  Duration: 10.01 seconds
📈 Actual rate: 20 events/sec
🎯 Target rate: 100 events/sec
████████████████████░░░░░░░░  65% | 163/250 events | 1.8 avg events/sec

✅ Complete!
   Sent:     250 events
   Duration: 125.3 seconds
   Rate:     2.0 events/sec
```

**Event types generated:**
- `user_login` (30%) - User authentication
- `user_logout` (20%) - User session end
- `page_view` (25%) - Page navigation
**Configuration Options:**
- `TENANTS_FILE` (default: `tenants.json`) - Path to tenant credentials file
- `BASE_URL` (default: `http://localhost:8080`) - Backend API base URL
- `RATE_PER_SEC` (default: `500`) - Target events per second per tenant
- `DURATION_SEC` (default: `10`) - Duration to run in seconds

**Event types generated:**
- `user.signup`, `user.login` - User authentication
- `payment.processed`, `payment.failed`, `payment.refunded` - Payments
- `subscription.created`, `subscription.cancelled` - Subscriptions
- `order.created`, `order.shipped`, `order.completed` - Orders
- `product.viewed`, `cart.abandoned` - E-commerce
- `email.sent`, `notification.delivered` - Communications

**🔍 Troubleshooting:**
- **403 Forbidden?** Check API keys in tenants.json match database
- **429 Rate Limit?** Script auto-adjusts rate - this is normal
- **Connection refused?** Ensure backend is running:
  ```bash
  curl http://localhost:8080/health
  # Should return: {"status":"healthy"}
  ```
- **Verify events in database:**
  ```bash
  docker compose exec postgres psql -U postgres -d virallens -c \
    "SELECT COUNT(*) FROM events;"
  ```

---

## 💻 Step 4: Start Frontend Dashboard

```bash
cd ../tenant-dashboard

# Install dependencies (first time only)
npm install

# Start Vite development server
npm run dev
```

**Expected output:**
```
  VITE v5.x.x  ready in 234 ms

  ➜  Local:   http://localhost:5173/
  ➜  Network: use --host to expose
  ➜  press h + enter to show help
```

Open your browser to: **http://localhost:5173**

**🔍 Troubleshooting:**
- **Port 5173 in use?** Change port in `vite.config.ts`:
  ```typescript
  export default defineConfig({
    server: { port: 3000 }
  })
  ```
- **Dependencies error?** Delete `node_modules` and reinstall:
  ```bash
  rm -rf node_modules package-lock.json
  npm install
  ```
- **Build errors?** Ensure Node.js version is 22+:
  ```bash
  node --version
  nvm use 22  # If using nvm
  ```

---

## 🔐 Step 5: Login to Dashboard

1. Navigate to `http://localhost:5173`
2. You'll see the modern login page with gradient backgrounds
3. **Enter credentials** from Step 2:
   - **Tenant Name:** `test-tenant` (matches tenant created in Step 2)
   - **API Key:** `9ee355e2-64ca-4c65-b18d-586495936558` (from Step 2 response)
4. Click **Sign In**

**🔍 Troubleshooting:**
- **Invalid credentials?** 
  - Check tenant name matches exactly (case-sensitive)
  - Verify API key is correct (no extra spaces)
  - List tenants to confirm: 
    ```bash
    docker compose exec postgres psql -U postgres -d virallens -c \
      "SELECT name, api_key FROM tenants;"
    ```
- **Login button not working?** Check browser console for errors (F12)
- **Backend connection error?** Verify backend is running:
  ```bash
  curl http://localhost:8080/health
  # Should return: {"status":"healthy"}
  ```
- **CORS errors?** Check backend logs:
  ```bash
  docker compose logs backend | tail -20
  ```

---

## 📊 Step 6: Watch Real-Time Events via WebSocket

Once logged in, you'll see the modern dashboard with:

1. **Stats Cards** - Live event counters
2. **Connection Status** - Green dot = WebSocket connected
3. **Event Filter** - Search and filter by event type
4. **Live Event Feed** - Real-time bidirectional updates via WebSocket

**Test the real-time streaming:**

```bash
# In a new terminal, send test events
curl -X POST http://localhost:8080/api/v1/events \
  -H "X-API-Key: vl_tech_..." \
  -H "Content-Type: application/json" \
```bash
# In a new terminal, send test event
curl -X POST http://localhost:8080/api/v1/events \
  -H "X-API-Key: 9ee355e2-64ca-4c65-b18d-586495936558" \
  -H "Content-Type: application/json" \
  -d '{
    "tenant_id": "41e648c6-0dca-4e33-98e3-8ca4ec845033",
    "event_type": "user.signup",
    "metadata": {
      "user_id": "user-999",
      "email": "test@example.com",
      "signup_method": "email"
    }
  }'
```

**You should see:**
1. Event appears **instantly** in dashboard (< 100ms via WebSocket)
2. Summary text appears as "Generating summary..."
3. After 1-2 seconds, summary updates with AI-generated text (async)
4. Event counter increments in real-time
5. WebSocket connection status stays green

**🎨 Modern UI Features:**
- 🎭 **Animated backgrounds** with floating gradient orbs
- 🔄 **Real-time bidirectional updates** via WebSocket
- 🌊 **Smooth transitions** on hover and click
- 🎯 **Interactive filters** - Apply filters without page reload
- 🌓 **Glassmorphism** cards with backdrop blur
- ⚡ **Async AI summaries** (non-blocking)
- 💬 **Client → Server** - Send filter preferences via WebSocket

---

## 🧪 Testing the Complete Flow

### Test 1: Single Event
```bash
# Send one event and watch it appear in dashboard
curl -X POST http://localhost:8080/api/v1/events \
  -H "X-API-Key: 9ee355e2-64ca-4c65-b18d-586495936558" \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "user_login",
    "severity": "low",
    "user_id": "user_001",
    "metadata": {"ip": "192.168.1.1"}
  }'
```

**Expected:** Event appears in dashboard immediately

### Test 2: Bulk Events
```bash
# Run mock generator
export API_KEYS="YOUR_API_KEYS"
go run scripts/mock-events.go
```

**Expected:** 
- Progress bar in terminal
- Events streaming in dashboard
- Stats cards updating live

### Test 3: LLM Summary (Async)
```bash
# Send event with complex metadata
curl -X POST http://localhost:8080/api/v1/events \
  -H "X-API-Key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "purchase",
    "severity": "medium",
    "user_id": "user_002",
    "metadata": {
      "product": "Premium Plan",
      "amount": 99.99,
      "currency": "USD"
    }
  }'
```

**Expected:**
1. Event appears with "Generating summary..." (instant)
2. Summary updates after 1-2 seconds with: "User user_002 made a purchase of Premium Plan for $99.99 USD"

---

## 🛠️ Environment Variables Reference

### Backend (backend-service/.env)
```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=virallens_user
DB_PASSWORD=virallens_secure_2026
DB_NAME=virallens_db
DB_SSLMODE=disable

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=virallens_redis_2026
REDIS_DB=0

SERVER_PORT=8080
LOG_LEVEL=info

# LLM Configuration (optional)
LLM_ENABLED=true
LLM_PROVIDER=openrouter
LLM_MODEL=google/gemini-2.0-flash-001
LLM_API_KEY=your_api_key_here
```

### Frontend (tenant-dashboard/.env)
```bash
VITE_API_BASE_URL=http://localhost:8080/api/v1
VITE_WS_URL=ws://localhost:8080
```

### Mock Events (export in terminal)
```bash
export API_KEYS="key1,key2,key3"
export BASE_URL="http://localhost:8080/api/v1"
export EVENTS_PER_TENANT=50
export DELAY_MS=500
```

---

## 📚 API Endpoints

### Authentication
```bash
POST /api/v1/login
Body: {"name": "TechCorp", "api_key": "vl_..."}
Response: {"success": true, "tenant": {...}}
```

### Create Tenant
```bash
POST /api/v1/tenants
Body: {"name": "NewTenant"}
Response: {"success": true, "tenant": {...}, "api_key": "vl_..."}
```

### Ingest Event
```bash
POST /api/v1/events
Headers: X-API-Key: vl_...
Body: {
  "event_type": "user_login",
  "severity": "low",
  "user_id": "user_123",
  "metadata": {"key": "value"}
}
```

### Health Check
```bash
GET /health
Response: {"status": "healthy"}
```
