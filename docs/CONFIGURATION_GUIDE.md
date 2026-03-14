# 🔧 Configuration Guide

Panduan lengkap konfigurasi ZendGo WhatsApp Gateway untuk berbagai environment.

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

## 📋 Table of Contents

1. [Environment Variables](#environment-variables)
2. [Server Configuration](#server-configuration)
3. [Database Configuration](#database-configuration)
4. [Rate Limiting Configuration](#rate-limiting-configuration)
5. [Session Configuration](#session-configuration)
6. [Production Configuration](#production-configuration)
7. [Docker Configuration](#docker-configuration)
8. [NGINX Configuration](#nginx-configuration)
9. [Monitoring & Logging](#monitoring--logging)

---

## Environment Variables

### Complete Environment File

```bash
# ===========================================
# ZENDGO ENVIRONMENT CONFIGURATION
# ===========================================

# -------------------------------------------
# Server Configuration
# -------------------------------------------
PORT=3000
GIN_MODE=release

# -------------------------------------------
# Database Configuration
# -------------------------------------------
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_secure_password
DB_NAME=zendgo

# -------------------------------------------
# Security Configuration
# -------------------------------------------
JWT_SECRET=your-random-secret-key-here

# -------------------------------------------
# Rate Limiting Configuration
# -------------------------------------------
RATE_LIMIT_COUNT=100
RATE_LIMIT_WINDOW=3600

# -------------------------------------------
# Session Configuration
# -------------------------------------------
SESSION_TIMEOUT=86400
PAIRING_CODE_EXPIRY=900

# -------------------------------------------
# Logging Configuration
# -------------------------------------------
LOG_LEVEL=info
LOG_FORMAT=json
```

---

## Server Configuration

### PORT

**Type**: String  
**Default**: `3000`  
**Required**: No

Port HTTP server akan berjalan.

```bash
# Development
PORT=3000

# Production
PORT=8080

# Alternative
PORT=8000
```

### GIN_MODE

**Type**: String  
**Default**: `release`  
**Required**: No

Mode framework Gin.

| Value | Description | Use Case |
|-------|-------------|----------|
| `debug` | Full logging, verbose output | Development |
| `release` | Minimal logging, optimized | Production |
| `test` | Testing mode | CI/CD, Testing |

```bash
# Development (verbose logging)
GIN_MODE=debug

# Production (optimized)
GIN_MODE=release

# Testing
GIN_MODE=test
```

---

## Database Configuration

### DB_HOST

**Type**: String  
**Default**: `localhost`  
**Required**: Yes

Host PostgreSQL server.

```bash
# Local
DB_HOST=localhost

# Remote server
DB_HOST=192.168.1.100

# Domain
DB_HOST=db.example.com

# Docker network
DB_HOST=postgres
```

### DB_PORT

**Type**: String  
**Default**: `5432`  
**Required**: No

Port PostgreSQL server.

```bash
# Default PostgreSQL port
DB_PORT=5432

# Custom port
DB_PORT=5433
```

### DB_USER

**Type**: String  
**Default**: `postgres`  
**Required**: Yes

Username PostgreSQL.

```bash
# Default superuser
DB_USER=postgres

# Dedicated user (recommended for production)
DB_USER=zendgo_app

# Read-only user (for reporting)
DB_USER=zendgo_reader
```

### DB_PASSWORD

**Type**: String  
**Default**: -  
**Required**: Yes

Password PostgreSQL.

```bash
# Simple password (not recommended for production)
DB_PASSWORD=mysecretpassword

# Strong password (recommended)
DB_PASSWORD=Super$ecureP@ssw0rd123!

# Use environment variable (for security)
DB_PASSWORD=${POSTGRES_PASSWORD}
```

### DB_NAME

**Type**: String  
**Default**: `zendgo`  
**Required**: Yes

Nama database.

```bash
# Development
DB_NAME=zendgo

# Production
DB_NAME=zendgo_production

# Staging
DB_NAME=zendgo_staging

# Testing
DB_NAME=zendgo_test
```

---

## Rate Limiting Configuration

### RATE_LIMIT_COUNT

**Type**: Integer  
**Default**: `100`  
**Required**: No

Jumlah maksimal requests per window.

```bash
# Development (unlimited essentially)
RATE_LIMIT_COUNT=10000

# Production (standard)
RATE_LIMIT_COUNT=100

# Production (high traffic)
RATE_LIMIT_COUNT=1000

# Restricted
RATE_LIMIT_COUNT=50
```

### RATE_LIMIT_WINDOW

**Type**: Integer (seconds)  
**Default**: `3600` (1 hour)  
**Required**: No

Time window untuk rate limiting.

```bash
# Per minute
RATE_LIMIT_WINDOW=60

# Per 5 minutes
RATE_LIMIT_WINDOW=300

# Per hour (default)
RATE_LIMIT_WINDOW=3600

# Per day
RATE_LIMIT_WINDOW=86400
```

### Rate Limiting Examples

| Scenario | RATE_LIMIT_COUNT | RATE_LIMIT_WINDOW | Description |
|----------|------------------|-------------------|-------------|
| **Free Tier** | 100 | 3600 | 100 requests/jam |
| **Basic Tier** | 500 | 3600 | 500 requests/jam |
| **Pro Tier** | 2000 | 3600 | 2000 requests/jam |
| **Enterprise** | 10000 | 3600 | 10000 requests/jam |

---

## Session Configuration

### SESSION_TIMEOUT

**Type**: Integer (seconds)  
**Default**: `86400` (24 hours)  
**Required**: No

Timeout session inactivity.

```bash
# 1 hour
SESSION_TIMEOUT=3600

# 8 hours
SESSION_TIMEOUT=28800

# 24 hours (default)
SESSION_TIMEOUT=86400

# 7 days
SESSION_TIMEOUT=604800
```

### PAIRING_CODE_EXPIRY

**Type**: Integer (seconds)  
**Default**: `900` (15 minutes)  
**Required**: No

Pairing code expiration time.

```bash
# 5 minutes
PAIRING_CODE_EXPIRY=300

# 15 minutes (default)
PAIRING_CODE_EXPIRY=900

# 30 minutes
PAIRING_CODE_EXPIRY=1800

# 1 hour
PAIRING_CODE_EXPIRY=3600
```

---

## Security Configuration

### JWT_SECRET

**Type**: String  
**Default**: -  
**Required**: Yes (for production)

Secret key untuk JWT tokens.

```bash
# Development (not secure!)
JWT_SECRET=zendgo-secret-key-2024

# Generate secure random key (Linux/macOS)
JWT_SECRET=$(openssl rand -hex 32)

# Generate secure random key (Go)
# Run: go run -e 'b:=make([]byte,32); rand.Read(b); fmt.Printf("%x\n",b)'

# Example secure key
JWT_SECRET=a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6
```

### Best Practices

1. **Never commit .env to version control**
```bash
# Add to .gitignore
echo ".env" >> .gitignore
```

2. **Use different secrets per environment**
```bash
# .env.development
JWT_SECRET=dev-secret-key

# .env.production
JWT_SECRET=$(openssl rand -hex 32)
```

3. **Rotate secrets periodically**
```bash
# Generate new secret
NEW_SECRET=$(openssl rand -hex 32)

# Update .env
sed -i "s/JWT_SECRET=.*/JWT_SECRET=$NEW_SECRET/" .env

# Restart service
sudo systemctl restart zendgo
```

---

## Production Configuration

### Complete Production .env

```bash
# ===========================================
# ZENDGO PRODUCTION CONFIGURATION
# ===========================================

# -------------------------------------------
# Server Configuration
# -------------------------------------------
PORT=8080
GIN_MODE=release

# -------------------------------------------
# Database Configuration
# -------------------------------------------
DB_HOST=192.168.1.100
DB_PORT=5432
DB_USER=zendgo_prod
DB_PASSWORD=Super$ecureP@ssw0rd123!
DB_NAME=zendgo_production

# -------------------------------------------
# Security Configuration
# -------------------------------------------
JWT_SECRET=generate-with-openssl-rand-hex-32

# -------------------------------------------
# Rate Limiting Configuration
# -------------------------------------------
RATE_LIMIT_COUNT=1000
RATE_LIMIT_WINDOW=3600

# -------------------------------------------
# Session Configuration
# -------------------------------------------
SESSION_TIMEOUT=86400
PAIRING_CODE_EXPIRY=900

# -------------------------------------------
# Logging Configuration
# -------------------------------------------
LOG_LEVEL=warn
LOG_FORMAT=json
```

### Production Checklist

- [ ] Change all default passwords
- [ ] Generate new JWT_SECRET
- [ ] Enable HTTPS/SSL
- [ ] Setup firewall rules
- [ ] Configure database backups
- [ ] Setup monitoring
- [ ] Configure log rotation
- [ ] Setup rate limiting
- [ ] Enable database connection pooling
- [ ] Configure session timeout

---

## Docker Configuration

### Docker Environment Variables

```yaml
# docker-compose.yml
version: '3.8'

services:
  zendgo:
    image: zendgo:latest
    environment:
      - PORT=3000
      - GIN_MODE=release
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_USER=postgres
      - DB_PASSWORD=${DB_PASSWORD:-changeme}
      - DB_NAME=zendgo
      - JWT_SECRET=${JWT_SECRET:-changeme}
      - RATE_LIMIT_COUNT=100
      - RATE_LIMIT_WINDOW=3600
    ports:
      - "3000:3000"
    depends_on:
      - postgres
    restart: unless-stopped

  postgres:
    image: postgres:15-alpine
    environment:
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=${DB_PASSWORD:-changeme}
      - POSTGRES_DB=zendgo
    volumes:
      - postgres_data:/var/lib/postgresql/data
    restart: unless-stopped

volumes:
  postgres_data:
```

### Docker Build Arguments

```dockerfile
FROM golang:1.25-alpine AS builder

ARG GIN_MODE=release
ARG PORT=3000

ENV GIN_MODE=${GIN_MODE}
ENV PORT=${PORT}

WORKDIR /app
COPY . .
RUN go build -o zendgo main.go

FROM alpine:latest
COPY --from=builder /app/zendgo .
EXPOSE ${PORT}
CMD ["./zendgo"]
```

---

## NGINX Configuration

### Basic Reverse Proxy

```nginx
server {
    listen 80;
    server_name zendgo.example.com;

    location / {
        proxy_pass http://localhost:3000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Timeouts
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }
}
```

### HTTPS Configuration

```nginx
server {
    listen 443 ssl http2;
    server_name zendgo.example.com;

    # SSL Configuration
    ssl_certificate /etc/letsencrypt/live/zendgo.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/zendgo.example.com/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Security Headers
    add_header Strict-Transport-Security "max-age=31536000" always;
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;

    location / {
        proxy_pass http://localhost:3000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $https;
    }
}

# HTTP to HTTPS redirect
server {
    listen 80;
    server_name zendgo.example.com;
    return 301 https://$server_name$request_uri;
}
```

### Rate Limiting with NGINX

```nginx
http {
    # Define rate limit zone
    limit_req_zone $binary_remote_addr zone=zendgo_limit:10m rate=10r/s;

    server {
        listen 80;
        server_name zendgo.example.com;

        location / {
            limit_req zone=zendgo_limit burst=20 nodelay;
            
            proxy_pass http://localhost:3000;
            # ... other proxy settings
        }
    }
}
```

---

## Monitoring & Logging

### Logging Configuration

```bash
# Environment variables for logging
LOG_LEVEL=info
LOG_FORMAT=json
```

### Log Levels

| Level | Description | Use Case |
|-------|-------------|----------|
| `debug` | All logs including debug info | Development |
| `info` | General information | Staging |
| `warn` | Warnings and errors | Production |
| `error` | Only errors | High-traffic production |

### Log Rotation (systemd)

Create `/etc/logrotate.d/zendgo`:

```
/var/log/zendgo/*.log {
    daily
    rotate 14
    compress
    delaycompress
    notifempty
    create 0640 www-data www-data
    sharedscripts
    postrotate
        systemctl reload zendgo > /dev/null 2>&1 || true
    endscript
}
```

### Monitoring with Prometheus

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'zendgo'
    static_configs:
      - targets: ['localhost:3000']
    metrics_path: '/metrics'
    scrape_interval: 15s
```

### Health Check Endpoint

```bash
# Simple health check
curl http://localhost:3000/health

# Expected response
{
  "status": "healthy",
  "service": "ZendGo WhatsApp Gateway",
  "version": "1.0.0"
}
```

### Uptime Monitoring

```bash
# Add to crontab for monitoring
*/5 * * * * curl -f http://localhost:3000/health || echo "ZendGo is down!" | mail -s "ZendGo Alert" admin@example.com
```

---

## Configuration Examples by Use Case

### Development Setup

```bash
# .env.development
PORT=3000
GIN_MODE=debug
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=zendgo_dev
JWT_SECRET=dev-secret-not-for-production
RATE_LIMIT_COUNT=10000
RATE_LIMIT_WINDOW=60
LOG_LEVEL=debug
```

### Staging Setup

```bash
# .env.staging
PORT=8080
GIN_MODE=release
DB_HOST=staging-db.example.com
DB_PORT=5432
DB_USER=zendgo_staging
DB_PASSWORD=staging_password_123
DB_NAME=zendgo_staging
JWT_SECRET=staging-secret-key-change-in-prod
RATE_LIMIT_COUNT=500
RATE_LIMIT_WINDOW=3600
LOG_LEVEL=info
```

### Production Setup

```bash
# .env.production
PORT=8080
GIN_MODE=release
DB_HOST=prod-db.example.com
DB_PORT=5432
DB_USER=zendgo_prod
DB_PASSWORD=Super$ecureP@ssw0rd!
DB_NAME=zendgo_production
JWT_SECRET=$(openssl rand -hex 32)
RATE_LIMIT_COUNT=1000
RATE_LIMIT_WINDOW=3600
LOG_LEVEL=warn
```

### High Traffic Production

```bash
# .env.high-traffic
PORT=8080
GIN_MODE=release
DB_HOST=prod-db-cluster.example.com
DB_PORT=5432
DB_USER=zendgo_prod
DB_PASSWORD=Super$ecureP@ssw0rd!
DB_NAME=zendgo_production
JWT_SECRET=$(openssl rand -hex 32)
RATE_LIMIT_COUNT=5000
RATE_LIMIT_WINDOW=3600
LOG_LEVEL=error
SESSION_TIMEOUT=43200
```

---

## Troubleshooting Configuration

### Problem: Configuration Not Loading

**Symptoms**: Server starts with default values

**Solution**:
```bash
# Verify .env file exists
ls -la .env

# Check file permissions
chmod 600 .env

# Verify format (no spaces around =)
cat .env | grep -E "^[A-Z_]+=.*"
```

### Problem: Database Connection Failed

**Symptoms**: Error connecting to database

**Solution**:
```bash
# Test connection
psql -h $DB_HOST -U $DB_USER -d $DB_NAME

# Check PostgreSQL is running
sudo systemctl status postgresql

# Verify pg_hba.conf allows connection
cat /etc/postgresql/*/main/pg_hba.conf
```

### Problem: Port Already in Use

**Symptoms**: Address already in use

**Solution**:
```bash
# Find process using port
lsof -i :3000

# Kill process or change port
kill <PID>
# OR
PORT=3001
```

---

## Next Steps

After configuration:

1. [Session & Pairing Guide](SESSION_PAIRING_GUIDE.md) - Setup WhatsApp sessions
2. [API Key Management](API_KEY_MANAGEMENT.md) - Create and manage API keys
3. [API Documentation](API_DOCUMENTATION.md) - Start using the API

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
