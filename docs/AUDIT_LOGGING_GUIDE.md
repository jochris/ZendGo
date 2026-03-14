# 📊 ZendGo Audit Logging Guide

Panduan lengkap untuk Audit Logging di ZendGo.

---

## 🎯 Apa itu Audit Logging?

Audit Logging mencatat semua aktivitas API untuk:
- ✅ Security monitoring
- ✅ Compliance requirements
- ✅ Troubleshooting
- ✅ User behavior analysis
- ✅ Forensic investigation

---

## 📋 Logged Events

Semua request API dicatat:
- **Method**: GET, POST, PUT, DELETE
- **Endpoint**: `/api/messages/text`, `/api/sessions`, etc
- **IP Address**: Client IP
- **User Agent**: Browser/application info
- **Status Code**: 200, 400, 401, 500, etc
- **Timestamp**: Exact time of request
- **API Key**: Which API key was used

---

## 🔍 Query Audit Logs

### Get All Logs

```bash
curl "http://localhost:3000/api/audit/logs?limit=50&offset=0" \
  -H "X-API-Key: YOUR_API_KEY"
```

Response:
```json
{
  "success": true,
  "data": [
    {
      "id": 123,
      "api_key": "zendgo_xxx",
      "action": "POST",
      "resource": "api:/api/messages/text",
      "resource_id": "",
      "ip_address": "192.168.1.100",
      "user_agent": "Mozilla/5.0...",
      "status_code": 200,
      "request_body": "",
      "response_body": "{\"success\":true,...}",
      "created_at": "2026-03-14T10:00:00Z"
    }
  ],
  "pagination": {
    "limit": 50,
    "offset": 0,
    "total": 1234
  }
}
```

### Filter by Date Range

```bash
curl "http://localhost:3000/api/audit/logs?date_from=2026-03-01&date_to=2026-03-14" \
  -H "X-API-Key: YOUR_API_KEY"
```

### Filter by Action

```bash
curl "http://localhost:3000/api/audit/logs?action=POST" \
  -H "X-API-Key: YOUR_API_KEY"
```

### Filter by Resource

```bash
curl "http://localhost:3000/api/audit/logs?resource=api:/api/messages/text" \
  -H "X-API-Key: YOUR_API_KEY"
```

### Pagination

```bash
curl "http://localhost:3000/api/audit/logs?limit=100&offset=200" \
  -H "X-API-Key: YOUR_API_KEY"
```

---

## 📈 Audit Summary

### Get Action Summary

```bash
curl "http://localhost:3000/api/audit/summary?date_from=2026-03-01&date_to=2026-03-31" \
  -H "X-API-Key: YOUR_API_KEY"
```

Response:
```json
{
  "success": true,
  "data": [
    {"action": "POST", "count": 5420},
    {"action": "GET", "count": 12350},
    {"action": "PUT", "count": 320},
    {"action": "DELETE", "count": 150}
  ]
}
```

---

## 🔍 Database Queries

### Recent Activity

```sql
SELECT 
    action,
    resource,
    ip_address,
    status_code,
    created_at
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
ORDER BY created_at DESC
LIMIT 50;
```

### Activity by Hour

```sql
SELECT 
    DATE_TRUNC('hour', created_at) as hour,
    COUNT(*) as requests,
    COUNT(DISTINCT ip_address) as unique_ips
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
AND created_at >= NOW() - INTERVAL '24 hours'
GROUP BY DATE_TRUNC('hour', created_at)
ORDER BY hour;
```

### Failed Requests

```sql
SELECT 
    action,
    resource,
    ip_address,
    status_code,
    created_at
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
AND status_code >= 400
ORDER BY created_at DESC
LIMIT 100;
```

### Top Endpoints

```sql
SELECT 
    resource,
    COUNT(*) as hits,
    COUNT(DISTINCT ip_address) as unique_ips,
    AVG(status_code) as avg_status
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
AND created_at >= NOW() - INTERVAL '7 days'
GROUP BY resource
ORDER BY hits DESC
LIMIT 20;
```

---

## 🚨 Security Monitoring

### Detect Suspicious Activity

```sql
-- Multiple failed requests from same IP
SELECT 
    ip_address,
    COUNT(*) as failed_count,
    MIN(created_at) as first_attempt,
    MAX(created_at) as last_attempt
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
AND status_code >= 400
GROUP BY ip_address
HAVING COUNT(*) > 10
ORDER BY failed_count DESC;

-- Unusual activity hours
SELECT 
    DATE_TRUNC('hour', created_at) as hour,
    COUNT(*) as requests
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
AND EXTRACT(HOUR FROM created_at) NOT BETWEEN 6 AND 22
GROUP BY DATE_TRUNC('hour', created_at)
ORDER BY requests DESC;
```

### IP Address Analysis

```sql
-- Top IPs by request count
SELECT 
    ip_address,
    COUNT(*) as requests,
    COUNT(DISTINCT DATE_TRUNC('day', created_at)) as active_days,
    AVG(status_code) as avg_status
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
GROUP BY ip_address
ORDER BY requests DESC
LIMIT 20;
```

---

## 📊 Compliance Reporting

### Daily Activity Report

```sql
SELECT 
    DATE_TRUNC('day', created_at) as date,
    COUNT(*) as total_requests,
    COUNT(DISTINCT ip_address) as unique_ips,
    COUNT(CASE WHEN status_code >= 400 THEN 1 END) as failed_requests,
    ROUND(100.0 * COUNT(CASE WHEN status_code >= 400 THEN 1 END) / COUNT(*), 2) as failure_rate
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
AND created_at >= NOW() - INTERVAL '30 days'
GROUP BY DATE_TRUNC('day', created_at)
ORDER BY date DESC;
```

### API Usage by Endpoint

```sql
SELECT 
    resource,
    COUNT(*) as total_requests,
    COUNT(DISTINCT DATE_TRUNC('day', created_at)) as active_days,
    MIN(created_at) as first_use,
    MAX(created_at) as last_use
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
GROUP BY resource
ORDER BY total_requests DESC;
```

---

## 🔧 Configuration

### Retention Settings

```bash
# In .env
AUDIT_LOG_RETENTION_DAYS=180
AUDIT_LOG_ENABLED=true
```

### Cleanup Old Logs

```sql
-- Delete logs older than 180 days
DELETE FROM audit_logs 
WHERE created_at < NOW() - INTERVAL '180 days';

-- Archive old logs (optional)
CREATE TABLE audit_logs_archive AS
SELECT * FROM audit_logs 
WHERE created_at < NOW() - INTERVAL '180 days';
```

---

## 💡 Best Practices

### 1. **Regular Monitoring**

```bash
# Daily check for errors
curl "http://localhost:3000/api/audit/logs?action=POST&date_from=$(date -d yesterday +%Y-%m-%d)" \
  -H "X-API-Key: YOUR_API_KEY" | jq '.data[] | select(.status_code >= 400)'
```

### 2. **Setup Alerts**

```sql
-- Alert if error rate > 5%
SELECT 
    COUNT(*) as total,
    COUNT(CASE WHEN status_code >= 400 THEN 1 END) as errors,
    ROUND(100.0 * COUNT(CASE WHEN status_code >= 400 THEN 1 END) / COUNT(*), 2) as error_rate
FROM audit_logs
WHERE created_at >= NOW() - INTERVAL '1 hour';
```

### 3. **Export for Analysis**

```bash
# Export to CSV
psql -c "COPY (SELECT * FROM audit_logs WHERE created_at >= NOW() - INTERVAL '7 days') TO STDOUT WITH CSV HEADER" > audit_logs_week.csv
```

### 4. **Integrate with SIEM**

Forward logs to SIEM system:
- Splunk
- ELK Stack (Elasticsearch, Logstash, Kibana)
- Datadog
- New Relic

---

## 📚 Example Use Cases

### Use Case 1: Debug Failed Request

```bash
# Find failed request
curl "http://localhost:3000/api/audit/logs?action=POST&status=500" \
  -H "X-API-Key: YOUR_API_KEY"

# Check response body for error details
```

### Use Case 2: Track API Usage

```sql
-- Get usage by day
SELECT 
    DATE_TRUNC('day', created_at) as date,
    COUNT(*) as requests
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
AND created_at >= NOW() - INTERVAL '30 days'
GROUP BY DATE_TRUNC('day', created_at)
ORDER BY date;
```

### Use Case 3: Identify Abuse

```sql
-- Detect rate limit violations
SELECT 
    ip_address,
    COUNT(*) as requests_per_minute,
    DATE_TRUNC('minute', created_at) as minute
FROM audit_logs
WHERE api_key = 'zendgo_xxx'
AND created_at >= NOW() - INTERVAL '1 hour'
GROUP BY ip_address, DATE_TRUNC('minute', created_at)
HAVING COUNT(*) > 100
ORDER BY requests_per_minute DESC;
```

---

## 🔐 Security Considerations

### Data Protection

- Audit logs contain sensitive data (IP addresses, API keys)
- Encrypt logs at rest
- Restrict access to audit logs
- Regular access reviews

### Access Control

```sql
-- Create read-only user for audit logs
CREATE USER auditor WITH PASSWORD 'secure_password';
GRANT SELECT ON audit_logs TO auditor;
```

---

## 📊 Performance Tips

### Index Optimization

```sql
-- Ensure indexes exist
CREATE INDEX IF NOT EXISTS idx_audit_logs_api_key ON audit_logs(api_key);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs(action);
CREATE INDEX IF NOT EXISTS idx_audit_logs_status ON audit_logs(status_code);

-- Composite index for common queries
CREATE INDEX IF NOT EXISTS idx_audit_logs_api_key_created 
ON audit_logs(api_key, created_at DESC);
```

### Partitioning (Large Datasets)

```sql
-- Partition by month (for millions of records)
CREATE TABLE audit_logs_2026_03 PARTITION OF audit_logs
FOR VALUES FROM ('2026-03-01') TO ('2026-04-01');
```

---

## 📚 Related Docs

- [Security Guide](SECURITY_GUIDE.md)
- [Production Features](PRODUCTION_FEATURES.md)
- [Monitoring Guide](MONITORING_GUIDE.md)

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

*Powered by zendgo.web.id*
