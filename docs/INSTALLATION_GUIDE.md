# ⚙️ Installation Guide

Panduan lengkap instalasi ZendGo WhatsApp Gateway dari awal hingga siap dijalankan.

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

## 📋 Table of Contents

1. [Prerequisites](#prerequisites)
2. [Step 1: Clone Repository](#step-1-clone-repository)
3. [Step 2: Install Dependencies](#step-2-install-dependencies)
4. [Step 3: Setup Database](#step-3-setup-database)
5. [Step 4: Configure Environment](#step-4-configure-environment)
6. [Step 5: Build & Run](#step-5-build--run)
7. [Step 6: Verify Installation](#step-6-verify-installation)
8. [Production Deployment](#production-deployment)
9. [Docker Installation](#docker-installation)
10. [Troubleshooting](#troubleshooting)

---

## 🎯 Prerequisites

Sebelum instalasi, pastikan sistem Anda memenuhi persyaratan berikut:

### Required Software

| Software | Minimum Version | Recommended | Purpose |
|----------|----------------|-------------|---------|
| **Go** | 1.21 | 1.25.0 | Language runtime |
| **PostgreSQL** | 13 | 15+ | Database |
| **Git** | 2.0 | Latest | Version control |

### System Requirements

| Component | Minimum | Recommended |
|-----------|---------|-------------|
| **CPU** | 2 cores | 4+ cores |
| **RAM** | 2 GB | 4+ GB |
| **Storage** | 1 GB | 10+ GB SSD |
| **OS** | Linux/macOS/Windows | Linux (Ubuntu 20.04+) |

### Optional (for Development)

- **Node.js** - Untuk running scripts
- **Docker** - Untuk containerization
- **NGINX** - Reverse proxy untuk production

---

## Step 1: Clone Repository

### Clone dari GitHub

```bash
# Clone repository
git clone https://github.com/your-org/zendgo.git

# Masuk ke direktori project
cd zendgo
```

### Atau Download ZIP

```bash
# Download ZIP
wget https://github.com/your-org/zendgo/archive/refs/heads/main.zip

# Extract
unzip main.zip
cd zendgo-main
```

### Verify Repository Structure

```bash
# Cek struktur folder
ls -la
```

Output yang diharapkan:
```
total 80
drwxr-xr-x  12 user user 4096 Mar 14 03:00 .
drwxr-xr-x   8 user user 4096 Mar 14 03:00 ..
drwxr-xr-x   8 user user 4096 Mar 14 03:00 .git
-rw-r--r--   1 user user  234 Mar 14 03:00 .env.example
-rw-r--r--   1 user user 1078 Mar 14 03:00 go.mod
-rw-r--r--   1 user user 3456 Mar 14 03:00 main.go
drwxr-xr-x   2 user user 4096 Mar 14 03:00 cache
drwxr-xr-x   2 user user 4096 Mar 14 03:00 config
drwxr-xr-x   2 user user 4096 Mar 14 03:00 database
drwxr-xr-x   2 user user 4096 Mar 14 03:00 docs
drwxr-xr-x   2 user user 4096 Mar 14 03:00 handlers
drwxr-xr-x   2 user user 4096 Mar 14 03:00 middleware
drwxr-xr-x   2 user user 4096 Mar 14 03:00 models
drwxr-xr-x   2 user user 4096 Mar 14 03:00 services
drwxr-xr-x   2 user user 4096 Mar 14 03:00 templates
```

---

## Step 2: Install Dependencies

### Install Go Modules

```bash
# Download semua dependencies
go mod download

# Verify dependencies
go mod verify
```

### Update Dependencies (Optional)

```bash
# Update ke versi terbaru
go get -u ./...

# Tidy up go.mod
go mod tidy
```

### Build Binary (Optional)

```bash
# Build untuk OS saat ini
go build -o zendgo main.go

# Build untuk production (optimized)
go build -ldflags="-w -s" -o zendgo main.go

# Cross-platform build
GOOS=linux GOARCH=amd64 go build -o zendgo-linux main.go
GOOS=darwin GOARCH=amd64 go build -o zendgo-macos main.go
GOOS=windows GOARCH=amd64 go build -o zendgo.exe main.go
```

---

## Step 3: Setup Database

### Install PostgreSQL

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install postgresql postgresql-contrib
sudo systemctl start postgresql
sudo systemctl enable postgresql
```

**macOS (Homebrew):**
```bash
brew install postgresql@15
brew services start postgresql@15
```

**Windows:**
Download dari [postgresql.org](https://www.postgresql.org/download/windows/)

### Create Database

```bash
# Login ke PostgreSQL
sudo -u postgres psql
```

```sql
-- Create database
CREATE DATABASE zendgo;

-- Create user (optional, untuk production)
CREATE USER zendgo_user WITH PASSWORD 'your_secure_password';
GRANT ALL PRIVILEGES ON DATABASE zendgo TO zendgo_user;

-- Exit
\q
```

### Verify Database Connection

```bash
# Test koneksi
psql -h localhost -U postgres -d zendgo
```

---

## Step 4: Configure Environment

### Copy Environment File

```bash
# Copy dari example
cp .env.example .env
```

### Edit Environment Variables

Buka file `.env` dan edit sesuai konfigurasi Anda:

```bash
# Server Configuration
PORT=3000
GIN_MODE=release

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=zendgo

# JWT Secret (change in production!)
JWT_SECRET=zendgo-secret-key-2024

# Rate Limiting
RATE_LIMIT_COUNT=100
RATE_LIMIT_WINDOW=3600
```

### Environment Variables Explanation

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `PORT` | ❌ No | `3000` | Port server HTTP |
| `GIN_MODE` | ❌ No | `release` | Mode Gin (`debug`, `release`, `test`) |
| `DB_HOST` | ✅ Yes | - | Host PostgreSQL |
| `DB_PORT` | ❌ No | `5432` | Port PostgreSQL |
| `DB_USER` | ✅ Yes | - | Username PostgreSQL |
| `DB_PASSWORD` | ✅ Yes | - | Password PostgreSQL |
| `DB_NAME` | ✅ Yes | - | Nama database |
| `JWT_SECRET` | ❌ No | - | Secret key untuk JWT (ganti di production!) |
| `RATE_LIMIT_COUNT` | ❌ No | `100` | Default rate limit (requests) |
| `RATE_LIMIT_WINDOW` | ❌ No | `3600` | Rate limit window (seconds) |

### Production Environment Example

```bash
# Production Server Configuration
PORT=8080
GIN_MODE=release

# Production Database Configuration
DB_HOST=192.168.1.100
DB_PORT=5432
DB_USER=zendgo_prod
DB_PASSWORD=SuperSecurePassword123!
DB_NAME=zendgo_production

# Production JWT Secret (generate random!)
JWT_SECRET=$(openssl rand -hex 32)

# Production Rate Limiting
RATE_LIMIT_COUNT=1000
RATE_LIMIT_WINDOW=3600
```

---

## Step 5: Build & Run

### Development Mode

```bash
# Run dengan hot reload (install air dulu)
go install github.com/air-verse/air@latest
air

# Atau run langsung
go run main.go
```

### Production Mode

```bash
# Build binary
go build -ldflags="-w -s" -o zendgo main.go

# Run binary
./zendgo
```

### Run as Background Service

**Using systemd (Linux):**

Buat file service `/etc/systemd/system/zendgo.service`:

```ini
[Unit]
Description=ZendGo WhatsApp Gateway
After=network.target postgresql.service

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/zendgo
ExecStart=/opt/zendgo/zendgo
Restart=always
RestartSec=5
Environment="GIN_MODE=release"
Environment="PORT=8080"

# Security
NoNewPrivileges=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
```

```bash
# Reload systemd
sudo systemctl daemon-reload

# Enable service
sudo systemctl enable zendgo

# Start service
sudo systemctl start zendgo

# Check status
sudo systemctl status zendgo
```

**Using PM2 (Alternative):**

```bash
# Install PM2
npm install -g pm2

# Start application
pm2 start main.go --name zendgo --interpreter go

# Or start binary
pm2 start zendgo --name zendgo

# Save PM2 config
pm2 save

# Setup PM2 startup
pm2 startup
```

---

## Step 6: Verify Installation

### Check Server Health

```bash
# Test health endpoint
curl http://localhost:3000/health
```

Expected response:
```json
{
  "status": "healthy",
  "service": "ZendGo WhatsApp Gateway",
  "version": "1.0.0"
}
```

### Check API Documentation

```bash
# Test docs endpoint
curl http://localhost:3000/docs
```

### Check Web Interface

Buka browser dan akses:
```
http://localhost:3000
```

Anda akan melihat dashboard ZendGo.

### Test Database Connection

```bash
# Login ke PostgreSQL
psql -h localhost -U postgres -d zendgo

# Check tables
\dt

# Expected output:
#               List of relations
#  Schema |      Name       | Type  |  Owner   
# --------+-----------------+-------+----------
#  public | api_keys        | table | postgres
#  public | message_logs    | table | postgres
#  public | rate_limits     | table | postgres
#  public | sessions        | table | postgres
```

---

## Production Deployment

### Server Requirements

| Component | Specification |
|-----------|---------------|
| **OS** | Ubuntu 20.04 LTS / Debian 11+ |
| **CPU** | 4+ cores |
| **RAM** | 8+ GB |
| **Storage** | 50+ GB SSD |
| **Network** | 100+ Mbps |

### Security Hardening

1. **Setup Firewall**
```bash
# UFW (Ubuntu)
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 80/tcp    # HTTP
sudo ufw allow 443/tcp   # HTTPS
sudo ufw enable
```

2. **Setup SSL/TLS with Let's Encrypt**
```bash
# Install Certbot
sudo apt install certbot python3-certbot-nginx

# Get certificate
sudo certbot --nginx -d yourdomain.com
```

3. **Setup NGINX Reverse Proxy**

Buat `/etc/nginx/sites-available/zendgo`:
```nginx
server {
    listen 80;
    server_name yourdomain.com;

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
    }
}
```

```bash
# Enable site
sudo ln -s /etc/nginx/sites-available/zendgo /etc/nginx/sites-enabled/

# Test config
sudo nginx -t

# Reload nginx
sudo systemctl reload nginx
```

### Database Backup

```bash
# Create backup script
cat > /opt/zendgo/backup.sh << 'EOF'
#!/bin/bash
BACKUP_DIR="/opt/backups/zendgo"
DATE=$(date +%Y%m%d_%H%M%S)
pg_dump -U postgres zendgo > $BACKUP_DIR/zendgo_$DATE.sql
find $BACKUP_DIR -name "*.sql" -mtime +7 -delete
EOF

chmod +x /opt/zendgo/backup.sh

# Add to crontab
crontab -e
# 0 2 * * * /opt/zendgo/backup.sh
```

---

## Docker Installation

### Dockerfile

Buat file `Dockerfile`:
```dockerfile
FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o zendgo main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /app/zendgo .
COPY --from=builder /app/templates ./templates

EXPOSE 3000
CMD ["./zendgo"]
```

### Docker Compose

Buat file `docker-compose.yml`:
```yaml
version: '3.8'

services:
  zendgo:
    build: .
    ports:
      - "3000:3000"
    environment:
      - PORT=3000
      - DB_HOST=db
      - DB_PORT=5432
      - DB_USER=postgres
      - DB_PASSWORD=postgres
      - DB_NAME=zendgo
      - GIN_MODE=release
    depends_on:
      db:
        condition: service_healthy
    restart: unless-stopped
    volumes:
      - zendgo_sessions:/tmp/zendgo_sessions

  db:
    image: postgres:15-alpine
    environment:
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=postgres
      - POSTGRES_DB=zendgo
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5
    restart: unless-stopped

volumes:
  postgres_data:
  zendgo_sessions:
```

### Run with Docker

```bash
# Build and run
docker-compose up -d

# Check logs
docker-compose logs -f zendgo

# Stop
docker-compose down
```

---

## Troubleshooting

### Problem: Go Version Too Old

**Error:**
```
# github.com/some/package
undefined: some.NewFeature
```

**Solution:**
```bash
# Check Go version
go version

# Update Go (Ubuntu)
sudo add-apt-repository ppa:longsleep/golang-backports
sudo apt update
sudo apt install golang-go

# Or download from golang.org
wget https://go.dev/dl/go1.25.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.25.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

### Problem: PostgreSQL Connection Failed

**Error:**
```
failed to connect to database: dial tcp [::1]:5432: connect: connection refused
```

**Solution:**
```bash
# Check PostgreSQL status
sudo systemctl status postgresql

# Start PostgreSQL
sudo systemctl start postgresql

# Check PostgreSQL is listening
sudo netstat -plnt | grep 5432

# Check pg_hba.conf
sudo nano /etc/postgresql/*/main/pg_hba.conf
# Add: host all all 127.0.0.1/32 md5

# Restart PostgreSQL
sudo systemctl restart postgresql
```

### Problem: Port Already in Use

**Error:**
```
Failed to start server: listen tcp :3000: bind: address already in use
```

**Solution:**
```bash
# Find process using port 3000
lsof -i :3000

# Kill process
kill -9 <PID>

# Or change port in .env
PORT=3001
```

### Problem: Permission Denied

**Error:**
```
permission denied for table sessions
```

**Solution:**
```bash
# Grant permissions
psql -U postgres -d zendgo

GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO your_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO your_user;
```

### Problem: Dependencies Download Failed

**Error:**
```
package github.com/xxx/yyy: no required module provides package
```

**Solution:**
```bash
# Clear Go cache
go clean -cache -modcache -i -r

# Re-download dependencies
go mod download

# Tidy modules
go mod tidy
```

---

## Next Steps

Setelah instalasi berhasil, lanjutkan ke:

1. [Configuration Guide](CONFIGURATION_GUIDE.md) - Konfigurasi lanjutan
2. [Session & Pairing Guide](SESSION_PAIRING_GUIDE.md) - Setup WhatsApp session
3. [API Documentation](API_DOCUMENTATION.md) - Mulai menggunakan API
4. [cURL Examples](CURL_EXAMPLES.md) - Contoh penggunaan API

---

## Support

Jika mengalami masalah:

- 📖 Baca [Troubleshooting Guide](TROUBLESHOOTING.md)
- ❓ Lihat [FAQ](FAQ.md)
- 📧 Hubungi support@zendgo.web.id

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
