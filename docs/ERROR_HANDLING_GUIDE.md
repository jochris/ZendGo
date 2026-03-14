# ⚠️ Error Handling Guide

Panduan lengkap menangani errors di ZendGo WhatsApp Gateway.

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

## 📋 Table of Contents

1. [Error Response Format](#error-response-format)
2. [HTTP Status Codes](#http-status-codes)
3. [Common Errors](#common-errors)
4. [Error Handling by Category](#error-handling-by-category)
5. [Best Practices](#best-practices)
6. [Troubleshooting](#troubleshooting)

---

## Error Response Format

### Standard Error Response

```json
{
  "success": false,
  "error": "Error type",
  "message": "Detailed error description"
}
```

### Fields

| Field | Type | Description |
|-------|------|-------------|
| `success` | boolean | Always `false` for errors |
| `error` | string | Error type/category |
| `message` | string | Human-readable description |

---

## HTTP Status Codes

### Success Codes

| Code | Meaning | Description |
|------|---------|-------------|
| 200 | OK | Request successful |
| 201 | Created | Resource created successfully |

### Client Error Codes

| Code | Meaning | Description |
|------|---------|-------------|
| 400 | Bad Request | Invalid request format |
| 401 | Unauthorized | Invalid/missing API key |
| 404 | Not Found | Resource not found |
| 429 | Too Many Requests | Rate limit exceeded |

### Server Error Codes

| Code | Meaning | Description |
|------|---------|-------------|
| 500 | Internal Server Error | Server error |

---

## Common Errors

### 400 Bad Request

**Error**:
```json
{
  "success": false,
  "error": "Invalid request",
  "message": "Key: 'CreateSessionRequest.PhoneNumber' Error:Field validation for 'PhoneNumber' failed on the 'required' tag"
}
```

**Causes**:
- Missing required fields
- Invalid field format
- Validation failed

**Solution**:
```json
// ❌ Wrong
{
  "phone_number": ""
}

// ✅ Correct
{
  "phone_number": "6281234567890"
}
```

---

### 401 Unauthorized

**Error**:
```json
{
  "success": false,
  "error": "Invalid API key",
  "message": "The provided API key is not valid or has been revoked"
}
```

**Causes**:
- API key incorrect
- API key revoked
- API key not provided

**Solution**:
```bash
# Include API key in header
curl -H "X-API-Key: zendgo_xxxxx..." ...

# Or
curl -H "Authorization: Bearer zendgo_xxxxx..." ...
```

---

### 404 Not Found

**Error**:
```json
{
  "success": false,
  "error": "Session not found"
}
```

**Causes**:
- Session ID doesn't exist
- Session was deleted

**Solution**:
```bash
# Create new session
curl -X POST http://localhost:3000/api/sessions \
  -H "X-API-Key: KEY" \
  -d '{"phone_number":"6281234567890"}'
```

---

### 429 Too Many Requests

**Error**:
```json
{
  "success": false,
  "error": "Rate limit exceeded",
  "message": "You have exceeded your rate limit. Please try again later.",
  "retry_after": 3600
}
```

**Causes**:
- Too many requests in time window

**Solution**:
```javascript
// Wait and retry
setTimeout(() => {
  sendMessage(data);
}, retryAfter * 1000);
```

---

### 500 Internal Server Error

**Error**:
```json
{
  "success": false,
  "error": "Failed to send message",
  "message": "session is not paired"
}
```

**Causes**:
- Session not connected
- Database error
- WhatsApp connection issue

**Solution**:
```bash
# Check session status
curl http://localhost:3000/api/sessions/SESSION_ID/status

# Re-pair if needed
curl -X POST http://localhost:3000/api/sessions/SESSION_ID/pair
```

---

## Error Handling by Category

### Authentication Errors

#### Missing API Key

**Error**:
```json
{
  "success": false,
  "error": "API key is required",
  "message": "Please provide your API key in X-API-Key header or Authorization: Bearer header"
}
```

**Fix**:
```bash
curl -H "X-API-Key: your_api_key" ...
```

#### Invalid API Key

**Error**:
```json
{
  "success": false,
  "error": "Invalid API key",
  "message": "The provided API key is not valid or has been revoked"
}
```

**Fix**:
1. Verify API key is correct
2. Check if key is active
3. Create new key if needed

---

### Session Errors

#### Session Not Found

**Error**:
```json
{
  "success": false,
  "error": "Session not found"
}
```

**Fix**:
```bash
# List sessions
curl http://localhost:3000/api/sessions

# Create new session
curl -X POST http://localhost:3000/api/sessions \
  -d '{"phone_number":"6281234567890"}'
```

#### Session Not Paired

**Error**:
```json
{
  "success": false,
  "error": "Failed to send message",
  "message": "session is not paired"
}
```

**Fix**:
```bash
# Generate pairing code
curl -X POST http://localhost:3000/api/sessions/SESSION_ID/pair

# Complete pairing on WhatsApp
```

---

### Message Errors

#### Invalid Recipient

**Error**:
```json
{
  "success": false,
  "error": "Failed to send message",
  "message": "invalid recipient: invalid JID"
}
```

**Fix**:
```json
// ❌ Wrong
{"recipient": "+6281234567890"}

// ✅ Correct
{"recipient": "6281234567890"}
```

#### Media Download Failed

**Error**:
```json
{
  "success": false,
  "error": "Failed to send image",
  "message": "failed to download image: failed to download: Get \"URL\": dial tcp: no such host"
}
```

**Fix**:
```json
// ❌ Wrong - localhost URL
{"image_url": "http://localhost/image.jpg"}

// ✅ Correct - public URL
{"image_url": "https://cdn.example.com/image.jpg"}
```

---

### Rate Limit Errors

#### Rate Limit Exceeded

**Error**:
```json
{
  "success": false,
  "error": "Rate limit exceeded",
  "message": "You have exceeded your rate limit",
  "retry_after": 3600
}
```

**Fix**:
1. Wait for limit to reset
2. Upgrade rate limit
3. Optimize API calls

---

## Best Practices

### 1. Always Check Response Status

```javascript
const response = await fetch('/api/messages/text', options);
const data = await response.json();

if (!response.ok) {
  console.error('Error:', data.error, data.message);
  handleErrorResponse(data);
  return;
}

// Process success
console.log('Success:', data);
```

### 2. Implement Retry Logic

```javascript
async function sendWithRetry(data, maxRetries = 3) {
  for (let i = 0; i < maxRetries; i++) {
    try {
      const response = await sendMessage(data);
      
      if (response.success) {
        return response;
      }
      
      // Check if retryable error
      if (!isRetryableError(response.error)) {
        throw new Error(response.message);
      }
      
    } catch (error) {
      if (i === maxRetries - 1) throw error;
      
      // Wait before retry (exponential backoff)
      await sleep(Math.pow(2, i) * 1000);
    }
  }
}

function isRetryableError(error) {
  const retryable = [
    'Rate limit exceeded',
    'Connection timeout',
    'Server error'
  ];
  return retryable.includes(error);
}
```

### 3. Log Errors Properly

```javascript
async function sendMessage(data) {
  try {
    const response = await fetch('/api/messages/text', {
      method: 'POST',
      headers: headers,
      body: JSON.stringify(data)
    });
    
    const result = await response.json();
    
    if (!result.success) {
      console.error('API Error:', {
        error: result.error,
        message: result.message,
        status: response.status,
        timestamp: new Date().toISOString(),
        data: data
      });
      
      // Handle specific errors
      switch (result.error) {
        case 'Rate limit exceeded':
          await handleRateLimit(result);
          break;
        case 'Invalid API key':
          await handleAuthError();
          break;
        default:
          throw new Error(result.message);
      }
    }
    
    return result;
    
  } catch (error) {
    console.error('Network Error:', {
      message: error.message,
      stack: error.stack,
      timestamp: new Date().toISOString()
    });
    throw error;
  }
}
```

### 4. Validate Input Before Sending

```javascript
function validateMessage(data) {
  const errors = [];
  
  if (!data.session_id) {
    errors.push('session_id is required');
  }
  
  if (!data.recipient) {
    errors.push('recipient is required');
  } else if (!/^\d+$/.test(data.recipient)) {
    errors.push('recipient must be digits only');
  }
  
  if (!data.message) {
    errors.push('message is required');
  }
  
  if (errors.length > 0) {
    throw new Error('Validation failed: ' + errors.join(', '));
  }
}

// Usage
try {
  validateMessage(data);
  await sendMessage(data);
} catch (error) {
  console.error('Validation Error:', error.message);
}
```

### 5. Handle Specific Error Types

```javascript
class ZendGoError extends Error {
  constructor(error, message, statusCode) {
    super(message);
    this.name = 'ZendGoError';
    this.error = error;
    this.statusCode = statusCode;
  }
}

async function handleAPIResponse(response) {
  const data = await response.json();
  
  if (!data.success) {
    switch (response.status) {
      case 400:
        throw new ZendGoError(data.error, data.message, 400);
      case 401:
        throw new ZendGoError(data.error, data.message, 401);
      case 404:
        throw new ZendGoError(data.error, data.message, 404);
      case 429:
        throw new ZendGoError(data.error, data.message, 429);
      case 500:
        throw new ZendGoError(data.error, data.message, 500);
      default:
        throw new ZendGoError(data.error, data.message, response.status);
    }
  }
  
  return data;
}

// Usage
try {
  await handleAPIResponse(response);
} catch (error) {
  if (error instanceof ZendGoError) {
    switch (error.statusCode) {
      case 401:
        // Refresh API key
        break;
      case 429:
        // Wait and retry
        break;
      case 500:
        // Contact support
        break;
    }
  }
}
```

---

## Troubleshooting

### Debug Mode

Enable debug logging:

```bash
# In .env
GIN_MODE=debug
LOG_LEVEL=debug
```

### Check Server Logs

```bash
# Systemd service
journalctl -u zendgo -f

# Docker
docker-compose logs -f zendgo

# Direct log file
tail -f /var/log/zendgo/app.log
```

### Test Connectivity

```bash
# Health check
curl http://localhost:3000/health

# Test API key
curl -H "X-API-Key: KEY" http://localhost:3000/api/sessions
```

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
