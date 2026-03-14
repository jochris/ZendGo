# 🔄 ZendGo Message Queue Guide

Panduan lengkap untuk menggunakan Message Queue di ZendGo.

---

## 🎯 Apa itu Message Queue?

Message Queue memungkinkan pengiriman pesan secara asynchronous dengan fitur:
- ✅ Scheduled messages (kirim di waktu tertentu)
- ✅ Priority queue (prioritas 1-5)
- ✅ Automatic retry (max 3x)
- ✅ Bulk messaging (kirim banyak pesan sekaligus)
- ✅ Worker pool (5 workers default)

---

## 📋 Use Cases

### 1. **Scheduled Messages**
Kirim pesan di waktu yang ditentukan:
- Reminder appointment
- Birthday wishes
- Scheduled announcements

### 2. **Priority Messages**
Prioritaskan pesan penting:
- Priority 5: OTP, urgent alerts
- Priority 3: Normal messages
- Priority 1: Marketing, newsletters

### 3. **Bulk Messaging**
Kirim ke banyak penerima:
- Broadcast messages
- Marketing campaigns
- Mass notifications

---

## 🔧 Cara Kerja

### Architecture

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
       ▼
┌─────────────────┐
│  Message Queue  │ ◄── Enqueue messages
└──────┬──────────┘
       │
       ▼
┌─────────────────┐
│  Worker Pool    │
│  (5 workers)    │ ◄── Process messages
└──────┬──────────┘
       │
       ▼
┌─────────────────┐
│  WhatsApp       │
│  Service        │ ◄── Send via Whatsmeow
└─────────────────┘
```

### Flow

1. **Enqueue**: Message ditambahkan ke queue
2. **Schedule**: Jika scheduled, tunggu waktu yang ditentukan
3. **Process**: Worker mengambil message dari queue
4. **Send**: WhatsApp service mengirim pesan
5. **Update**: Status diupdate (sent/failed)
6. **Retry**: Jika failed, retry dengan exponential backoff

---

## 📡 API Usage

### Send via Queue (Programmatic)

```go
import "zendgo/services"

// Get queue service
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
```

### Bulk Messaging

```go
messages := []services.BulkMessage{
    {
        Recipient:   "6281234567890",
        MessageType: "text",
        Payload:     map[string]interface{}{"message": "Hello 1"},
    },
    {
        Recipient:   "6289876543210",
        MessageType: "text",
        Payload:     map[string]interface{}{"message": "Hello 2"},
    },
}

ids, err := queueService.EnqueueBulk(apiKey, sessionID, messages, 3)
```

### Send Different Message Types

```go
// Text message
payload := map[string]interface{}{
    "message": "Hello!",
}

// Image message
payload := map[string]interface{}{
    "image_url": "https://example.com/image.jpg",
    "caption":   "Check this image!",
}

// Video message
payload := map[string]interface{}{
    "video_url": "https://example.com/video.mp4",
    "caption":   "Watch this!",
}

// Document message
payload := map[string]interface{}{
    "document_url": "https://example.com/doc.pdf",
    "caption":      "Here's the document",
    "file_name":    "document.pdf",
}

// Location message
payload := map[string]interface{}{
    "latitude":  -6.2088,
    "longitude": 106.8456,
    "name":      "Jakarta",
    "address":   "Jakarta, Indonesia",
}

queueService.Enqueue(apiKey, sessionID, recipient, messageType, payload, priority, scheduledAt)
```

---

## 📊 Queue Stats

### Get Stats via API

```bash
curl http://localhost:3000/metrics/json | jq '.data'
```

Response:
```json
{
  "queue": {
    "pending": 10,
    "processing": 5,
    "sent": 1000,
    "failed": 2,
    "workers": 5
  }
}
```

### Query Database

```sql
SELECT 
    status,
    COUNT(*) as count,
    AVG(EXTRACT(EPOCH FROM (processed_at - created_at))) as avg_processing_time
FROM message_queues
GROUP BY status;
```

---

## ⚙️ Configuration

### Environment Variables

```bash
# Queue settings
QUEUE_WORKER_COUNT=5
QUEUE_MAX_SIZE=10000
QUEUE_RETRY_MAX=3

# Schedule check interval (seconds)
QUEUE_SCHEDULE_INTERVAL=10
```

### Database Cleanup

```sql
-- Delete old processed messages (older than 30 days)
DELETE FROM message_queues 
WHERE processed_at < NOW() - INTERVAL '30 days'
AND status IN ('sent', 'failed');

-- Reset stuck messages (processing > 1 hour)
UPDATE message_queues 
SET status = 'pending', retry_count = 0 
WHERE status = 'processing' 
AND created_at < NOW() - INTERVAL '1 hour';
```

---

## 🔄 Retry Logic

### Retry Schedule

| Retry | Delay | Total Time |
|-------|-------|------------|
| 1 | Immediate | 0s |
| 2 | 2s | 2s |
| 3 | 4s | 6s |
| 4 | 8s | 14s |

Max retries: 3 (default)

### Failed Messages

Message akan failed jika:
- Max retries reached
- Session disconnected
- Invalid recipient
- WhatsApp service error

Check failed messages:

```sql
SELECT * FROM message_queues
WHERE status = 'failed'
ORDER BY created_at DESC
LIMIT 10;
```

---

## 📅 Scheduled Messages

### Send at Specific Time

```go
// Send tomorrow at 9 AM
tomorrow := time.Now().AddDate(0, 0, 1)
scheduledAt := time.Date(
    tomorrow.Year(),
    tomorrow.Month(),
    tomorrow.Day(),
    9, 0, 0, 0,
    time.Local,
)

queueService.Enqueue(
    apiKey,
    sessionID,
    recipient,
    "text",
    map[string]interface{}{"message": "Good morning!"},
    3,
    &scheduledAt,
)
```

### Send After Delay

```go
// Send in 30 minutes
scheduledAt := time.Now().Add(30 * time.Minute)

queueService.Enqueue(
    apiKey,
    sessionID,
    recipient,
    "text",
    map[string]interface{}{"message": "Reminder!"},
    3,
    &scheduledAt,
)
```

---

## 🎯 Priority Queue

### Priority Levels

| Priority | Value | Use Case |
|----------|-------|----------|
| Critical | 5 | OTP, emergency alerts |
| High | 4 | Important notifications |
| Normal | 3 | Regular messages |
| Low | 2 | Non-urgent updates |
| Bulk | 1 | Marketing, newsletters |

### Example

```go
// OTP message (highest priority)
queueService.Enqueue(apiKey, sessionID, recipient, "text", payload, 5, nil)

// Marketing message (lowest priority)
queueService.Enqueue(apiKey, sessionID, recipient, "text", payload, 1, nil)
```

---

## 🚨 Monitoring & Alerting

### Queue Health Check

```sql
-- Check queue backlog
SELECT 
    status,
    COUNT(*) as count,
    MIN(created_at) as oldest_message
FROM message_queues
WHERE status IN ('pending', 'processing')
GROUP BY status;
```

### Alert Conditions

Setup alerts untuk:
- Pending messages > 1000
- Failed messages > 10 in 5 minutes
- Oldest pending message > 5 minutes

### Prometheus Metrics

```
# Queue metrics
zendgo_queue_pending
zendgo_queue_processing
zendgo_queue_sent
zendgo_queue_failed
zendgo_queue_workers_active
```

---

## 💡 Best Practices

### 1. **Use Appropriate Priority**

```go
// ✅ Good: Use high priority for urgent messages
queueService.Enqueue(apiKey, sessionID, recipient, "text", otpPayload, 5, nil)

// ❌ Bad: Don't use high priority for marketing
queueService.Enqueue(apiKey, sessionID, recipient, "text", promoPayload, 5, nil)
```

### 2. **Batch Similar Messages**

```go
// ✅ Good: Use bulk for multiple recipients
messages := []BulkMessage{
    {Recipient: "628xxx", MessageType: "text", Payload: payload1},
    {Recipient: "628yyy", MessageType: "text", Payload: payload2},
}
queueService.EnqueueBulk(apiKey, sessionID, messages, 3)

// ❌ Bad: Enqueue one by one in loop
for _, recipient := range recipients {
    queueService.Enqueue(...) // Slow!
}
```

### 3. **Handle Timezones**

```go
// ✅ Good: Use specific timezone
loc, _ := time.LoadLocation("Asia/Jakarta")
scheduledAt := time.Date(2026, 3, 15, 9, 0, 0, 0, loc)

// ❌ Bad: Assume local time
scheduledAt := time.Now().Add(1 * time.Hour)
```

### 4. **Monitor Queue Size**

```go
stats, _ := queueService.GetQueueStats()
if stats["pending"].(int64) > 1000 {
    log.Warn("Queue backlog detected")
}
```

---

## 🔧 Troubleshooting

### Messages Stuck in Queue

```sql
-- Reset stuck messages
UPDATE message_queues 
SET status = 'pending', retry_count = 0 
WHERE status = 'processing' 
AND created_at < NOW() - INTERVAL '1 hour';
```

### Check Worker Status

```bash
curl http://localhost:3000/metrics/json | jq '.data.runtime.goroutines'
```

Normal: 15-20 goroutines
Low: Workers may be stuck
High: Possible bottleneck

### High Failure Rate

```sql
SELECT 
    message_type,
    COUNT(*) as total,
    COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed,
    ROUND(100.0 * COUNT(CASE WHEN status = 'failed' THEN 1 END) / COUNT(*), 2) as failure_rate
FROM message_queues
WHERE created_at >= NOW() - INTERVAL '1 hour'
GROUP BY message_type;
```

---

## 📚 Related Docs

- [Webhook Guide](WEBHOOK_GUIDE.md) - Get notified when queue messages are sent
- [API Documentation](API_DOCUMENTATION.md) - Complete API reference
- [Production Features](PRODUCTION_FEATURES.md) - All production features

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

*Powered by zendgo.web.id*
