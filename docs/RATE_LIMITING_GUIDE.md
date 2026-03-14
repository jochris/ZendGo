# 📊 Rate Limiting Guide

Panduan lengkap memahami dan mengelola rate limiting di ZendGo.

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

## 📋 Table of Contents

1. [Overview](#overview)
2. [How Rate Limiting Works](#how-rate-limiting-works)
3. [Default Limits](#default-limits)
4. [Custom Rate Limits](#custom-rate-limits)
5. [Rate Limit Headers](#rate-limit-headers)
6. [Handling Rate Limit Errors](#handling-rate-limit-errors)
7. [Best Practices](#best-practices)

---

## Overview

### What is Rate Limiting?

**Rate Limiting** membatasi jumlah request API yang dapat dilakukan dalam periode waktu tertentu untuk mencegah abuse dan memastikan stabilitas sistem.

### Why Rate Limiting?

- ✅ Prevent API abuse
- ✅ Ensure fair usage
- ✅ Protect server resources
- ✅ Maintain service quality
- ✅ Prevent DDoS attacks

---

## How Rate Limiting Works

### Mechanism

```
┌─────────────────────────────────────────┐
│  Request Arrives                        │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│  Check API Key Rate Limit               │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│  Count Requests in Current Window       │
└──────────────┬──────────────────────────┘
               │
        ┌──────┴──────┐
        │             │
        ▼             ▼
┌──────────┐   ┌──────────┐
│  Under   │   │  Over    │
│  Limit   │   │  Limit   │
└────┬─────┘   └────┬─────┘
     │              │
     ▼              ▼
┌─────────┐   ┌──────────┐
│ Process │   │  Return  │
│ Request │   │  429     │
└─────────┘   └──────────┘
```

### Window-Based Limiting

ZendGo menggunakan **sliding window** algorithm:

```
Time Window: 1 hour (3600 seconds)
Limit: 100 requests

00:00 ──────┬─────────┬─────────┬───────▶
            │         │         │
         Request 1  Request 50  Request 100
                                    ↓
                              Limit Reached
                              Wait for reset
```

---

## Default Limits

### Default Configuration

| Parameter | Value | Description |
|-----------|-------|-------------|
| **Rate Limit Count** | 100 | Max requests per window |
| **Rate Limit Window** | 3600s | Window duration (1 hour) |

### Effective Rate

```
100 requests / 3600 seconds = 0.028 requests/second
Or: 1 request every 36 seconds
Or: 100 requests per hour
```

### Per-Endpoint Limiting

Rate limiting is applied **per endpoint**:

```
POST /api/messages/text     - 100 requests/hour
POST /api/messages/image    - 100 requests/hour
GET  /api/sessions          - 100 requests/hour
```

Each endpoint has its own counter.

---

## Custom Rate Limits

### Set Custom Limits on Creation

```bash
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Premium Key",
    "user_id": "premium_user",
    "rate_limit": 1000,
    "rate_window": 3600
  }'
```

### Rate Limit Tiers

| Tier | Rate Limit | Window | Use Case |
|------|------------|--------|----------|
| **Free** | 100/hour | 3600s | Testing, small projects |
| **Basic** | 500/hour | 3600s | Small businesses |
| **Pro** | 2000/hour | 3600s | Medium businesses |
| **Enterprise** | 10000/hour | 3600s | Large scale |

### Custom Window Examples

```json
// 10 requests per minute
{
  "rate_limit": 10,
  "rate_window": 60
}

// 1000 requests per day
{
  "rate_limit": 1000,
  "rate_window": 86400
}

// 500 requests per 15 minutes
{
  "rate_limit": 500,
  "rate_window": 900
}
```

---

## Rate Limit Headers

### Response Headers

Every API response includes rate limit information:

```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1773460000
```

### Header Descriptions

| Header | Description | Example |
|--------|-------------|---------|
| `X-RateLimit-Limit` | Maximum requests per window | 100 |
| `X-RateLimit-Remaining` | Remaining requests in window | 95 |
| `X-RateLimit-Reset` | Unix timestamp when limit resets | 1773460000 |

### Example Response

```bash
curl -i http://localhost:3000/api/messages/text \
  -H "X-API-Key: your_key" \
  -d '{"session_id":"xxx","recipient":"xxx","message":"Hello"}'
```

Response:
```
HTTP/1.1 200 OK
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 99
X-RateLimit-Reset: 1773460000
Content-Type: application/json

{
  "success": true,
  "data": {...}
}
```

---

## Handling Rate Limit Errors

### Error Response

When rate limit is exceeded:

```json
{
  "success": false,
  "error": "Rate limit exceeded",
  "message": "You have exceeded your rate limit. Please try again later.",
  "retry_after": 3600
}
```

### HTTP Status Code

```
HTTP/1.1 429 Too Many Requests
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1773460000
Retry-After: 3600
```

### Retry-After Header

```
Retry-After: 3600
```

Seconds until you can retry.

### Client-Side Handling

**JavaScript Example**:
```javascript
async function sendMessage(data) {
  try {
    const response = await fetch('/api/messages/text', {
      method: 'POST',
      headers: {
        'X-API-Key': API_KEY,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(data)
    });

    if (response.status === 429) {
      const retryAfter = response.headers.get('Retry-After');
      console.log(`Rate limited. Retry after ${retryAfter} seconds`);
      
      // Wait and retry
      await sleep(retryAfter * 1000);
      return sendMessage(data);
    }

    return await response.json();
  } catch (error) {
    console.error('Error:', error);
  }
}

function sleep(ms) {
  return new Promise(resolve => setTimeout(resolve, ms));
}
```

**Python Example**:
```python
import time
import requests

def send_message(data, api_key, max_retries=3):
    for attempt in range(max_retries):
        response = requests.post(
            'http://localhost:3000/api/messages/text',
            headers={'X-API-Key': api_key},
            json=data
        )
        
        if response.status_code == 429:
            retry_after = int(response.headers.get('Retry-After', 60))
            print(f"Rate limited. Waiting {retry_after} seconds...")
            time.sleep(retry_after)
            continue
            
        return response.json()
    
    raise Exception("Max retries exceeded")
```

---

## Best Practices

### 1. Monitor Rate Limits

Always check rate limit headers:

```javascript
const response = await fetch('/api/messages/text', options);
const remaining = response.headers.get('X-RateLimit-Remaining');
const reset = response.headers.get('X-RateLimit-Reset');

console.log(`Remaining: ${remaining}, Reset: ${reset}`);
```

### 2. Implement Exponential Backoff

```javascript
async function requestWithBackoff(data, maxRetries = 5) {
  for (let i = 0; i < maxRetries; i++) {
    const response = await fetch('/api/messages/text', {
      method: 'POST',
      headers: headers,
      body: JSON.stringify(data)
    });

    if (response.status !== 429) {
      return response;
    }

    // Exponential backoff: 1s, 2s, 4s, 8s, 16s
    const delay = Math.pow(2, i) * 1000;
    await sleep(delay);
  }
}
```

### 3. Batch Requests

Instead of sending individually:

```javascript
// ❌ Bad: Multiple requests
for (const user of users) {
  await sendMessage(user);
}

// ✅ Good: Batch when possible
await sendBulkMessage(users);
```

### 4. Cache Responses

```javascript
// Cache session status
const cache = new Map();

async function getSessionStatus(sessionId) {
  if (cache.has(sessionId)) {
    return cache.get(sessionId);
  }
  
  const status = await fetchSessionStatus(sessionId);
  cache.set(sessionId, status);
  
  // Cache for 5 minutes
  setTimeout(() => cache.delete(sessionId), 300000);
  
  return status;
}
```

### 5. Queue System

For high-volume sending:

```javascript
class MessageQueue {
  constructor(rateLimit, windowMs) {
    this.queue = [];
    this.rateLimit = rateLimit;
    this.windowMs = windowMs;
    this.processing = false;
  }

  async add(message) {
    this.queue.push(message);
    if (!this.processing) {
      this.process();
    }
  }

  async process() {
    this.processing = true;
    
    while (this.queue.length > 0) {
      const now = Date.now();
      const windowStart = now - this.windowMs;
      
      // Check if we can send
      if (this.canSend(windowStart)) {
        const message = this.queue.shift();
        await sendMessage(message);
      } else {
        // Wait until next window
        await this.waitNextWindow();
      }
    }
    
    this.processing = false;
  }
}
```

### 6. Upgrade Rate Limits

For production needs:

```bash
# Free tier: 100/hour
curl -X POST http://localhost:3000/api/keys \
  -d '{"name":"Free","rate_limit":100}'

# Pro tier: 2000/hour
curl -X POST http://localhost:3000/api/keys \
  -d '{"name":"Pro","rate_limit":2000}'
```

### 7. Distribute Load

```javascript
// Use multiple API keys
const keys = [
  'zendgo_key_1',
  'zendgo_key_2',
  'zendgo_key_3'
];

async function sendWithRotation(data) {
  const key = keys[Math.floor(Math.random() * keys.length)];
  return sendMessage(data, key);
}
```

---

## Rate Limit Calculation

### Example Scenario

**Configuration**:
- Rate Limit: 100 requests
- Window: 3600 seconds (1 hour)

**Timeline**:
```
10:00 - Request 1
10:05 - Request 25
10:15 - Request 50
10:30 - Request 75
10:45 - Request 99
10:46 - Request 100 ✅
10:47 - Request 101 ❌ RATE LIMITED

Next available: 11:00 (when request 1 expires)
```

### Sliding Window

```
Current Time: 10:47
Window: [9:47 - 10:47]

Requests in window:
10:00 - Request 1  ← Expires at 11:00
10:05 - Request 25 ← Expires at 11:05
...
10:46 - Request 100

Total: 100 requests (LIMIT REACHED)
```

---

## Troubleshooting

### Problem: Unexpectedly Rate Limited

**Cause**: Multiple applications using same API key

**Solution**:
```bash
# Create separate keys for each application
curl -X POST http://localhost:3000/api/keys \
  -d '{"name":"App 1","rate_limit":100}'

curl -X POST http://localhost:3000/api/keys \
  -d '{"name":"App 2","rate_limit":100}'
```

### Problem: Rate Limit Not Resetting

**Cause**: Server time mismatch

**Solution**:
```bash
# Check server time
date

# Ensure NTP is running
sudo systemctl status ntp
```

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
