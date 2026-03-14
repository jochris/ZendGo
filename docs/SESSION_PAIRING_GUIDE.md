# 🔐 Session & Pairing Guide

Panduan lengkap mengelola WhatsApp sessions dan pairing codes di ZendGo.

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

## 📋 Table of Contents

1. [Overview](#overview)
2. [Session Management](#session-management)
3. [Pairing Code Process](#pairing-code-process)
4. [Session Lifecycle](#session-lifecycle)
5. [Multi-Session Management](#multi-session-management)
6. [Session Storage](#session-storage)
7. [Troubleshooting](#troubleshooting)
8. [Best Practices](#best-practices)

---

## Overview

### Apa itu Session?

**Session** adalah koneksi antara ZendGo dengan akun WhatsApp Anda. Setiap session mewakili satu nomor WhatsApp yang terhubung.

### Pairing Code vs QR Code

| Feature | Pairing Code | QR Code |
|---------|--------------|---------|
| **Method** | 8-digit code | QR scan |
| **Device** | Any device | Camera required |
| **Convenience** | Easier | Manual scan |
| **Support** | ✅ ZendGo | ❌ Not supported |
| **Expiry** | 15 minutes | 60 seconds |

### Session Status

| Status | Description | Action Required |
|--------|-------------|-----------------|
| `pending` | Session created, waiting for pairing | Generate pairing code |
| `pending_pairing` | Pairing code generated | Enter code on WhatsApp |
| `paired` | Successfully connected | Ready to send messages |
| `connected` | Active connection | Normal operation |
| `disconnected` | Connection lost | Reconnect or pair again |

---

## Session Management

### Create Session

**Endpoint**: `POST /api/sessions`

**Request**:
```json
{
  "phone_number": "6281234567890"
}
```

**Example**:
```bash
curl -X POST http://localhost:3000/api/sessions \
  -H "X-API-Key: your_api_key" \
  -H "Content-Type: application/json" \
  -d '{"phone_number":"6281234567890"}'
```

**Response**:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "session_id": "6281234567890_1773456789",
    "phone_number": "6281234567890",
    "status": "pending",
    "created_at": "2026-03-14T03:00:00Z"
  },
  "message": "Session created successfully. Use the session_id to generate pairing code."
}
```

### Phone Number Format

**Valid Formats**:
```
✅ 6281234567890      (Indonesia)
✅ 12025551234        (USA)
✅ 442071838750       (UK)
✅ 61412345678        (Australia)
```

**Invalid Formats**:
```
❌ +6281234567890     (No + prefix)
❌ 081234567890       (Must include country code)
❌ 62-812-3456-7890   (No special characters)
❌ (628) 123-4567     (No parentheses or spaces)
```

### Phone Number Cleaning

ZendGo otomatis membersihkan nomor telepon:

```go
// Input variations (all become 6281234567890)
"+6281234567890"
"62-812-3456-7890"
"62 (812) 3456-7890"
"62.812.3456.7890"
```

---

## Pairing Code Process

### Step-by-Step Pairing

#### Step 1: Create Session

```bash
curl -X POST http://localhost:3000/api/sessions \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{"phone_number":"6281234567890"}'
```

Response:
```json
{
  "success": true,
  "data": {
    "session_id": "6281234567890_1773456789",
    "status": "pending"
  }
}
```

#### Step 2: Generate Pairing Code

```bash
curl -X POST http://localhost:3000/api/sessions/6281234567890_1773456789/pair \
  -H "X-API-Key: zendgo_xxxxx..."
```

Response:
```json
{
  "success": true,
  "data": {
    "session_id": "6281234567890_1773456789",
    "pairing_code": "ABCD-1234",
    "expires_in": 900
  },
  "message": "Pairing code generated successfully. Enter this code on WhatsApp Web to connect.",
  "instructions": [
    "Open WhatsApp Web on your phone",
    "Go to Settings > Linked Devices",
    "Tap 'Link a Device'",
    "Enter the pairing code when prompted"
  ]
}
```

#### Step 3: Enter Pairing Code on WhatsApp

1. **Buka WhatsApp** di ponsel Anda
2. **Settings** → **Linked Devices** (Perangkat Tertaut)
3. **Link a Device** (Tautkan Perangkat)
4. **Enter pairing code**: `ABCD-1234`
5. **Wait** for connection

#### Step 4: Verify Connection

```bash
curl http://localhost:3000/api/sessions/6281234567890_1773456789/status \
  -H "X-API-Key: zendgo_xxxxx..."
```

Response (Connected):
```json
{
  "success": true,
  "data": {
    "session_id": "6281234567890_1773456789",
    "is_connected": true,
    "status": "connected"
  }
}
```

---

## Session Lifecycle

### Session States Diagram

```
┌─────────────┐
│   Created   │
│  (pending)  │
└──────┬──────┘
       │
       ▼
┌─────────────┐     ┌─────────────┐
│   Pairing   │────▶│   Paired    │
│(pending_    │     │ (connected) │
│  pairing)   │     └──────┬──────┘
└─────────────┘            │
       ▲                   │
       │                   ▼
       │            ┌─────────────┐
       └────────────│Disconnected │
                    │(disconnected│
                    └─────────────┘
```

### Get Session Details

```bash
curl http://localhost:3000/api/sessions/6281234567890_1773456789 \
  -H "X-API-Key: zendgo_xxxxx..."
```

Response:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "session_id": "6281234567890_1773456789",
    "phone_number": "6281234567890",
    "status": "paired",
    "is_connected": true,
    "device_name": "Chrome (Linux)",
    "device_manufacturer": "",
    "device_model": "",
    "platform_type": "chrome",
    "created_at": "2026-03-14T03:00:00Z",
    "last_active_at": "2026-03-14T03:10:00Z"
  }
}
```

### List All Sessions

```bash
curl http://localhost:3000/api/sessions \
  -H "X-API-Key: zendgo_xxxxx..."
```

Response:
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "session_id": "6281234567890_1773456789",
      "phone_number": "6281234567890",
      "status": "paired",
      "created_at": "2026-03-14T03:00:00Z"
    },
    {
      "id": 2,
      "session_id": "12025551234_1773456800",
      "phone_number": "12025551234",
      "status": "pending",
      "created_at": "2026-03-14T03:05:00Z"
    }
  ],
  "count": 2
}
```

### Disconnect Session

Temporarily disconnect (session saved):

```bash
curl -X POST http://localhost:3000/api/sessions/6281234567890_1773456789/disconnect \
  -H "X-API-Key: zendgo_xxxxx..."
```

Response:
```json
{
  "success": true,
  "message": "Session disconnected successfully"
}
```

### Delete Session

Permanently delete session:

```bash
curl -X DELETE http://localhost:3000/api/sessions/6281234567890_1773456789 \
  -H "X-API-Key: zendgo_xxxxx..."
```

Response:
```json
{
  "success": true,
  "message": "Session deleted successfully"
}
```

---

## Multi-Session Management

### Use Cases

1. **Multiple Business Numbers** - Manage different phone numbers
2. **Department Separation** - Sales, Support, Billing
3. **Regional Numbers** - Different countries/regions
4. **Testing** - Separate production and testing

### Example: Multi-Session Setup

```bash
# Session 1: Customer Support
curl -X POST http://localhost:3000/api/sessions \
  -H "X-API-Key: zendgo_xxxxx..." \
  -d '{"phone_number":"6281234567890"}'

# Session 2: Sales
curl -X POST http://localhost:3000/api/sessions \
  -H "X-API-Key: zendgo_xxxxx..." \
  -d '{"phone_number":"6281234567891"}'

# Session 3: Billing
curl -X POST http://localhost:3000/api/sessions \
  -H "X-API-Key: zendgo_xxxxx..." \
  -d '{"phone_number":"6281234567892"}'
```

### Sending Messages with Multiple Sessions

```bash
# Send from Support session
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: zendgo_xxxxx..." \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "message": "Hello from Support!"
  }'

# Send from Sales session
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: zendgo_xxxxx..." \
  -d '{
    "session_id": "6281234567891_1773456800",
    "recipient": "6289876543210",
    "message": "Hello from Sales!"
  }'
```

### Session Naming Convention

Recommended session_id format:
```
{phone_number}_{timestamp}
```

Example:
```
6281234567890_1773456789
12025551234_1773456800
```

---

## Session Storage

### Storage Location

Sessions disimpan di:
```
/tmp/zendgo_sessions/{session_id}.db
```

### Storage Structure

Setiap session menggunakan SQLite database terpisah:

```
/tmp/zendgo_sessions/
├── 6281234567890_1773456789.db
├── 12025551234_1773456800.db
└── 6281234567891_1773456810.db
```

### Database Contents

SQLite database berisi:
- WhatsApp credentials
- Encryption keys
- Session state
- Contact cache

### Session Persistence

**Auto-Reconnect**: Sessions automatically reconnect on server restart.

**Manual Cleanup**:
```bash
# List all session files
ls -la /tmp/zendgo_sessions/

# Remove specific session
rm /tmp/zendgo_sessions/6281234567890_1773456789.db

# Remove all sessions (careful!)
rm -rf /tmp/zendgo_sessions/*
```

---

## Troubleshooting

### Problem: Pairing Code Expired

**Error**:
```
pairing code expired
```

**Solution**:
```bash
# Generate new pairing code
curl -X POST http://localhost:3000/api/sessions/{session_id}/pair \
  -H "X-API-Key: your_api_key"
```

**Prevention**:
- Enter pairing code within 15 minutes
- Have WhatsApp ready before generating code

### Problem: Session Not Connecting

**Symptoms**: Status stays at `pending_pairing`

**Solutions**:

1. **Check Internet Connection**
```bash
# Test connectivity
ping whatsapp.com
```

2. **Verify Phone Number**
```bash
# Ensure correct format
# Should be: 6281234567890 (no +, no spaces)
```

3. **Regenerate Pairing Code**
```bash
# Delete old session
curl -X DELETE http://localhost:3000/api/sessions/{session_id} \
  -H "X-API-Key: your_api_key"

# Create new session
curl -X POST http://localhost:3000/api/sessions \
  -H "X-API-Key: your_api_key" \
  -d '{"phone_number":"6281234567890"}'
```

### Problem: Session Disconnected Frequently

**Causes**:
- Unstable internet connection
- WhatsApp server issues
- Session file corruption

**Solutions**:

1. **Check Connection Status**
```bash
curl http://localhost:3000/api/sessions/{session_id}/status \
  -H "X-API-Key: your_api_key"
```

2. **Reconnect Session**
```bash
# Disconnect
curl -X POST http://localhost:3000/api/sessions/{session_id}/disconnect \
  -H "X-API-Key: your_api_key"

# Reconnect (client will auto-reconnect)
```

3. **Check Server Logs**
```bash
# View logs
journalctl -u zendgo -f

# Or check application logs
tail -f /var/log/zendgo/app.log
```

### Problem: Cannot Send Messages

**Error**:
```
session is not paired
```

**Solution**:
```bash
# Check session status
curl http://localhost:3000/api/sessions/{session_id} \
  -H "X-API-Key: your_api_key"

# If not connected, re-pair
curl -X POST http://localhost:3000/api/sessions/{session_id}/pair \
  -H "X-API-Key: your_api_key"
```

### Problem: Pairing Code Not Working

**Symptoms**: WhatsApp rejects pairing code

**Solutions**:

1. **Verify Code Format**
```
Format: XXXX-XXXX (8 characters with dash)
Example: ABCD-1234
```

2. **Check Expiry**
```bash
# Pairing code expires in 15 minutes
# Generate new code if expired
```

3. **WhatsApp Version**
- Ensure WhatsApp is updated
- Minimum version: 2.23.20.76

---

## Best Practices

### Session Security

1. **Use Strong API Keys**
```bash
# Generate secure API key
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Production Key",
    "rate_limit": 1000,
    "rate_window": 3600
  }'
```

2. **Rotate Sessions Periodically**
```bash
# Monthly rotation schedule
# 1. Create new session
# 2. Test new session
# 3. Migrate traffic
# 4. Delete old session
```

3. **Monitor Session Activity**
```bash
# Check last active time
curl http://localhost:3000/api/sessions/{session_id} \
  -H "X-API-Key: your_api_key"
```

### Session Organization

1. **Use Descriptive Names**
```
# Good
session_id: support_6281234567890_1773456789

# Bad
session_id: session_1
```

2. **Document Sessions**
```markdown
| Session ID | Phone | Purpose | Owner |
|------------|-------|---------|-------|
| 628123... | 6281234567890 | Support | Team A |
| 120255... | 12025551234 | Sales | Team B |
```

3. **Separate Environments**
```bash
# Development
DB_NAME=zendgo_dev

# Production
DB_NAME=zendgo_production
```

### Performance Optimization

1. **Connection Pooling**
```go
// ZendGo handles this automatically
// Multiple sessions share connections
```

2. **Session Caching**
```bash
# Sessions cached in memory
# Fast lookup and reconnection
```

3. **Batch Operations**
```bash
# Send multiple messages efficiently
for recipient in "${recipients[@]}"; do
  curl -X POST http://localhost:3000/api/messages/text \
    -H "X-API-Key: $API_KEY" \
    -d "{\"session_id\":\"$SESSION_ID\",\"recipient\":\"$recipient\",\"message\":\"Hello\"}"
done
```

---

## Quick Reference

### Common Commands

```bash
# Create session
curl -X POST http://localhost:3000/api/sessions \
  -H "X-API-Key: KEY" \
  -d '{"phone_number":"6281234567890"}'

# Generate pairing code
curl -X POST http://localhost:3000/api/sessions/SESSION_ID/pair \
  -H "X-API-Key: KEY"

# Check status
curl http://localhost:3000/api/sessions/SESSION_ID/status \
  -H "X-API-Key: KEY"

# List sessions
curl http://localhost:3000/api/sessions \
  -H "X-API-Key: KEY"

# Disconnect
curl -X POST http://localhost:3000/api/sessions/SESSION_ID/disconnect \
  -H "X-API-Key: KEY"

# Delete
curl -X DELETE http://localhost:3000/api/sessions/SESSION_ID \
  -H "X-API-Key: KEY"
```

### Status Codes

| Status | HTTP Code | Meaning |
|--------|-----------|---------|
| Success | 200 | Operation successful |
| Created | 201 | Session created |
| Not Found | 404 | Session not found |
| Bad Request | 400 | Invalid phone number |
| Unauthorized | 401 | Invalid API key |

---

## Next Steps

After setting up sessions:

1. [API Key Management](API_KEY_MANAGEMENT.md) - Manage access
2. [Message Types Guide](MESSAGE_TYPES_GUIDE.md) - Send messages
3. [Rate Limiting Guide](RATE_LIMITING_GUIDE.md) - Manage limits

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
