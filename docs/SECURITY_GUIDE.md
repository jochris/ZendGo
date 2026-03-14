# 🔐 ZendGo Security Guide

Panduan lengkap untuk keamanan di ZendGo.

---

## 🎯 Overview

ZendGo mengimplementasikan multiple security layers:

1. ✅ **Authentication** - API Key validation
2. ✅ **Authorization** - Session isolation
3. ✅ **IP Whitelist/Blacklist** - Access control
4. ✅ **Rate Limiting** - Abuse prevention
5. ✅ **Security Headers** - HTTP security
6. ✅ **Audit Logging** - Activity tracking
7. ✅ **Request ID** - Request tracking

---

## 🔑 API Key Security

### Best Practices

#### 1. **Store Securely**

```bash
# ✅ Good: Use environment variables
export ZENDGO_API_KEY="zendgo_xxx"

# ❌ Bad: Hardcode in scripts
API_KEY="zendgo_xxx"  # Visible in code!
```

#### 2. **Rotate Regularly**

```bash
# Create new API key
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{"name":"Production Key 2026-Q2"}'

# Revoke old key
curl -X DELETE http://localhost:3000/api/keys/OLD_KEY \
  -H "X-API-Key: YOUR_ADMIN_KEY"
```

#### 3. **Use Admin Key for Sensitive Operations**

```bash
# Set admin key in .env
ADMIN_API_KEY=zendgo_admin_xxx

# Use for admin operations
curl -X DELETE http://localhost:3000/api/keys/KEY_TO_REVOKE \
  -H "X-API-Key: zendgo_admin_xxx"
```

---

## 🌐 IP Whitelist/Blacklist

### Add IP to Whitelist

```sql
-- Allow only specific IPs
INSERT INTO ip_whitelists (api_key, ip_address, type, created_at)
VALUES 
  ('zendgo_xxx', '192.168.1.100', 'whitelist', NOW()),
  ('zendgo_xxx', '10.0.0.50', 'whitelist', NOW());
```

### Add IP to Blacklist

```sql
-- Block malicious IPs
INSERT INTO ip_whitelists (api_key, ip_address, type, created_at)
VALUES 
  ('zendgo_xxx', '203.0.113.50', 'blacklist', NOW());
```

### Check Current IP Filters

```sql
SELECT * FROM ip_whitelists
WHERE api_key = 'zendgo_xxx'
ORDER BY created_at DESC;
```

### How It Works

```
Request → Check Blacklist → If found, REJECT
        → Check Whitelist → If whitelist exists and IP not found, REJECT
        → If passed, PROCESS
```

---

## 🛡️ Security Headers

All responses include security headers automatically:

### Headers

| Header | Value | Purpose |
|--------|-------|---------|
| `X-Frame-Options` | `DENY` | Prevent clickjacking |
| `X-Content-Type-Options` | `nosniff` | Prevent MIME sniffing |
| `X-XSS-Protection` | `1; mode=block` | XSS protection |
| `Content-Security-Policy` | `default-src 'self'` | CSP |
| `Referrer-Policy` | `strict-origin-when-cross-origin` | Referrer control |
| `Permissions-Policy` | `geolocation=(), microphone=(), camera=()` | Feature control |

### Verify Headers

```bash
curl -I http://localhost:3000/health

# Response headers:
HTTP/1.1 200 OK
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
X-XSS-Protection: 1; mode=block
Content-Security-Policy: default-src 'self'
Referrer-Policy: strict-origin-when-cross-origin
Permissions-Policy: geolocation=(), microphone=(), camera=()
```

---

## 📊 Rate Limiting

### Configuration

```bash
# In .env
RATE_LIMIT_COUNT=100      # Requests allowed
RATE_LIMIT_WINDOW=3600    # Time window (seconds)
```

### Per-API Key Limits

```bash
# Create API key with custom rate limit
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Limited Key",
    "rate_limit": 50,
    "rate_window": 3600
  }'
```

### Rate Limit Headers

```bash
curl -I http://localhost:3000/api/messages/text \
  -H "X-API-Key: YOUR_KEY"

# Response:
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1773460000
```

### Handle Rate Limit Exceeded

```json
{
  "success": false,
  "error": "Rate limit exceeded",
  "message": "You have exceeded your rate limit. Please try again later.",
  "retry_after": 3600
}
```

---

## 🔍 Request ID Tracking

### Every Request Gets Unique ID

```bash
curl -I http://localhost:3000/health

# Response:
X-Request-ID: aBcDeFgHiJkLmNoP
```

### Custom Request ID

```bash
curl -I http://localhost:3000/health \
  -H "X-Request-ID: my-custom-id-123"

# Response:
X-Request-ID: my-custom-id-123
```

### Use in Logs

```bash
# Search logs by request ID
grep "my-custom-id-123" server.log
```

---

## 📝 Audit Logging

### All Requests Are Logged

```sql
-- View recent activity
SELECT 
    action,
    resource,
    ip_address,
    status_code,
    created_at
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
ORDER BY created_at DESC
LIMIT 20;
```

### Monitor Failed Requests

```sql
-- Check failed requests
SELECT 
    action,
    resource,
    ip_address,
    status_code,
    request_body,
    response_body
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
AND status_code >= 400
ORDER BY created_at DESC
LIMIT 50;
```

---

## 🔐 TLS/HTTPS Configuration

### Enable HTTPS

```bash
# In .env
ENABLE_TLS=true
TLS_CERT_FILE=/path/to/cert.pem
TLS_KEY_FILE=/path/to/key.pem
```

### Generate Self-Signed Certificate

```bash
./scripts/generate-ssl.sh
```

### Use Let's Encrypt (Production)

```bash
# Install certbot
sudo apt install certbot

# Generate certificate
sudo certbot certonly --standalone -d yourdomain.com

# Update .env
TLS_CERT_FILE=/etc/letsencrypt/live/yourdomain.com/fullchain.pem
TLS_KEY_FILE=/etc/letsencrypt/live/yourdomain.com/privkey.pem
```

---

## 🚨 Security Monitoring

### Detect Suspicious Activity

```sql
-- Multiple failed auth attempts
SELECT 
    ip_address,
    COUNT(*) as failed_attempts,
    MIN(created_at) as first_attempt,
    MAX(created_at) as last_attempt
FROM audit_logs
WHERE status_code = 401
AND created_at >= NOW() - INTERVAL '1 hour'
GROUP BY ip_address
HAVING COUNT(*) > 10
ORDER BY failed_attempts DESC;
```

### Unusual Activity Patterns

```sql
-- Requests outside business hours
SELECT 
    ip_address,
    COUNT(*) as after_hours_requests,
    DATE_TRUNC('hour', created_at) as hour
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
AND EXTRACT(HOUR FROM created_at) NOT BETWEEN 6 AND 22
GROUP BY ip_address, DATE_TRUNC('hour', created_at)
ORDER BY after_hours_requests DESC;
```

---

## 🛡️ Security Checklist

### Production Deployment

- [ ] Change default JWT_SECRET
- [ ] Set strong ADMIN_API_KEY
- [ ] Enable TLS with valid certificate
- [ ] Configure IP whitelist (if needed)
- [ ] Setup rate limiting
- [ ] Enable audit logging
- [ ] Setup security monitoring
- [ ] Configure alerts for suspicious activity
- [ ] Regular security updates
- [ ] Backup encryption

### Application Security

- [ ] Validate all inputs
- [ ] Use prepared statements (SQL injection prevention)
- [ ] Implement request signing (HMAC)
- [ ] Log all authentication attempts
- [ ] Monitor for brute force attacks
- [ ] Implement account lockout
- [ ] Use secure random generators
- [ ] Rotate API keys regularly

---

## 🔧 Advanced Security Features

### Request Signing (HMAC)

```go
// Generate signature
func generateSignature(payload, secret string) string {
    h := hmac.New(sha256.New, []byte(secret))
    h.Write([]byte(payload))
    return hex.EncodeToString(h.Sum(nil))
}

// Include in request
headers["X-Request-Signature"] = signature
```

### Webhook Signature Verification

```javascript
// Node.js example
function verifySignature(payload, signature, secret) {
    const hmac = crypto.createHmac('sha256', secret);
    const digest = 'sha256=' + hmac.update(payload).digest('hex');
    return signature === digest;
}
```

### Database Encryption

```sql
-- Encrypt sensitive data at rest
UPDATE sessions 
SET phone_number = pgp_sym_encrypt(phone_number, 'encryption_key')
WHERE api_key = 'zendgo_xxx';

-- Decrypt when needed
SELECT pgp_sym_decrypt(phone_number, 'encryption_key') 
FROM sessions 
WHERE api_key = 'zendgo_xxx';
```

---

## 📚 Security Best Practices

### 1. **Defense in Depth**

Multiple security layers:
- Network security (firewall, IP whitelist)
- Application security (auth, rate limiting)
- Data security (encryption, masking)

### 2. **Principle of Least Privilege**

- API keys only have necessary permissions
- Separate admin key for sensitive operations
- Session isolation per API key

### 3. **Regular Auditing**

- Review audit logs weekly
- Check for unusual patterns
- Rotate credentials monthly

### 4. **Incident Response**

```bash
# If API key compromised:
# 1. Revoke immediately
curl -X DELETE http://localhost:3000/api/keys/COMPROMISED_KEY \
  -H "X-API-Key: ADMIN_KEY"

# 2. Check audit logs
curl "http://localhost:3000/api/audit/logs?date_from=2026-03-01" \
  -H "X-API-Key: ADMIN_KEY"

# 3. Create new key
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{"name":"Replacement Key"}'
```

---

## 🚨 Common Security Issues

### Issue 1: API Key Leakage

**Symptoms**: Unauthorized requests from unknown IPs

**Solution**:
1. Revoke compromised key immediately
2. Check audit logs for suspicious activity
3. Create new key with IP whitelist
4. Rotate all keys

### Issue 2: Rate Limit Bypass

**Symptoms**: High request volume from single IP

**Solution**:
1. Add IP to blacklist
2. Reduce rate limit
3. Implement CAPTCHA for suspicious IPs

### Issue 3: Session Hijacking

**Symptoms**: Session used from different IP

**Solution**:
1. Implement IP-based session validation
2. Add session timeout
3. Monitor session activity

---

## 📚 Related Docs

- [Audit Logging Guide](AUDIT_LOGGING_GUIDE.md)
- [Production Features](PRODUCTION_FEATURES.md)
- [Webhook Guide](WEBHOOK_GUIDE.md)

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

*Powered by zendgo.web.id*
