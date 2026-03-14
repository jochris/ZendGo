# 🚀 ZendGo Production Features - Implementation Guide

Dokumentasi lengkap untuk fitur-fitur production grade yang telah diimplementasikan.

---

## ✅ Fitur yang Sudah Diimplementasikan

### 1. **📬 Webhook System** ✅
### 2. **🔄 Message Queue** ✅
### 3. **📊 Audit Logging** ✅
### 4. **🗄️ Database Optimization** ✅
### 5. **📝 Message Templates** ✅
### 6. **🔐 Advanced Security** ✅

---

## 1. 📬 Webhook System

Webhook memungkinkan notifikasi real-time ke aplikasi Anda ketika terjadi event tertentu.

### Event Types

| Event | Description |
|-------|-------------|
| `message.sent` | Pesan berhasil dikirim |
| `message.delivered` | Pesan terkirim ke penerima |
| `message.read` | Pesan dibaca oleh penerima |
| `message.failed` | Pesan gagal dikirim |
| `message.incoming` | Pesan masuk dari user |
| `session.connected` | Session WhatsApp terhubung |
| `session.disconnected` | Session WhatsApp terputus |

### API Endpoints

#### Create Webhook
```bash
POST /api/webhooks
Authorization: Bearer YOUR_API_KEY

{
  "url": "https://yourapp.com/webhook",
  "events": ["message.sent", "message.delivered"],
  "timeout": 30,
  "retry_count": 3
}
```

Response:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "url": "https://yourapp.com/webhook",
    "events": "[\"message.sent\",\"message.delivered\"]",
    "is_active": true,
    "secret": "whsec_a1b2c3d4e5f6..."
  },
  "message": "Webhook created successfully. Save the secret for verifying signatures!",
  "warning": "The secret will not be shown again!"
}
```

#### List Webhooks
```bash
GET /api/webhooks
Authorization: Bearer YOUR_API_KEY
```

#### Get Available Events
```bash
GET /api/webhooks/events
```

#### Delete Webhook
```bash
DELETE /api/webhooks/:id
Authorization: Bearer YOUR_API_KEY
```

### Webhook Payload Format

```json
{
  "event": "message.sent",
  "timestamp": "2026-03-14T10:00:00Z",
  "data": {
    "id": 123,
    "message_id": "3EB0XXXX",
    "session_id": "session_123",
    "recipient": "6281234567890",
    "type": "text",
    "status": "sent"
  }
}
```

### Verifying Webhook Signatures

```go
// Node.js Example
const crypto = require('crypto');

function verifySignature(payload, signature, secret) {
  const hmac = crypto.createHmac('sha256', secret);
  const digest = 'sha256=' + hmac.update(payload).digest('hex');
  return signature === digest;
}

// Usage
app.post('/webhook', (req, res) => {
  const signature = req.headers['x-webhook-signature'];
  const isValid = verifySignature(JSON.stringify(req.body), signature, 'whsec_...');
  
  if (!isValid) {
    return res.status(401).send('Invalid signature');
  }
  
  // Process webhook
  console.log('Webhook event:', req.body.event);
  res.send('OK');
});
```

### Headers

| Header | Description |
|--------|-------------|
| `X-Webhook-Signature` | HMAC SHA256 signature |
| `X-Webhook-Event` | Event type |
| `X-Webhook-Timestamp` | UTC timestamp |

---

## 2. 🔄 Message Queue

Async message processing dengan retry logic dan scheduled messages.

### Features

- ✅ Priority queue (1-5)
- ✅ Scheduled messages
- ✅ Automatic retry (max 3x)
- ✅ Bulk messaging
- ✅ Worker pool (5 workers default)

### API: Send via Queue

Message queue diproses otomatis di background. Tidak ada endpoint khusus - gunakan endpoint message biasa dengan parameter `queue=true` (akan ditambahkan di future update).

### Programmatic Usage

```go
// In your Go code
queueService := services.GetMessageQueueService()

// Send single message
payload := map[string]interface{}{
    "message": "Hello from queue!",
}
scheduledAt := time.Now().Add(1 * time.Hour) // Send in 1 hour

queueService.Enqueue(
    apiKey,
    sessionID,
    recipient,
    "text",
    payload,
    3, // priority (1-5)
    &scheduledAt,
)

// Send bulk messages
messages := []services.BulkMessage{
    {
        Recipient:   "628xxx",
        MessageType: "text",
        Payload:     map[string]interface{}{"message": "Hello 1"},
    },
    {
        Recipient:   "628yyy",
        MessageType: "text",
        Payload:     map[string]interface{}{"message": "Hello 2"},
    },
}

queueService.EnqueueBulk(apiKey, sessionID, messages, 3)
```

### Get Queue Stats

```bash
# Will be available at:
GET /api/queue/stats
Authorization: Bearer YOUR_API_KEY

Response:
{
  "success": true,
  "data": {
    "pending": 10,
    "processing": 5,
    "sent": 1000,
    "failed": 2,
    "workers": 5
  }
}
```

---

## 3. 📊 Audit Logging

Complete audit trail untuk security & compliance.

### API Endpoints

#### Get Audit Logs
```bash
GET /api/audit/logs?date_from=2024-01-01&date_to=2024-12-31&action=POST&limit=50&offset=0
Authorization: Bearer YOUR_API_KEY
```

Query Parameters:
| Parameter | Type | Description |
|-----------|------|-------------|
| `date_from` | date | Start date (YYYY-MM-DD) |
| `date_to` | date | End date (YYYY-MM-DD) |
| `action` | string | Filter by action (POST, GET, etc) |
| `resource` | string | Filter by resource |
| `resource_id` | string | Filter by resource ID |
| `limit` | int | Results per page (default: 50) |
| `offset` | int | Pagination offset |

#### Get Audit Summary
```bash
GET /api/audit/summary?date_from=2024-01-01&date_to=2024-12-31
Authorization: Bearer YOUR_API_KEY

Response:
{
  "success": true,
  "data": [
    {"action": "POST", "count": 500},
    {"action": "GET", "count": 1200},
    {"action": "DELETE", "count": 50}
  ]
}
```

### Audit Log Schema

```json
{
  "id": 123,
  "api_key": "zendgo_xxx",
  "action": "POST",
  "resource": "api:/api/messages/text",
  "resource_id": "",
  "ip_address": "192.168.1.1",
  "user_agent": "Mozilla/5.0...",
  "status_code": 200,
  "request_body": "",
  "response_body": "{\"success\":true,...}",
  "created_at": "2026-03-14T10:00:00Z"
}
```

---

## 4. 🗄️ Database Optimization

### Auto-created Indexes

Database migration otomatis menambahkan indexes untuk:
- `message_logs(api_key)`
- `message_logs(session_id)`
- `message_logs(message_id)`
- `message_logs(created_at)`
- `webhooks(api_key)`
- `webhook_events(webhook_id)`
- `audit_logs(api_key)`
- `audit_logs(created_at)`
- `message_templates(api_key)`
- `message_queue(api_key)`
- `message_queue(session_id)`
- `message_queue(status)`
- `message_queue(created_at)`
- `ip_whitelist(api_key)`

### Data Retention

Cleanup old data secara manual (akan ditambahkan cron job di future update):

```sql
-- Delete message logs older than 90 days
DELETE FROM message_logs 
WHERE created_at < NOW() - INTERVAL '90 days';

-- Delete audit logs older than 180 days
DELETE FROM audit_logs 
WHERE created_at < NOW() - INTERVAL '180 days';

-- Delete processed queue items older than 30 days
DELETE FROM message_queues 
WHERE processed_at < NOW() - INTERVAL '30 days' 
AND status IN ('sent', 'failed');
```

---

## 5. 📝 Message Templates

Reusable message templates dengan variable substitution.

### Template Categories

- `TRANSACTIONAL` - Transaksional (order confirmation, OTP, etc)
- `MARKETING` - Promotional messages
- `UTILITY` - Account updates, notifications

### API Endpoints

#### Create Template
```bash
POST /api/templates
Authorization: Bearer YOUR_API_KEY

{
  "name": "order_confirmation",
  "category": "TRANSACTIONAL",
  "content": "Hi {{name}}, your order {{order_id}} has been confirmed!",
  "variables": ["name", "order_id"],
  "language": "en"
}
```

#### List Templates
```bash
GET /api/templates?category=TRANSACTIONAL&status=active
Authorization: Bearer YOUR_API_KEY
```

#### Get Template
```bash
GET /api/templates/:id
Authorization: Bearer YOUR_API_KEY
```

#### Update Template
```bash
PUT /api/templates/:id
Authorization: Bearer YOUR_API_KEY

{
  "name": "order_confirmation",
  "category": "TRANSACTIONAL",
  "content": "Hello {{name}}, order {{order_id}} is confirmed!",
  "variables": ["name", "order_id"],
  "language": "en"
}
```

#### Delete Template
```bash
DELETE /api/templates/:id
Authorization: Bearer YOUR_API_KEY
```

#### Render Template
```bash
POST /api/templates/:id/render
Authorization: Bearer YOUR_API_KEY

{
  "name": "John Doe",
  "order_id": "ORD12345"
}

Response:
{
  "success": true,
  "data": {
    "template_id": 1,
    "template_name": "order_confirmation",
    "rendered": "Hi John Doe, your order ORD12345 has been confirmed!"
  }
}
```

---

## 6. 🔐 Advanced Security

### IP Whitelist/Blacklist

#### Add IP to Whitelist
```sql
INSERT INTO ip_whitelists (api_key, ip_address, type, created_at)
VALUES ('zendgo_xxx', '192.168.1.100', 'whitelist', NOW());
```

#### Add IP to Blacklist
```sql
INSERT INTO ip_whitelists (api_key, ip_address, type, created_at)
VALUES ('zendgo_xxx', '10.0.0.50', 'blacklist', NOW());
```

IP blacklist akan otomatis ditolak aksesnya, sedangkan whitelist hanya mengizinkan IP yang terdaftar (jika ada minimal 1 whitelist).

### Security Headers

Semua response otomatis include security headers:
- `X-Frame-Options: DENY` - Prevent clickjacking
- `X-Content-Type-Options: nosniff` - Prevent MIME sniffing
- `X-XSS-Protection: 1; mode=block` - XSS protection
- `Content-Security-Policy: default-src 'self'` - CSP
- `Referrer-Policy: strict-origin-when-cross-origin` - Referrer policy
- `Permissions-Policy: geolocation=(), microphone=(), camera=()` - Permissions

### Request ID

Setiap request mendapat unique ID:
- Header: `X-Request-ID`
- Format: 16 character random string
- Useful untuk tracking & debugging

---

## 📊 Database Schema

### New Tables

```sql
-- Webhooks
CREATE TABLE webhooks (
    id BIGSERIAL PRIMARY KEY,
    api_key VARCHAR(255) NOT NULL,
    url VARCHAR(255) NOT NULL,
    events TEXT NOT NULL,
    secret VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    retry_count INTEGER DEFAULT 3,
    timeout INTEGER DEFAULT 30,
    last_triggered TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Webhook Events
CREATE TABLE webhook_events (
    id BIGSERIAL PRIMARY KEY,
    webhook_id BIGINT NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    payload TEXT NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    attempts INTEGER DEFAULT 0,
    last_error TEXT,
    next_retry_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    sent_at TIMESTAMP
);

-- Audit Logs
CREATE TABLE audit_logs (
    id BIGSERIAL PRIMARY KEY,
    api_key VARCHAR(255) NOT NULL,
    action VARCHAR(100) NOT NULL,
    resource VARCHAR(255) NOT NULL,
    resource_id VARCHAR(255),
    ip_address VARCHAR(50) NOT NULL,
    user_agent TEXT,
    status_code INTEGER,
    request_body TEXT,
    response_body TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Message Templates
CREATE TABLE message_templates (
    id BIGSERIAL PRIMARY KEY,
    api_key VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(50) DEFAULT 'TRANSACTIONAL',
    content TEXT NOT NULL,
    variables TEXT,
    language VARCHAR(10) DEFAULT 'en',
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Message Queue
CREATE TABLE message_queues (
    id BIGSERIAL PRIMARY KEY,
    api_key VARCHAR(255) NOT NULL,
    session_id VARCHAR(255) NOT NULL,
    recipient VARCHAR(50) NOT NULL,
    message_type VARCHAR(50) NOT NULL,
    payload TEXT NOT NULL,
    priority INTEGER DEFAULT 3,
    status VARCHAR(50) DEFAULT 'pending',
    scheduled_at TIMESTAMP,
    max_retries INTEGER DEFAULT 3,
    retry_count INTEGER DEFAULT 0,
    last_error TEXT,
    processed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

-- IP Whitelist
CREATE TABLE ip_whitelists (
    id BIGSERIAL PRIMARY KEY,
    api_key VARCHAR(255) NOT NULL,
    ip_address VARCHAR(50) NOT NULL,
    type VARCHAR(50) DEFAULT 'whitelist',
    created_at TIMESTAMP DEFAULT NOW()
);
```

---

## 🎯 Usage Examples

### Complete Flow: Send Message with Webhook

```bash
# 1. Create webhook
curl -X POST http://localhost:3000/api/webhooks \
  -H "X-API-Key: zendgo_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://myapp.com/webhook",
    "events": ["message.sent", "message.delivered"],
    "timeout": 30,
    "retry_count": 3
  }'

# Save the secret from response!

# 2. Send message
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: zendgo_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "session_123",
    "recipient": "6281234567890",
    "message": "Hello!"
  }'

# 3. Receive webhook at your endpoint
# POST https://myapp.com/webhook
# {
#   "event": "message.sent",
#   "timestamp": "2026-03-14T10:00:00Z",
#   "data": {...}
# }
```

### Create and Use Template

```bash
# 1. Create template
curl -X POST http://localhost:3000/api/templates \
  -H "X-API-Key: zendgo_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "otp_verification",
    "category": "TRANSACTIONAL",
    "content": "Your OTP code is {{otp}}. Valid for {{minutes}} minutes.",
    "variables": ["otp", "minutes"],
    "language": "en"
  }'

# 2. Render template
curl -X POST http://localhost:3000/api/templates/1/render \
  -H "X-API-Key: zendgo_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "otp": "123456",
    "minutes": "10"
  }'

# 3. Send rendered message
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: zendgo_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "session_123",
    "recipient": "6281234567890",
    "message": "Your OTP code is 123456. Valid for 10 minutes."
  }'
```

### Query Audit Logs

```bash
# Get all POST requests from last 7 days
curl "http://localhost:3000/api/audit/logs?date_from=2024-03-07&date_to=2024-03-14&action=POST&limit=100" \
  -H "X-API-Key: zendgo_xxx"

# Get summary
curl "http://localhost:3000/api/audit/summary?date_from=2024-03-01&date_to=2024-03-31" \
  -H "X-API-Key: zendgo_xxx"
```

---

## 🔧 Configuration

### Environment Variables

```bash
# Webhook
WEBHOOK_QUEUE_SIZE=1000
WEBHOOK_WORKER_COUNT=5

# Message Queue
QUEUE_WORKER_COUNT=5
QUEUE_MAX_SIZE=10000
QUEUE_RETRY_MAX=3

# Audit Log
AUDIT_LOG_RETENTION_DAYS=180
AUDIT_LOG_ENABLED=true

# Security
IP_WHITELIST_ENABLED=false
SECURITY_HEADERS_ENABLED=true
```

---

## 📊 Monitoring

### Queue Stats

```bash
curl http://localhost:3000/metrics/json | jq '.data.database'
```

### Webhook Delivery Rate

```sql
SELECT 
    event_type,
    COUNT(*) as total,
    COUNT(CASE WHEN status = 'delivered' THEN 1 END) as delivered,
    COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed,
    ROUND(100.0 * COUNT(CASE WHEN status = 'delivered' THEN 1 END) / COUNT(*), 2) as success_rate
FROM webhook_events
WHERE created_at >= NOW() - INTERVAL '7 days'
GROUP BY event_type;
```

---

## 🚨 Troubleshooting

### Webhook Not Delivered

1. Check webhook status:
```sql
SELECT * FROM webhook_events 
WHERE webhook_id = 1 
ORDER BY created_at DESC 
LIMIT 10;
```

2. Check last_error field for failure reason

3. Verify your endpoint is accessible and returns 2xx status

### Queue Messages Stuck

1. Check queue stats:
```bash
curl http://localhost:3000/metrics/json
```

2. Reset stuck messages:
```sql
UPDATE message_queues 
SET status = 'pending', retry_count = 0 
WHERE status = 'processing' 
AND created_at < NOW() - INTERVAL '1 hour';
```

### Audit Logs Not Created

1. Check if middleware is enabled in main.go
2. Verify database connection
3. Check disk space

---

## 📈 Performance Tips

1. **Index Optimization**: Add composite indexes for frequent queries
2. **Partitioning**: Partition message_logs by date for large datasets
3. **Connection Pooling**: Tune DB_MAX_OPEN_CONNS based on load
4. **Worker Tuning**: Adjust QUEUE_WORKER_COUNT based on CPU cores
5. **Batch Operations**: Use EnqueueBulk for bulk messaging

---

**Version**: 1.0.0  
**Last Updated**: March 14, 2026

*Powered by zendgo.web.id*
