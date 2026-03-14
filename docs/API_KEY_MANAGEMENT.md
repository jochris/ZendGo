# 🔑 API Key Management Guide

Panduan lengkap mengelola API keys untuk autentikasi ZendGo.

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

## 📋 Table of Contents

1. [Overview](#overview)
2. [Creating API Keys](#creating-api-keys)
3. [Listing API Keys](#listing-api-keys)
4. [Updating API Keys](#updating-api-keys)
5. [Revoking API Keys](#revoking-api-keys)
6. [Deleting API Keys](#deleting-api-keys)
7. [Best Practices](#best-practices)

---

## Overview

### What is an API Key?

**API Key** adalah kunci autentikasi untuk mengakses ZendGo API. Setiap key unik dan dapat dikonfigurasi dengan rate limit berbeda.

### API Key Format

```
zendgo_{64 hexadecimal characters}
```

Example:
```
zendgo_cc49c7c58142a7d5841aea1173e8a6a3480a6742f112ea4b87130c2fb726ea07
```

### API Key Structure

| Field | Type | Description |
|-------|------|-------------|
| `key` | string | Unique API key value |
| `name` | string | Friendly name for the key |
| `user_id` | string | Owner user ID |
| `is_active` | boolean | Active status |
| `rate_limit` | integer | Max requests per window |
| `rate_window` | integer | Time window in seconds |
| `created_at` | timestamp | Creation time |
| `updated_at` | timestamp | Last update time |

---

## Creating API Keys

### Endpoint

```
POST /api/keys
```

### Request

```json
{
  "name": "Production API Key",
  "user_id": "user_123",
  "rate_limit": 100,
  "rate_window": 3600
}
```

### Request Fields

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `name` | string | ✅ Yes | - | Name for the API key |
| `user_id` | string | ❌ No | `""` | Owner user ID |
| `rate_limit` | integer | ❌ No | `100` | Max requests per window |
| `rate_window` | integer | ❌ No | `3600` | Window in seconds |

### Example

```bash
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Production Key",
    "user_id": "production_user",
    "rate_limit": 1000,
    "rate_window": 3600
  }'
```

### Response

```json
{
  "success": true,
  "data": {
    "api_key": "zendgo_cc49c7c58142a7d5841aea1173e8a6a3480a6742f112ea4b87130c2fb726ea07",
    "name": "Production Key",
    "user_id": "production_user",
    "rate_limit": 1000,
    "rate_window": 3600,
    "is_active": true,
    "created_at": "2026-03-14T03:25:47Z"
  },
  "message": "API key created successfully"
}
```

### ⚠️ Important

**Save the API key immediately!** It will only be shown once during creation.

---

## Listing API Keys

### Endpoint

```
GET /api/keys?user_id={user_id}
```

### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `user_id` | string | ❌ No | Filter by user ID |

### Example: List All Keys

```bash
curl http://localhost:3000/api/keys
```

### Example: Filter by User

```bash
curl "http://localhost:3000/api/keys?user_id=user_123"
```

### Response

```json
{
  "success": true,
  "data": [
    {
      "key": "zendgo_xxxxx...",
      "name": "Production Key",
      "user_id": "user_123",
      "rate_limit": 1000,
      "rate_window": 3600,
      "is_active": true,
      "created_at": "2026-03-14T03:25:47Z",
      "updated_at": "2026-03-14T03:25:47Z"
    },
    {
      "key": "zendgo_yyyyy...",
      "name": "Development Key",
      "user_id": "user_123",
      "rate_limit": 100,
      "rate_window": 3600,
      "is_active": true,
      "created_at": "2026-03-14T03:20:00Z",
      "updated_at": "2026-03-14T03:20:00Z"
    }
  ],
  "count": 2
}
```

---

## Getting API Key Details

### Endpoint

```
GET /api/keys/:key
```

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `key` | string | ✅ Yes | API key value |

### Example

```bash
curl http://localhost:3000/api/keys/zendgo_xxxxx...
```

### Response

```json
{
  "success": true,
  "data": {
    "key": "zendgo_xxxxx...",
    "name": "Production Key",
    "user_id": "user_123",
    "rate_limit": 1000,
    "rate_window": 3600,
    "is_active": true,
    "created_at": "2026-03-14T03:25:47Z",
    "updated_at": "2026-03-14T03:25:47Z"
  }
}
```

---

## Updating API Keys

### Endpoint

```
PUT /api/keys/:key
```

### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `key` | string | ✅ Yes | API key value |

### Request

```json
{
  "name": "Updated Production Key",
  "rate_limit": 2000,
  "rate_window": 7200
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | ❌ No | New name |
| `rate_limit` | integer | ❌ No | New rate limit |
| `rate_window` | integer | ❌ No | New rate window |

### Example

```bash
curl -X PUT http://localhost:3000/api/keys/zendgo_xxxxx... \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Production Key",
    "rate_limit": 2000,
    "rate_window": 7200
  }'
```

### Response

```json
{
  "success": true,
  "message": "API key updated successfully"
}
```

---

## Revoking API Keys

### Endpoint

```
DELETE /api/keys/:key
```

Revokes (deactivates) an API key without deleting it.

### Example

```bash
curl -X DELETE http://localhost:3000/api/keys/zendgo_xxxxx...
```

### Response

```json
{
  "success": true,
  "message": "API key revoked successfully"
}
```

### Effect

- API key becomes inactive
- Cannot be used for authentication
- Can be reactivated by updating `is_active` to true
- Record remains in database

---

## Deleting API Keys (Permanent)

### Endpoint

```
DELETE /api/keys/:key/permanent
```

Permanently deletes an API key from the database.

### Example

```bash
curl -X DELETE http://localhost:3000/api/keys/zendgo_xxxxx.../permanent
```

### Response

```json
{
  "success": true,
  "message": "API key deleted successfully"
}
```

### Effect

- API key is permanently removed
- Cannot be recovered
- All associated data may be affected

---

## Best Practices

### Security

1. **Store Keys Securely**
```bash
# Use environment variables
export ZENDGO_API_KEY="zendgo_xxxxx..."

# Or use .env file (not committed to git)
echo "ZENDGO_API_KEY=zendgo_xxxxx..." >> .env
```

2. **Never Expose Keys**
```
✅ Server-side only
❌ Client-side code
❌ Public repositories
❌ Logs
```

3. **Rotate Keys Periodically**
```bash
# Create new key
curl -X POST http://localhost:3000/api/keys -d '{"name":"New Key"}'

# Test new key
# Update all applications

# Revoke old key
curl -X DELETE http://localhost:3000/api/keys/OLD_KEY
```

### Organization

1. **Use Descriptive Names**
```
✅ "Production - Web App"
✅ "Staging - Testing"
✅ "Client ABC - Integration"

❌ "Key 1"
❌ "Test"
```

2. **Use User IDs**
```json
{
  "user_id": "client_abc_123"
}
```

3. **Document Keys**
```markdown
| Key Name | User ID | Purpose | Rate Limit | Created |
|----------|---------|---------|------------|---------|
| Production Web | user_123 | Main app | 1000/hour | 2026-03-14 |
| Staging | user_123 | Testing | 100/hour | 2026-03-14 |
```

### Rate Limiting

1. **Set Appropriate Limits**
```json
// Development
{
  "rate_limit": 100,
  "rate_window": 3600
}

// Production
{
  "rate_limit": 1000,
  "rate_window": 3600
}

// Enterprise
{
  "rate_limit": 10000,
  "rate_window": 3600
}
```

2. **Monitor Usage**
```bash
# Check rate limit headers
curl -i http://localhost:3000/api/messages/text \
  -H "X-API-Key: your_key"

# Response headers:
# X-RateLimit-Limit: 1000
# X-RateLimit-Remaining: 995
# X-RateLimit-Reset: 1773460000
```

### Environment Separation

```bash
# Development
{
  "name": "Development Key",
  "rate_limit": 100
}

# Staging
{
  "name": "Staging Key",
  "rate_limit": 500
}

# Production
{
  "name": "Production Key",
  "rate_limit": 2000
}
```

---

## Troubleshooting

### Problem: Invalid API Key

**Error**:
```json
{
  "success": false,
  "error": "Invalid API key",
  "message": "The provided API key is not valid or has been revoked"
}
```

**Solutions**:
1. Verify the API key is correct
2. Check if key is still active
3. Create new key if needed

### Problem: Rate Limit Exceeded

**Error**:
```json
{
  "success": false,
  "error": "Rate limit exceeded",
  "message": "You have exceeded your rate limit",
  "retry_after": 3600
}
```

**Solutions**:
1. Wait for limit to reset
2. Upgrade rate limit
3. Optimize API calls

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
