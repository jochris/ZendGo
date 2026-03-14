# 🔍 Troubleshooting Guide

Panduan troubleshooting untuk masalah umum di ZendGo.

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

## 📋 Table of Contents

1. [Installation Issues](#installation-issues)
2. [Database Issues](#database-issues)
3. [Session Issues](#session-issues)
4. [Message Issues](#message-issues)
5. [API Issues](#api-issues)
6. [Performance Issues](#performance-issues)
7. [Server Issues](#server-issues)

---

## Installation Issues

### Problem: Go Version Too Old

**Error**:
```
package zendgo imports github.com/gin-gonic/gin: cannot find module
```

**Solution**:
```bash
# Check Go version
go version

# Update Go (Ubuntu/Debian)
sudo add-apt-repository ppa:longsleep/golang-backports
sudo apt update
sudo apt install golang-go

# Or download from golang.org
wget https://go.dev/dl/go1.25.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.25.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Verify
go version
```

---

### Problem: Dependencies Download Failed

**Error**:
```
go: downloading github.com/gin-gonic/gin v1.12.0
go mod download: no such module
```

**Solution**:
```bash
# Clear Go cache
go clean -cache -modcache -i -r

# Download dependencies
go mod download

# Tidy modules
go mod tidy

# Verify
go mod verify
```

---

### Problem: Port Already in Use

**Error**:
```
Failed to start server: listen tcp :3000: bind: address already in use
```

**Solution**:
```bash
# Find process using port 3000
lsof -i :3000

# Or
netstat -tulpn | grep 3000

# Kill process
kill -9 <PID>

# Or change port in .env
PORT=3001
```

---

## Database Issues

### Problem: Cannot Connect to Database

**Error**:
```
failed to connect to database: dial tcp [::1]:5432: connect: connection refused
```

**Solution**:
```bash
# Check PostgreSQL status
sudo systemctl status postgresql

# Start PostgreSQL
sudo systemctl start postgresql

# Enable auto-start
sudo systemctl enable postgresql

# Check PostgreSQL is listening
sudo netstat -plnt | grep 5432

# Test connection
psql -h localhost -U postgres -d zendgo
```

---

### Problem: Database Does Not Exist

**Error**:
```
failed to connect to database: database "zendgo" does not exist
```

**Solution**:
```bash
# Login to PostgreSQL
sudo -u postgres psql

# Create database
CREATE DATABASE zendgo;

# Grant privileges
GRANT ALL PRIVILEGES ON DATABASE zendgo TO postgres;

# Exit
\q
```

---

### Problem: Permission Denied

**Error**:
```
permission denied for table sessions
```

**Solution**:
```bash
# Login to PostgreSQL
psql -U postgres -d zendgo

# Grant permissions
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO your_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO your_user;

# Exit
\q
```

---

### Problem: Database Migration Failed

**Error**:
```
failed to migrate database: relation "sessions" already exists
```

**Solution**:
```bash
# Option 1: Drop and recreate (development only!)
psql -U postgres -d zendgo

DROP TABLE IF EXISTS sessions, api_keys, rate_limits, message_logs CASCADE;
\q

# Restart application
```

```bash
# Option 2: Let GORM handle it (it will skip existing tables)
# No action needed, this is just a warning
```

---

## Session Issues

### Problem: Pairing Code Not Working

**Symptoms**: WhatsApp rejects pairing code

**Solutions**:

1. **Check Code Format**
```
Format: XXXX-XXXX (8 characters)
Example: ABCD-1234
```

2. **Check Expiry**
```bash
# Pairing code expires in 15 minutes
# Generate new code if expired
curl -X POST http://localhost:3000/api/sessions/SESSION_ID/pair
```

3. **Update WhatsApp**
```
Minimum WhatsApp version: 2.23.20.76
Update WhatsApp on your phone
```

4. **Regenerate Code**
```bash
# Delete old session
curl -X DELETE http://localhost:3000/api/sessions/SESSION_ID

# Create new session
curl -X POST http://localhost:3000/api/sessions \
  -d '{"phone_number":"6281234567890"}'
```

---

### Problem: Session Not Connecting

**Symptoms**: Status stays at `pending_pairing`

**Solutions**:

1. **Check Internet Connection**
```bash
ping whatsapp.com
ping google.com
```

2. **Verify Phone Number**
```
Should be: 6281234567890 (no +, no spaces)
```

3. **Check Server Logs**
```bash
# View logs
journalctl -u zendgo -f

# Or
tail -f /var/log/zendgo/app.log
```

4. **Restart Session**
```bash
# Disconnect
curl -X POST http://localhost:3000/api/sessions/SESSION_ID/disconnect

# Delete and recreate
curl -X DELETE http://localhost:3000/api/sessions/SESSION_ID
```

---

### Problem: Session Disconnected Frequently

**Causes**:
- Unstable internet
- WhatsApp server issues
- Session file corruption

**Solutions**:

1. **Check Connection**
```bash
curl http://localhost:3000/api/sessions/SESSION_ID/status
```

2. **Check Session Files**
```bash
ls -la /tmp/zendgo_sessions/
```

3. **Clean Corrupted Sessions**
```bash
# Stop service
sudo systemctl stop zendgo

# Remove session files
rm -rf /tmp/zendgo_sessions/*

# Start service
sudo systemctl start zendgo

# Re-pair sessions
```

---

## Message Issues

### Problem: Cannot Send Messages

**Error**:
```
session is not paired
```

**Solution**:
```bash
# Check session status
curl http://localhost:3000/api/sessions/SESSION_ID

# If not paired, generate pairing code
curl -X POST http://localhost:3000/api/sessions/SESSION_ID/pair
```

---

### Problem: Media Download Failed

**Error**:
```
failed to download image: failed to download: dial tcp: lookup example.com: no such host
```

**Solutions**:

1. **Check URL Accessibility**
```bash
curl -I https://example.com/image.jpg
```

2. **Use Public URLs**
```json
// ❌ Wrong - localhost
{"image_url": "http://localhost:3000/image.jpg"}

// ✅ Correct - public URL
{"image_url": "https://cdn.example.com/image.jpg"}
```

3. **Check DNS**
```bash
nslookup example.com
ping example.com
```

---

### Problem: Invalid Recipient

**Error**:
```
invalid recipient: invalid JID
```

**Solution**:
```json
// ❌ Wrong - with +
{"recipient": "+6281234567890"}

// ❌ Wrong - with spaces
{"recipient": "62 812 3456 7890"}

// ✅ Correct
{"recipient": "6281234567890"}
```

---

### Problem: Message Not Delivered

**Symptoms**: Message sent but not delivered

**Solutions**:

1. **Check Session Status**
```bash
curl http://localhost:3000/api/sessions/SESSION_ID/status
```

2. **Check Recipient Number**
```
Ensure number is valid WhatsApp account
```

3. **Check Message Logs**
```bash
curl "http://localhost:3000/api/messages/history?session_id=SESSION_ID"
```

---

## API Issues

### Problem: Invalid API Key

**Error**:
```
Invalid API key
```

**Solution**:
```bash
# Verify API key
curl http://localhost:3000/api/keys/YOUR_KEY

# Create new key if needed
curl -X POST http://localhost:3000/api/keys \
  -d '{"name":"New Key"}'
```

---

### Problem: Rate Limit Exceeded

**Error**:
```
Rate limit exceeded
```

**Solution**:
```bash
# Check rate limit headers
curl -i http://localhost:3000/api/messages/text ...

# Wait for reset
# Or upgrade rate limit
curl -X PUT http://localhost:3000/api/keys/YOUR_KEY \
  -d '{"rate_limit":1000}'
```

---

### Problem: 404 Not Found

**Error**:
```
Session not found
```

**Solution**:
```bash
# List all sessions
curl http://localhost:3000/api/sessions

# Verify session_id
# Create new session if needed
curl -X POST http://localhost:3000/api/sessions \
  -d '{"phone_number":"6281234567890"}'
```

---

## Performance Issues

### Problem: Slow Response Times

**Solutions**:

1. **Check Server Resources**
```bash
top
free -h
df -h
```

2. **Optimize Database**
```bash
psql -U postgres -d zendgo

# Analyze tables
ANALYZE;

# Vacuum tables
VACUUM;
```

3. **Check Connection Pool**
```bash
# Monitor connections
psql -U postgres -c "SELECT count(*) FROM pg_stat_activity;"
```

---

### Problem: High Memory Usage

**Solutions**:

1. **Check Memory**
```bash
free -h
ps aux --sort=-%mem | head
```

2. **Clear Session Cache**
```bash
# Stop service
sudo systemctl stop zendgo

# Clear temp files
rm -rf /tmp/zendgo_sessions/*

# Start service
sudo systemctl start zendgo
```

3. **Restart Service**
```bash
sudo systemctl restart zendgo
```

---

## Server Issues

### Problem: Server Won't Start

**Error**:
```
Failed to start server
```

**Solutions**:

1. **Check Logs**
```bash
journalctl -u zendgo -f
```

2. **Check Port**
```bash
lsof -i :3000
```

3. **Check Permissions**
```bash
ls -la /opt/zendgo/
sudo chown -R www-data:www-data /opt/zendgo/
```

4. **Check Environment**
```bash
cat /opt/zendgo/.env
```

---

### Problem: Service Crashes

**Solutions**:

1. **Check Logs**
```bash
journalctl -u zendgo -n 100
```

2. **Enable Auto-Restart**
```ini
# In /etc/systemd/system/zendgo.service
[Service]
Restart=always
RestartSec=5
```

3. **Increase File Descriptors**
```ini
[Service]
LimitNOFILE=65536
```

---

## Debug Mode

### Enable Debug Logging

```bash
# In .env
GIN_MODE=debug
LOG_LEVEL=debug

# Restart service
sudo systemctl restart zendgo
```

### View Debug Logs

```bash
# Systemd
journalctl -u zendgo -f

# Docker
docker-compose logs -f zendgo

# File
tail -f /var/log/zendgo/app.log
```

---

## Health Check

### Manual Health Check

```bash
curl http://localhost:3000/health

# Expected response
{
  "status": "healthy",
  "service": "ZendGo WhatsApp Gateway",
  "version": "1.0.0"
}
```

### Automated Health Check Script

```bash
#!/bin/bash

BASE_URL="http://localhost:3000"
API_KEY="zendgo_xxxxx..."

echo "=== ZendGo Health Check ==="

# Check server health
echo -n "Server: "
curl -s "$BASE_URL/health" | jq -r '.status'

# Check API key
echo -n "API Key: "
curl -s "$BASE_URL/api/keys" \
  -H "X-API-Key: $API_KEY" | jq -r '.success'

# Check sessions
echo -n "Sessions: "
curl -s "$BASE_URL/api/sessions" \
  -H "X-API-Key: $API_KEY" | jq -r '.count'

echo "=== Health Check Complete ==="
```

---

## Getting Help

### Collect Information

Before asking for help, collect:

1. **Error Messages**
```bash
journalctl -u zendgo -n 100 --no-pager
```

2. **System Information**
```bash
uname -a
go version
psql --version
```

3. **Configuration**
```bash
cat .env | grep -v PASSWORD
```

4. **Logs**
```bash
tail -100 /var/log/zendgo/app.log
```

### Contact Support

- 📧 Email: support@zendgo.web.id
- 📖 Documentation: [docs/](README.md)
- 🐛 Issues: [GitHub Issues]

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
