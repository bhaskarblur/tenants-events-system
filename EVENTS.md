# Event Types Documentation

This document describes all event types supported by the Virallens event ingestion system, including webhook delivery configurations embedded in event metadata.

---

## 🔧 Webhook Configuration Model

**Design Decision:** Each event carries its own webhook delivery configuration in the `metadata` field under `__webhook_config`.

### Why Per-Event Configuration?

**Approach:**
```json
{
  "metadata": {
    "user_id": "user-123",
    "__webhook_config": {
      "enabled": true,
      "priority": "high|normal|low",
      "max_retries": 3,
      "timeout_seconds": 10
    }
  }
}
```

**Benefits:**
- ✅ **Dynamic control** - Enable webhooks based on event data
  - Example: Only webhook payments > $1000
  - Example: Only webhook suspicious login attempts
- ✅ **No DB lookup** - Config is in the event payload
- ✅ **Event-specific behavior** - Different retries per importance
- ✅ **Faster processing** - Backend doesn't query tenant config table

**Alternative (Rejected):**
Tenant Dashboard sets fixed configs per event type globally. This was rejected because:
- ❌ Requires extra DB query on every event ingestion
- ❌ Complex mapping logic (event type → config lookup)
- ❌ Less flexible (can't have conditional webhooks)
- ❌ More development time for config UI

**See [ASSUMPTIONS-TRADEOFFS.md](ASSUMPTIONS-TRADEOFFS.md#6-per-event-webhook-configuration-vs-tenant-level-config) for full analysis.**

---

## Event Categories

### 1. User Events (Webhook Enabled)
Events related to user lifecycle and activities.

#### `user.signup`
**Description**: Triggered when a new user signs up
**Webhook**: ✅ Enabled
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "user.signup",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "user_id": "user-123",
    "email": "user@example.com",
    "signup_method": "email|google|github",
    "country": "US",
    "plan": "free|pro|enterprise",
    "__webhook_config": {
      "enabled": true,
      "priority": "normal",
      "max_retries": 2,
      "timeout_seconds": 10
    }
  }
}
```

#### `user.login`
**Description**: User authentication event
**Webhook**: ✅ Enabled
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "user.login",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "user_id": "user-123",
    "ip_address": "192.168.1.1",
    "device": "desktop|mobile|tablet",
    "browser": "chrome|firefox|safari",
    "__webhook_config": {
      "enabled": true,
      "priority": "low",
      "max_retries": 1,
      "timeout_seconds": 5
    }
  }
}
```

#### `user.logout`
**Description**: User logout event
**Webhook**: ❌ Not enabled (low priority)
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "user.logout",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "user_id": "user-123",
    "session_duration_seconds": 3600
  }
}
```

#### `user.profile_updated`
**Description**: User profile modification
**Webhook**: ✅ Enabled
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "user.profile_updated",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "user_id": "user-123",
    "fields_updated": ["name", "avatar", "bio"],
    "updated_by": "user|admin"
  }
}
```

#### `user.deleted`
**Description**: User account deletion
**Webhook**: ✅ Enabled (critical)
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "user.deleted",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "user_id": "user-123",
    "deletion_reason": "user_request|admin_action|gdpr",
    "data_retention_days": 30
  }
}
```

---

### 2. Payment Events (Webhook Enabled - High Priority)
Financial transaction events with retry guarantees.

#### `payment.success`
**Description**: Successful payment transaction
**Webhook**: ✅ Enabled (with retries)
**Retry Policy**: Max 3 retries with exponential backoff
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "payment.success",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "transaction_id": "txn-abc12,
    "__webhook_config": {
      "enabled": true,
      "priority": "high",
      "max_retries": 3,
      "timeout_seconds": 10
    }
  }
}
```

**Conditional Webhook Example:**
```json
{
  "metadata": {
    "amount": 1500.00,
    "__webhook_config": {
      "enabled": true,
      "priority": "high",
      "max_retries": 5,
      "timeout_seconds": 15,
      "reason": "High-value transaction requires immediate notification"
    }3",
    "user_id": "user-123",
    "amount": 49.99,
    "currency": "USD",
    "payment_method",
    "__webhook_config": {
      "enabled": true,
      "priority": "high",
      "max_retries": 3,
      "timeout_seconds": 10
    }: "card|paypal|bank_transfer",
    "subscription_id": "sub-xyz",
    "invoice_url": "https://..."
  }
}
```

#### `payment.failed`
**Description**: Failed payment attempt
**Webhook**: ✅ Enabled (critical)
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "payment.failed",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "transaction_id": "txn-abc123",
    "user_id": "user-123",
    "amount": 49.99,
    "currency": "USD",
    "failure_reason": "insufficient_funds|card_declined|invalid_card",
    "retry_count": 2
  }
}
```

#### `payment.refunded`
**Description**: Payment refund processed
**Webhook**: ✅ Enabled
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "payment.refunded",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "original_transaction_id": "txn-abc123",
    "refund_id": "ref-xyz789",
    "user_id": "user-123",
    "amount": 49.99,
    "currency": "USD",
    "reason": "customer_request|fraudulent|duplicate"
  }
}
```

---

### 3. Subscription Events (Webhook Enabled)

#### `subscription.created`
**Description**: New subscription started
**Webhook**: ✅ Enabled
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "subscription.created",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "subscription_id": "sub-xyz",
    "user_id": "user-123",
    "plan": "pro|enterprise",
    "billing_cycle": "monthly|yearly",
    "trial_days": 14,
    "next_billing_date": "2026-03-05"
  }
}
```

#### `subscription.cancelled`
**Description**: Subscription cancellation
**Webhook**: ✅ Enabled (critical)
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "subscription.cancelled",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "subscription_id": "sub-xyz",
    "user_id": "user-123",
    "cancellation_reason": "too_expensive|missing_features|found_alternative",
    "effective_date": "2026-02-28",
    "refund_issued": false
  }
}
```

#### `subscription.renewed`
**Description**: Subscription renewal
**Webhook**: ✅ Enabled
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "subscription.renewed",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "subscription_id": "sub-xyz",
    "user_id": "user-123",
    "plan": "pro",
    "amount_charged": 49.99,
    "next_billing_date": "2026-03-05"
  }
}
```

---

### 4. Product Events (Webhook Optional)

#### `product.viewed`
**Description**: Product page view
**Webhook**: ❌ Not enabled (high volume, analytics only)
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "product.viewed",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "product_id": "prod-123",
    "user_id": "user-123",
    "category": "electronics",
    "price": 299.99,
    "source": "search|recommendation|direct",
    "__webhook_config": {
      "enabled": false,
      "reason": "High-volume event, analytics only"
    }
  }
}
```

#### `product.added_to_cart`
**Description**: Product added to shopping cart
**Webhook**: ✅ Enabled (for remarketing)
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "product.added_to_cart",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "product_id": "prod-123",
    "user_id": "user-123",
    "quantity": 2,
    "cart_value": 599.98
  }
}
```

#### `order.completed`
**Description**: Order successfully completed
**Webhook**: ✅ Enabled (with retries)
**Retry Policy**: Max 3 retries
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "order.completed",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "order_id": "order-abc123",
    "user_id": "user-123",
    "total_amount": 599.98,
    "items_count": 3,
    "shipping_address": {...},
    "estimated_delivery": "2026-02-10"
  }
}
```

---

### 5. System Events (Webhook Selective)

#### `system.error`
**Description**: System error or exception
**Webhook**: ✅ Enabled (critical alerts)
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "system.error",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "error_code": "500",
    "error_message": "Database connection timeout",
    "service": "api|database|cache",
    "severity": "low|medium|high|critical",
    "stack_trace": "..."
  }
}
```

#### `system.maintenance`
**Description**: Scheduled maintenance window
**Webhook**: ✅ Enabled
**Payload Example**:
```json
{
  "tenant_id": "uuid",
  "event_type": "system.maintenance",
  "timestamp": "2026-02-05T10:30:00Z",
  "metadata": {
    "maintenance_window_start": "2026-02-06T02:00:00Z",
    "maintenance_window_end": "2026-02-06T04:00:00Z",
    "affected_services": ["api", "dashboard"],
    "reason": "database_upgrade"
  }
}
```

---

## Webhook Delivery Guarantees

### Webhook Config Schema

```typescript
interface WebhookConfig {
  enabled: boolean;              // Whether to deliver via webhook
  priority?: "high" | "normal" | "low";  // Queue priority (default: normal)
  max_retries?: number;          // Max retry attempts (default: 3)
  timeout_seconds?: number;      // HTTP timeout (default: 10)
  reason?: string;               // Optional explanation for config
}
```

**How Backend Uses This:**
1. Event ingested with `__webhook_config` in metadata
2. If `enabled: false`, event is stored but no webhook queued
3. If `enabled: true`, webhook job created with specified config
4. Worker pool processes jobs respecting priority and retry settings
5. Circuit breaker monitors failures per destination URL

### Priority Levels

**High Priority** (processed first):
- Payment events (`payment.success`, `payment.failed`, `payment.refunded`)
- Critical user events (`user.deleted`)
- Order completion (`order.completed`)
- System errors (`system.error`)

**Normal Priority** (default):
- User signup/profile updates
- Subscription events
- Product cart events

**Low Priority** (background processing):
- User login events
- Non-critical notifications

### Enabled Event Types
Events that trigger webhooks:
- ✅ `user.signup`
- ✅ `user.login`
- ✅ `user.profile_updated`
- ✅ `user.deleted`
- ✅ `payment.success` (with retry)
- ✅ `payment.failed` (with retry)
- ✅ `payment.refunded` (with retry)
- ✅ `subscription.created`
- ✅ `subscription.cancelled`
- ✅ `subscription.renewed`
- ✅ `product.added_to_cart`
- ✅ `order.completed` (with retry)
- ✅ `system.error`
- ✅ `system.maintenance`

### Disabled Event Types
Events that don't trigger webhooks (stored only):
- ❌ `user.logout` (low priority)
- ❌ `product.viewed` (high volume)

---

## Retry & Circuit Breaker Configuration

### Retry Policy
- **Max Retries**: 3 attempts
- **Backoff Strategy**: Exponential (1s, 2s, 4s)
- **Timeout**: 10 seconds per attempt
- **Circuit Breaker**: Opens after 5 consecutive failures
- **Circuit Reset**: 60 seconds

### Critical Events (Priority Retry)
Payment and subscription events get priority in the webhook queue:
- `payment.*`
- `subscription.*`
- `order.completed`
- `user.deleted`

### Webhook Delivery Architecture
```
Event Ingested
    ↓
Redis PubSub → Webhook Manager
    ↓
Job Queue (Buffered Channel, size: 1000)
    ↓
Worker Pool (10 concurrent workers)
    ↓
Fan-out: HTTP POST with Retry Logic
    ↓
Fan-in: Success/Failure Logging
```

### Worker Pool Configuration
- **Workers**: 10 concurrent goroutines
- **Queue Size**: 1000 buffered jobs
- **Job Timeout**: 30 seconds total (including retries)
- **Graceful Shutdown**: Wait for in-flight jobs

---

## Integration Examples

### Slack Webhook
```bash
POST /api/v1/webhooks
{
  "url": "https://hooks.slack.com/services/YOUR/WEBHOOK/URL",
  "event_types": ["payment.success", "user.signup", "system.error"]
}
```

### Discord Webhook
```bash
POST /api/v1/webhooks
{
  "url": "https://discord.com/api/webhooks/YOUR_WEBHOOK_ID/YOUR_TOKEN",
  "event_types": ["order.completed", "subscription.cancelled"]
}
```

### Custom Backend
```bash
POST /api/v1/webhooks
{
  "url": "https://your-api.com/events/callback",
  "event_types": ["*"]  # All webhook-enabled events
}
```

---

## Best Practices

1. **Idempotency**: Your webhook endpoints should handle duplicate events
2. **Fast Response**: Respond with 2xx within 5 seconds to avoid retries
3. **Async Processing**: Queue webhook payload for async processing
4. **Security**: Validate `X-Tenant-ID` header matches your tenant
5. **Monitoring**: Track webhook delivery rates in your dashboard
