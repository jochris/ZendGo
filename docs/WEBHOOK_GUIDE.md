# 📬 ZendGo Webhook Guide

Panduan lengkap untuk menggunakan Webhook di ZendGo.

---

## 🎯 Apa itu Webhook?

Webhook adalah cara untuk menerima notifikasi real-time dari ZendGo ketika terjadi event tertentu, seperti:
- Pesan terkirim
- Pesan dibaca
- Session terhubung/terputus
- Dan lainnya

---

## 📋 Event Types

| Event | Description | When Triggered |
|-------|-------------|----------------|
| `message.sent` | Pesan berhasil dikirim | Setelah WhatsApp mengirim pesan |
| `message.delivered` | Pesan terkirim | Pesan sampai ke device penerima |
| `message.read` | Pesan dibaca | Penerima membaca pesan (blue tick) |
| `message.failed` | Pesan gagal | Gagal mengirim setelah retry |
| `message.incoming` | Pesan masuk | Menerima pesan dari user |
| `session.connected` | Session connect | WhatsApp berhasil connect |
| `session.disconnected` | Session disconnect | WhatsApp terputus |

---

## 🔧 Setup Webhook

### 1. Create Webhook

```bash
curl -X POST http://localhost:3000/api/webhooks \
  -H "X-API-Key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://yourapp.com/webhook",
    "events": ["message.sent", "message.delivered", "message.read"],
    "timeout": 30,
    "retry_count": 3
  }'
```

### Response

```json
{
  "success": true,
  "data": {
    "id": 1,
    "url": "https://yourapp.com/webhook",
    "events": "[\"message.sent\",\"message.delivered\",\"message.read\"]",
    "is_active": true,
    "timeout": 30,
    "retry_count": 3,
    "secret": "whsec_a1b2c3d4e5f6..."
  },
  "message": "Webhook created successfully",
  "warning": "The secret will not be shown again!"
}
```

⚠️ **PENTING**: Simpan `secret` untuk verifikasi signature!

---

## 📡 Webhook Payload

### Format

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
    "status": "sent",
    "created_at": "2026-03-14T10:00:00Z"
  }
}
```

### Headers

| Header | Description |
|--------|-------------|
| `Content-Type` | `application/json` |
| `X-Webhook-Signature` | HMAC SHA256 signature |
| `X-Webhook-Event` | Event type (e.g., `message.sent`) |
| `X-Webhook-Timestamp` | UTC timestamp |

---

## 🔐 Verifying Webhook Signature

### Node.js Example

```javascript
const crypto = require('crypto');
const express = require('express');
const app = express();

app.use(express.json());

function verifySignature(payload, signature, secret) {
  const hmac = crypto.createHmac('sha256', secret);
  const digest = 'sha256=' + hmac.update(payload).digest('hex');
  return signature === digest;
}

app.post('/webhook', (req, res) => {
  const signature = req.headers['x-webhook-signature'];
  const payload = JSON.stringify(req.body);
  const secret = 'whsec_a1b2c3d4e5f6...'; // Your webhook secret
  
  if (!verifySignature(payload, signature, secret)) {
    return res.status(401).send('Invalid signature');
  }
  
  // Process webhook
  const event = req.body.event;
  const data = req.body.data;
  
  console.log(`Received event: ${event}`);
  console.log(`Data: ${JSON.stringify(data)}`);
  
  // Handle different events
  switch(event) {
    case 'message.sent':
      console.log(`Message ${data.message_id} sent successfully`);
      break;
    case 'message.delivered':
      console.log(`Message ${data.message_id} delivered`);
      break;
    case 'message.read':
      console.log(`Message ${data.message_id} read`);
      break;
    case 'message.failed':
      console.log(`Message failed: ${data.error}`);
      break;
  }
  
  res.send('OK');
});

app.listen(3001, () => {
  console.log('Webhook server listening on port 3001');
});
```

### Python Example

```python
from flask import Flask, request, abort
import hmac
import hashlib
import json

app = Flask(__name__)

def verify_signature(payload, signature, secret):
    expected = 'sha256=' + hmac.new(
        secret.encode('utf-8'),
        payload.encode('utf-8'),
        hashlib.sha256
    ).hexdigest()
    return hmac.compare_digest(expected, signature)

@app.route('/webhook', methods=['POST'])
def webhook():
    signature = request.headers.get('X-Webhook-Signature')
    payload = request.get_data(as_text=True)
    secret = 'whsec_a1b2c3d4e5f6...'  # Your webhook secret
    
    if not verify_signature(payload, signature, secret):
        abort(401)
    
    data = json.loads(payload)
    event = data['event']
    
    print(f"Received event: {event}")
    print(f"Data: {data['data']}")
    
    return 'OK', 200

if __name__ == '__main__':
    app.run(port=3001)
```

### PHP Example

```php
<?php
$secret = 'whsec_a1b2c3d4e5f6...'; // Your webhook secret
$payload = file_get_contents('php://input');
$signature = $_SERVER['HTTP_X_WEBHOOK_SIGNATURE'] ?? '';

// Verify signature
$expected = 'sha256=' . hash_hmac('sha256', $payload, $secret);

if (!hash_equals($expected, $signature)) {
    http_response_code(401);
    exit('Invalid signature');
}

// Process webhook
$data = json_decode($payload, true);
$event = $data['event'];

error_log("Received event: {$event}");
error_log("Data: " . json_encode($data['data']));

http_response_code(200);
echo 'OK';
?>
```

---

## 🛠️ API Reference

### List Webhooks

```bash
curl -X GET http://localhost:3000/api/webhooks \
  -H "X-API-Key: YOUR_API_KEY"
```

Response:
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "url": "https://yourapp.com/webhook",
      "events": "[\"message.sent\",\"message.delivered\"]",
      "is_active": true,
      "timeout": 30,
      "retry_count": 3,
      "last_triggered": "2026-03-14T10:00:00Z",
      "created_at": "2026-03-14T09:00:00Z"
    }
  ],
  "count": 1
}
```

### Get Available Events

```bash
curl -X GET http://localhost:3000/api/webhooks/events
```

Response:
```json
{
  "success": true,
  "data": [
    {
      "event": "message.sent",
      "description": "Triggered when a message is sent successfully"
    },
    {
      "event": "message.delivered",
      "description": "Triggered when a message is delivered"
    },
    {
      "event": "message.read",
      "description": "Triggered when a message is read"
    },
    {
      "event": "message.failed",
      "description": "Triggered when a message fails to send"
    },
    {
      "event": "message.incoming",
      "description": "Triggered when a message is received"
    },
    {
      "event": "session.connected",
      "description": "Triggered when a session connects"
    },
    {
      "event": "session.disconnected",
      "description": "Triggered when a session disconnects"
    }
  ]
}
```

### Delete Webhook

```bash
curl -X DELETE http://localhost:3000/api/webhooks/1 \
  -H "X-API-Key: YOUR_API_KEY"
```

---

## 🔄 Retry Logic

Webhook akan retry otomatis jika:
- Endpoint tidak merespon (timeout)
- Response status code 5xx
- Network error

### Retry Schedule

| Attempt | Delay |
|---------|-------|
| 1 | Immediate |
| 2 | 2 seconds |
| 3 | 4 seconds |
| 4 | 8 seconds |
| ... | Exponential backoff |

Max retry: 3 (configurable saat create webhook)

---

## 📊 Monitoring

### Check Webhook Events

```sql
SELECT 
    event_type,
    status,
    COUNT(*) as count,
    MAX(created_at) as last_attempt
FROM webhook_events
WHERE webhook_id = 1
GROUP BY event_type, status
ORDER BY last_attempt DESC;
```

### Failed Events

```sql
SELECT * FROM webhook_events
WHERE status = 'failed'
ORDER BY created_at DESC
LIMIT 10;
```

---

## 🚨 Troubleshooting

### Webhook Not Received

1. **Check endpoint accessibility**
   ```bash
   curl -X POST https://yourapp.com/webhook \
     -H "Content-Type: application/json" \
     -d '{"test": true}'
   ```

2. **Check webhook logs**
   ```sql
   SELECT * FROM webhook_events 
   WHERE webhook_id = 1 
   ORDER BY created_at DESC 
   LIMIT 20;
   ```

3. **Verify signature**
   - Pastikan menggunakan secret yang benar
   - Pastikan payload tidak dimodifikasi

### Invalid Signature Error

- Pastikan secret sama dengan yang di response create webhook
- Pastikan payload yang di-hash adalah raw JSON string (bukan parsed object)
- Pastikan encoding UTF-8

### Timeout Issues

- Default timeout: 30 seconds
- Increase timeout jika endpoint lambat
- Optimize endpoint response time

---

## 💡 Best Practices

1. **Respond Quickly**
   - Return 200 OK secepatnya
   - Process data asynchronously jika perlu

2. **Verify Signatures**
   - Selalu verify signature
   - Reject requests dengan invalid signature

3. **Handle Retries**
   - Implement idempotency
   - Track processed events

4. **Monitor Failures**
   - Setup alerts untuk failed webhooks
   - Log semua webhook events

5. **Use HTTPS**
   - Selalu gunakan HTTPS untuk production
   - Prevent man-in-the-middle attacks

---

## 📚 Related Docs

- [API Documentation](API_DOCUMENTATION.md)
- [Production Features](PRODUCTION_FEATURES.md)
- [Security Guide](SECURITY_GUIDE.md)

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

*Powered by zendgo.web.id*
