# Assumptions & Trade-offs

This document explains every technical and feature decision made in the Virallens event ingestion system, including alternatives considered, pros/cons, and rationale.

---

## Table of Contents
1. [Technology Stack Decisions](#technology-stack-decisions)
2. [Architecture Decisions](#architecture-decisions)
3. [Feature Implementation Decisions](#feature-implementation-decisions)
4. [Infrastructure Decisions](#infrastructure-decisions)
5. [Trade-off Summary](#trade-off-summary)

---

## Technology Stack Decisions

### 1. Go as Backend Language
**Decision:** Use Go 1.24+ for backend services

**Alternatives Considered:**
- Node.js/TypeScript
- Python with FastAPI
- Java with Spring Boot

**Pros:**
- ✅ Excellent concurrency with goroutines (perfect for webhook worker pool)
- ✅ Fast compile times and single binary deployment
- ✅ Low memory footprint (~10-20MB per instance)
- ✅ Built-in HTTP server with good performance
- ✅ Strong typing with simple syntax

**Cons:**
- ❌ Smaller ecosystem compared to Node.js/Python
- ❌ Less flexible for rapid prototyping
- ❌ Generics only recently added (Go 1.18+)

**Why We Chose Go:**
The webhook worker pool pattern and concurrent event processing are core requirements. Go's goroutines make this trivial compared to Node.js worker threads or Python asyncio. For an event ingestion system handling potentially millions of events, Go's performance and concurrency model are ideal.

---

### 2. PostgreSQL as Primary Database
**Decision:** Use PostgreSQL with connection pooling

**Alternatives Considered:**
- MySQL
- MongoDB
- Cassandra
- TimescaleDB (PostgreSQL extension for time-series)

**Pros:**
- ✅ ACID compliance for payment/subscription events
- ✅ Built-in full-text search (tsvector/tsquery)
- ✅ JSONB for flexible metadata storage
- ✅ Excellent indexing and query optimization
- ✅ Mature ecosystem and tooling

**Cons:**
- ❌ Vertical scaling limits (though sufficient for most use cases)
- ❌ More complex setup than NoSQL
- ❌ Write-heavy workloads can be bottleneck

**Why We Chose PostgreSQL:**
Events have structured data (tenant_id, event_type, timestamp) but flexible metadata (JSONB). PostgreSQL gives us both. The built-in full-text search eliminates the need for Elasticsearch in MVP. For 1M+ events/day per tenant, Postgres handles it easily with proper indexing.

**When to Reconsider:**
- If event volume exceeds 100M events/day across all tenants
- If you need distributed writes across multiple regions
- If analytics queries become too slow (consider ClickHouse/TimescaleDB)

---

### 3. Redis for PubSub and Rate Limiting
**Decision:** Use Redis for real-time event distribution and distributed rate limiting

**Alternatives Considered:**
- In-memory channels (not distributed)
- Kafka/RabbitMQ (heavier message queues)
- NATS (lightweight messaging)

**Pros:**
- ✅ Simple PubSub pattern for real-time streaming
- ✅ Fast rate limiting with atomic operations
- ✅ Low latency (<1ms for most operations)
- ✅ Easy to set up and operate
- ✅ Multi-purpose (cache, PubSub, rate limiting)

**Cons:**
- ❌ No message persistence guarantee (PubSub is fire-and-forget)
- ❌ Single-threaded (though extremely fast)
- ❌ Not ideal for complex message routing

**Why We Chose Redis:**
For MVP, Redis PubSub is perfect for broadcasting events to WebSocket clients. Rate limiting needs to be fast and distributed (multiple API instances), which Redis excels at. If we needed guaranteed message delivery or complex routing, Kafka would be better, but that's overkill for our use case.

---

### 4. Gemini 2.0 Flash for LLM
**Decision:** Use Google Gemini 2.0 Flash (configurable) for event summarization

**Alternatives Considered:**
- OpenAI GPT-4o-mini
- Anthropic Claude Haiku
- Open-source models (Llama, Mistral)

**Pros:**
- ✅ Very fast response times (~200-500ms)
- ✅ Cost-effective ($0.075 per 1M input tokens)
- ✅ Google Cloud integration (if needed later)
- ✅ Good quality for summarization tasks
- ✅ Configurable model via env variable

**Cons:**
- ❌ Requires API key and external dependency
- ❌ Costs scale with event volume
- ❌ Less powerful than GPT-4 or Claude Opus

**Why We Chose Gemini 2.0 Flash:**
Event summarization doesn't need GPT-4 level intelligence. Gemini 2.0 Flash is 10x cheaper and 5x faster than GPT-4o, perfect for real-time event processing. We made it configurable so users can switch to `gemini-1.5-pro` if they need higher quality.

**Cost Analysis:**
- 1M events/day with 200 token avg = 200M tokens/day
- At $0.075/1M tokens = $15/day = $450/month
- For most tenants (1K-100K events/day), cost is negligible

---

## Architecture Decisions

### 5. WebSocket vs SSE for Real-Time Streaming
**Decision:** Use WebSocket instead of Server-Sent Events (SSE)

**Alternatives Considered:**
- SSE (Server-Sent Events - unidirectional)
- Long polling (legacy)
- gRPC streaming (overkill)

**Pros:**
- ✅ **Bidirectional communication** - Client can send filters, search queries, acknowledgments
- ✅ **Interactive dashboards** - Real-time filter updates without page reload
- ✅ **Single persistent connection** - Efficient for high-frequency updates
- ✅ **Binary data support** - Future-proof for advanced features
- ✅ **Better for modern UX** - Users expect interactive, responsive dashboards
- ✅ **Client control** - Can pause/resume stream, apply real-time filters

**Cons:**
- ❌ More complex than SSE (connection upgrade, message framing)
- ❌ Requires library (gorilla/websocket)
- ❌ More state management needed (track client filters/preferences)

**Why We Chose WebSocket:**
Modern event dashboards require **bidirectional communication**. Users need to:
- Apply filters without reconnecting
- Send search queries in real-time
- Acknowledge critical events
- Control stream behavior (pause, resume, rate limiting client-side)

While SSE is simpler for **unidirectional** streaming, it falls short for interactive dashboards where users actively manipulate the event stream.

**Use Case Analysis:**
```
Our scenario: Users actively filter, search, and interact with live events
✅ WebSocket: Perfect fit for bidirectional interaction

If we had: Simple log viewer with no client interactions
❌ WebSocket: Overkill, SSE would be better
```

---

### 6. Per-Event Webhook Configuration vs Tenant-Level Config
**Decision:** Each event carries its own webhook delivery metadata instead of tenant-level fixed configs

**Approach We Took:**
```json
{
  "event_type": "payment.success",
  "metadata": {
    "user_id": "user-123",
    "amount": 99.99,
    "__webhook_config": {
      "enabled": true,
      "priority": "high",
      "max_retries": 3
    }
  }
}
```

**Alternative Considered:**
Tenant Dashboard sets fixed webhook configs per event type:
```
Tenant A Settings:
- payment.success → enabled, high priority, 3 retries
- user.signup → enabled, normal priority, 1 retry
- product.viewed → disabled
```

**Why We Chose Per-Event Config:**

**Pros:**
- ✅ **Flexibility** - Each event can have different webhook requirements
- ✅ **Dynamic behavior** - Can decide webhook delivery based on event data
  - Example: Only webhook high-value payments (>$1000)
  - Example: Only webhook suspicious login attempts
- ✅ **Simpler backend** - No need to query tenant config for every event
- ✅ **Faster processing** - Config is in the event payload already
- ✅ **Easier testing** - Can test webhook behavior per event

**Cons:**
- ❌ More complex event payload
- ❌ Client must set config for each event (more code)
- ❌ No centralized config UI in dashboard

**Alternative Approach (Tenant-Level) Pros:**
- ✅ Centralized configuration
- ✅ Simpler client code (no config per event)
- ✅ Easier to manage in dashboard UI

**Alternative Approach Cons:**
- ❌ **Mapping complexity** - Need to map each event type to config at ingestion time
- ❌ **Extra DB query** - Must fetch tenant webhook settings for every event
- ❌ **Less flexible** - Can't have conditional webhook delivery based on event data
- ❌ **More dev time** - Building config UI takes time we didn't have

**Rationale:**
For MVP with limited time, per-event config is faster to implement and more flexible. We can always add tenant-level defaults later that can be overridden per-event. The trade-off is acceptable because:
1. Most events will have similar configs (can use helper functions)
2. Dynamic webhook decisions are valuable (only webhook VIP customers, high-value orders, etc.)
3. Avoids DB query on every event ingestion

---

### 7. Worker Pool Pattern for Webhook Delivery
**Decision:** Fan-out/fan-in pattern with buffered channel and 10 concurrent workers

**Alternatives Considered:**
- Synchronous webhook delivery (blocking)
- Kafka/RabbitMQ queue-based system
- AWS SQS/SNS managed service
- One goroutine per webhook (unbounded)

**Our Implementation:**
```go
Job Queue (1000 buffer) → 10 Workers → HTTP POST (with retries)
```

**Pros:**
- ✅ **Non-blocking** - Event ingestion doesn't wait for webhooks
- ✅ **Bounded concurrency** - Won't overwhelm destination servers
- ✅ **Backpressure** - Queue buffers spikes, prevents crashes
- ✅ **Graceful shutdown** - Wait for in-flight jobs to complete
- ✅ **Simple** - No external queue service needed

**Cons:**
- ❌ **In-memory queue** - Jobs lost if server crashes before processing
- ❌ **No distributed processing** - Queue is per-instance
- ❌ **Limited observability** - Need manual logging

**Why We Chose Worker Pool:**
For MVP with expected volume (<1M events/day), in-memory queue is sufficient. If we lose a few webhooks on rare server crashes, retry logic on receiving end can handle it. Kafka would give us guaranteed delivery but adds operational complexity we don't need yet.

**When to Upgrade to Kafka:**
- Event volume exceeds 10M/day
- Need guaranteed webhook delivery (at-least-once with persistence)
- Multiple backend instances need shared queue
- Need replay capability or dead-letter queue

---

### 8. Circuit Breaker for Webhook Failures
**Decision:** Implement circuit breaker (opens after 5 failures, resets after 60s)

**Alternatives Considered:**
- No circuit breaker (keep retrying forever)
- Exponential backoff only
- Rate limiting per destination

**Pros:**
- ✅ **Protects destination servers** - Stop hammering failing endpoints
- ✅ **Saves resources** - Don't waste time on dead endpoints
- ✅ **Fast failure detection** - Stop after 5 failures, not 100
- ✅ **Auto-recovery** - Tries again after 60s cooldown

**Cons:**
- ❌ May miss events during open circuit (60s window)
- ❌ Complex state management

**Why We Chose Circuit Breaker:**
Without circuit breaker, failing webhooks would consume all 10 workers, blocking successful webhooks. If a webhook URL is down, we detect it fast (5 failures) and stop wasting resources. After 60s, we try again in case it recovered.

---

## Feature Implementation Decisions

### 9. Full-Text Search: PostgreSQL tsvector vs Elasticsearch
**Decision:** Use PostgreSQL tsvector/tsquery for full-text search

**Alternatives Considered:**
- Elasticsearch
- Algolia (managed search)
- MeiliSearch (lightweight)

**Pros:**
- ✅ **No extra service** - Already using Postgres
- ✅ **Good enough** - Handles 90% of search use cases
- ✅ **Simple** - Index on `metadata` JSONB field
- ✅ **ACID guarantees** - Search results match DB state

**Cons:**
- ❌ Limited advanced features (fuzzy search, typo tolerance)
- ❌ Slower than Elasticsearch for complex queries
- ❌ Less flexible ranking algorithms

**Why We Chose PostgreSQL Search:**
For MVP, users search for event types, user IDs, email addresses - simple keyword search. PostgreSQL tsvector handles this perfectly. Elasticsearch would be overkill for 90% of tenants.

**When to Switch to Elasticsearch:**
- Need fuzzy search, typo tolerance, synonyms
- Event volume exceeds 10M per tenant
- Complex aggregations and analytics queries
- Need sub-50ms search latency

---

### 10. Cursor-Based Pagination vs Offset Pagination
**Decision:** Use cursor-based pagination with event ID

**Alternatives Considered:**
- Offset/limit pagination (`?page=5&limit=20`)
- Keyset pagination (timestamp-based)

**Pros:**
- ✅ **Consistent results** - No missing/duplicate events
- ✅ **Efficient** - Uses index, no table scans
- ✅ **Scales** - Works with millions of events
- ✅ **Real-time safe** - New events don't shift pages

**Cons:**
- ❌ Can't jump to arbitrary page (no "page 5")
- ❌ Requires indexed cursor field

**Why We Chose Cursor Pagination:**
Events are real-time and constantly growing. Offset pagination breaks when new events arrive (page 2 becomes page 3). Cursor-based pagination is the industry standard for infinite scroll and real-time feeds (Twitter, GitHub, Stripe all use it).

---

### 11. API Key Authentication vs OAuth
**Decision:** Use simple API key authentication (X-API-Key header)

**Alternatives Considered:**
- OAuth 2.0 with JWT
- Session-based authentication
- mTLS (mutual TLS)

**Pros:**
- ✅ **Simple** - One header, no tokens to refresh
- ✅ **Fast** - No signature verification overhead
- ✅ **Stateless** - No session storage
- ✅ **Easy to test** - cURL, Postman work instantly

**Cons:**
- ❌ No fine-grained permissions (all-or-nothing)
- ❌ Must be sent on every request (no refresh token)
- ❌ Key rotation requires client updates

**Why We Chose API Keys:**
For tenant-level authentication (not end-users), API keys are standard. Services like Stripe, Twilio, SendGrid all use API keys for backend-to-backend auth. OAuth would be overkill for programmatic access.

**When to Add OAuth:**
- If building tenant dashboard with user login
- Need role-based access control (RBAC)
- Multiple users per tenant with different permissions

---

### 12. Frontend Authentication: Session-Based (No Persistence)
**Decision:** Session-based authentication with no local storage or cookies

**Approach:**
```typescript
// User logs in with tenant name + API key
POST /api/v1/login { "name": "Acme Corp", "api_key": "xyz" }

// Store in React state (in-memory only)
const [session, setSession] = useState<{ tenant, apiKey } | null>(null)

// On page refresh → User must login again
// On logout → Clear state
// No localStorage, no cookies, no JWT
```

**Alternatives Considered:**
1. **localStorage/sessionStorage** - Store API key in browser
2. **HTTP-only cookies** - Server sets secure cookie
3. **JWT tokens** - Issue short-lived tokens on login

**Why We Chose Session-Based (No Persistence):**

**Pros:**
- ✅ **Maximum security** - No API key stored in browser
- ✅ **Simple implementation** - Just React state
- ✅ **No XSS risk** - Key only in memory
- ✅ **Explicit sessions** - Users know they're logged in
- ✅ **No token management** - No refresh logic needed

**Cons:**
- ❌ User must login on every browser refresh
- ❌ Not suitable for long-running dashboard sessions
- ❌ Poor UX for frequent users

**Security Rationale:**
API keys are **highly sensitive** (full tenant access). Storing them in localStorage/cookies creates XSS vulnerabilities:
- **localStorage** - Accessible via JavaScript (XSS attack vector)
- **Cookies** - Vulnerable to CSRF unless properly configured
- **Session storage** - Still accessible via XSS

By keeping the API key **only in React state**, we ensure:
1. Key is cleared on page refresh/close
2. No persistent storage = no XSS theft
3. User must explicitly login (intent confirmation)

**Use Case Analysis:**
```
Our scenario: Tenant dashboard for monitoring/testing
- Usage pattern: Short sessions (check events, test webhooks)
- Users: Developers testing integration
- Priority: Security over convenience

✅ Session-based: Perfect fit

If we had: Production ops dashboard for 24/7 monitoring
- Usage pattern: Long sessions, multiple tabs
- Users: Operations team watching live data
- Priority: Convenience over security

❌ Session-based: Wrong choice, use JWT with refresh tokens
```

**When to Reconsider:**
- Dashboard becomes primary monitoring tool (not just testing)
- Users complain about frequent re-login
- Need multi-tab support
- Need "remember me" functionality

**Alternative Implementation (If Needed Later):**
```typescript
// JWT-based approach with refresh tokens
POST /api/v1/login → Returns short-lived JWT (15 min) + refresh token
Store JWT in memory, refresh token in HTTP-only cookie
Auto-refresh JWT before expiry
API key never sent to frontend
```

---

### 13. Rate Limiting Strategy
**Decision:** Redis-based distributed rate limiting (100 req/60s default per tenant)

**Alternatives Considered:**
- In-memory rate limiting (per instance)
- Nginx rate limiting
- Token bucket algorithm
- No rate limiting

**Pros:**
- ✅ **Distributed** - Works across multiple API instances
- ✅ **Persistent** - Survives API restarts
- ✅ **Fast** - Redis INCR is atomic and <1ms
- ✅ **Configurable** - Per-tenant limits via config

**Cons:**
- ❌ Redis dependency for rate limiting
- ❌ Additional network latency (~1ms)

**Why We Chose Redis Rate Limiting:**
In-memory rate limiting doesn't work with multiple API instances (tenant could hit each instance separately). Redis ensures consistent rate limits across all instances.

---

## Infrastructure Decisions

### 13. Connection Pooling Configuration
**Decision:** 
- PostgreSQL: 25 max connections, 5 idle, 1-hour lifetime
- Redis: 10 pool size, 2 idle, 1-hour lifetime

**Alternatives Considered:**
- Conservative pools (5 max, 1 idle)
- Aggressive pools (100 max, 50 idle)
- Dynamic pooling

**Pros:**
- ✅ **Low latency** - Pre-warmed connections ready
- ✅ **Handles bursts** - Enough connections for traffic spikes
- ✅ **Resource efficient** - Idle connections closed after timeout

**Cons:**
- ❌ Higher baseline resource usage
- ❌ May need tuning for production load

**Why We Chose Moderate Pools:**
Based on typical Go backend benchmarks:
- 10K req/s = ~10-20 active DB connections
- 25 max connections handles 2x burst capacity
- Redis pool smaller (10) since operations are faster

**Tuning Guide:**
- If seeing "too many connections" errors → Increase max
- If DB CPU idle but slow queries → Connection pooling isn't the issue
- If memory usage high → Lower idle connections

---

### 14. Docker Compose vs Kubernetes
**Decision:** Use Docker Compose for local development and simple deployments

**Alternatives Considered:**
- Kubernetes (production orchestration)
- Docker Swarm
- Bare metal systemd services

**Pros:**
- ✅ **Simple** - One `docker-compose up` command
- ✅ **Reproducible** - Same environment everywhere
- ✅ **Fast iteration** - Quick restarts, logs, debugging
- ✅ **Good enough** - Handles small-to-medium deployments

**Cons:**
- ❌ No auto-scaling
- ❌ No rolling updates
- ❌ Single-host limitation

**Why We Chose Docker Compose:**
For MVP and small deployments (<100K events/day), Docker Compose is sufficient. K8s adds significant operational complexity that's not justified yet.

**When to Switch to Kubernetes:**
- Need auto-scaling based on load
- Multi-region deployment
- Event volume exceeds 1M/day
- Team has K8s expertise

---

## Trade-off Summary

| Decision | Chosen Solution | Trade-off Made | When to Reconsider |
|----------|----------------|----------------|-------------------|
| **Language** | Go | Smaller ecosystem | If need rapid prototyping or Python ML integrations |
| **Database** | PostgreSQL | Vertical scaling limits | >100M events/day, need distributed writes |
| **Messaging** | Redis PubSub | No persistence guarantee | Need guaranteed delivery, message replay |
| **LLM** | Gemini 2.0 Flash | External dependency cost | Volume exceeds 10M events/day (cost becomes high) |
| **Streaming** | WebSocket | More complex than SSE | If only need unidirectional streaming (SSE simpler) |
| **Webhook Config** | Per-event metadata | More complex payloads | If clients demand centralized dashboard config |
| **Webhook Queue** | In-memory worker pool | No persistence | >10M events/day, need guaranteed delivery |
| **Search** | PostgreSQL FTS | Limited features | >1M events/tenant, need advanced search |
| **Pagination** | Cursor-based | Can't jump pages | If users demand page numbers |
| **Auth** | API Keys | No fine-grained permissions | Need user roles, OAuth, RBAC |
| **Rate Limiting** | Redis | Extra dependency | If running single-instance (use in-memory) |
| **Orchestration** | Docker Compose | No auto-scaling | >1M events/day, multi-region deployment |

---

## Lessons Learned

### What Worked Well
1. **Go's concurrency model** made worker pool trivial to implement
2. **WebSocket bidirectionality** - Enables rich interactive dashboard features
3. **PostgreSQL JSONB** - Flexible metadata without schema migrations
4. **Gemini 2.0 Flash** - Fast and cheap enough for real-time use
5. **Per-event webhook config** - More flexible than we initially thought

### What We'd Do Differently Next Time
1. **Add webhook persistence** - Even a simple Redis queue would help
2. **Structured logging** - Use zerolog or zap from the start
3. **Metrics instrumentation** - Add Prometheus metrics early
4. **Load testing** - Benchmark before assuming performance is good
5. **Error codes** - Use structured error codes (ERR_001, etc.) for debugging

### Production Readiness Checklist
- [ ] Add database migrations (golang-migrate or Alembic)
- [ ] Implement health checks for all dependencies
- [ ] Add distributed tracing (OpenTelemetry)
- [ ] Set up monitoring (Prometheus + Grafana)
- [ ] Configure log aggregation (ELK or Loki)
- [ ] Add integration tests
- [ ] Document API with OpenAPI/Swagger
- [ ] Set up CI/CD pipeline
- [ ] Implement backup/restore procedures
- [ ] Add alerting for critical failures

---

## Decision Framework

When making future technical decisions, we use this framework:

1. **MVP vs Production**: Is this MVP or production? MVP favors speed, production favors robustness
2. **Cost vs Complexity**: Does added complexity justify the benefit?
3. **Scale Requirements**: What's the expected load? (1K vs 1M vs 1B events/day)
4. **Team Expertise**: Do we have expertise to operate this technology?
5. **Operational Overhead**: Can we maintain this long-term?
6. **Exit Strategy**: If this doesn't work, how hard is it to migrate?

**Example Application:**
```
Question: Should we use Kafka instead of Redis PubSub?

1. MVP vs Production: MVP (favor speed)
2. Cost vs Complexity: Kafka adds high complexity
3. Scale Requirements: <100K events/day (Redis sufficient)
4. Team Expertise: No Kafka expertise
5. Operational Overhead: Kafka requires dedicated ops
6. Exit Strategy: Easy to migrate PubSub later

Decision: ❌ No Kafka for MVP, Redis is sufficient
```

---

## Conclusion

Every decision in Virallens was made with **MVP speed** and **production scalability** in mind. We chose simple, proven technologies where possible (PostgreSQL, Redis) and only added complexity where necessary (webhook worker pool, circuit breaker).

The system is designed to handle **10K-1M events/day** with minimal operational overhead. When you outgrow these limits, clear migration paths exist (Kafka, Elasticsearch, Kubernetes).

**Philosophy:** Start simple, measure, scale when needed. Don't over-engineer for problems you don't have yet.
