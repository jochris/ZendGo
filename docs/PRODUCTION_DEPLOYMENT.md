# 🚀 ZendGo Production Deployment Guide

Panduan lengkap untuk deploy ZendGo WhatsApp Gateway ke production.

---

## 📋 Table of Contents

1. [Prerequisites](#prerequisites)
2. [Preparation](#preparation)
3. [Deployment Options](#deployment-options)
4. [Docker Deployment (Recommended)](#docker-deployment)
5. [Manual Deployment](#manual-deployment)
6. [Security Hardening](#security-hardening)
7. [Monitoring & Logging](#monitoring--logging)
8. [Backup & Recovery](#backup--recovery)
9. [Troubleshooting](#troubleshooting)

---

## Prerequisites

### Minimum Requirements
- **CPU**: 2 cores
- **RAM**: 2 GB
- **Storage**: 10 GB
- **OS**: Linux (Ubuntu 20.04+, CentOS 7+)
- **Go**: 1.25+ (untuk manual deployment)
- **Docker**: 20.10+ (untuk Docker deployment)
- **PostgreSQL**: 14+

### Recommended Requirements
- **CPU**: 4 cores
- **RAM**: 4 GB
- **Storage**: 20 GB SSD
- **OS**: Ubuntu 22.04 LTS
- **Load Balancer**: Nginx/Traefik

---

## Preparation

### 1. Clone Repository

```bash
git clone https://github.com/your-org/zendgo.git
cd zendgo
```

### 2. Setup Environment

```bash
cp .env.example .env
nano .env
```

**Konfigurasi penting yang harus diubah:**

```bash
# Environment
ENVIRONMENT=production

# Security (GENERATE NEW ONES!)
JWT_SECRET=$(openssl rand -base64 32)
ADMIN_API_KEY=zendgo_$(openssl rand -hex 32)

# Database
DB_PASSWORD=$(openssl rand -base64 16)

# TLS
ENABLE_TLS=true
TLS_CERT_FILE=/app/certs/server.crt
TLS_KEY_FILE=/app/certs/server.key
```

### 3. Generate SSL Certificate

**Option 1: Self-signed (Development/Testing)**

```bash
chmod +x scripts/generate-ssl.sh
./scripts/generate-ssl.sh
```

**Option 2: Let's Encrypt (Production)**

```bash
# Install certbot
sudo apt install certbot

# Generate certificate
sudo certbot certonly --standalone -d yourdomain.com

# Certificates will be at:
# /etc/letsencrypt/live/yourdomain.com/fullchain.pem
# /etc/letsencrypt/live/yourdomain.com/privkey.pem
```

---

## Deployment Options

### Option 1: Docker Compose (Recommended)

**Keuntungan:**
- ✅ Easy setup
- ✅ Isolated environment
- ✅ Easy scaling
- ✅ Built-in monitoring
- ✅ Automated backups

**Steps:**

1. **Start semua services:**

```bash
docker-compose up -d
```

2. **Check logs:**

```bash
docker-compose logs -f zendgo
docker-compose logs -f postgres
```

3. **Verify health:**

```bash
curl http://localhost:3000/health
```

4. **Start monitoring stack (optional):**

```bash
docker-compose --profile monitoring up -d
```

### Option 2: Manual Deployment

**Steps:**

1. **Install dependencies:**

```bash
# Install Go
wget https://go.dev/dl/go1.25.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.25.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Install PostgreSQL
sudo apt install postgresql postgresql-contrib
```

2. **Setup database:**

```bash
sudo -u postgres psql
CREATE DATABASE zendgo2;
CREATE USER zendgo WITH PASSWORD 'your_secure_password';
GRANT ALL PRIVILEGES ON DATABASE zendgo2 TO zendgo;
\q
```

3. **Build application:**

```bash
go mod download
CGO_ENABLED=0 go build -o zendgo main.go
```

4. **Create systemd service:**

```bash
sudo nano /etc/systemd/system/zendgo.service
```

```ini
[Unit]
Description=ZendGo WhatsApp Gateway
After=network.target postgresql.service

[Service]
Type=exec
User=zendgo
Group=zendgo
WorkingDirectory=/opt/zendgo
EnvironmentFile=/opt/zendgo/.env
ExecStart=/opt/zendgo/zendgo
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal
SyslogIdentifier=zendgo

# Security hardening
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/zendgo/backups /tmp

[Install]
WantedBy=multi-user.target
```

5. **Start service:**

```bash
sudo systemctl daemon-reload
sudo systemctl enable zendgo
sudo systemctl start zendgo
sudo systemctl status zendgo
```

### Option 3: Kubernetes (Enterprise)

Untuk deployment Kubernetes, lihat folder `k8s/`.

---

## Security Hardening

### 1. Firewall Configuration

```bash
# UFW (Ubuntu)
sudo ufw allow 22/tcp        # SSH
sudo ufw allow 443/tcp       # HTTPS
sudo ufw allow 9090/tcp      # Metrics (internal only)
sudo ufw enable

# iptables
sudo iptables -A INPUT -p tcp --dport 22 -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 443 -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 9090 -s 10.0.0.0/8 -j ACCEPT
sudo iptables -A INPUT -j DROP
```

### 2. Database Security

```sql
-- Restrict database access
REVOKE ALL ON DATABASE zendgo2 FROM PUBLIC;

-- Create read-only user for monitoring
CREATE USER zendgo_readonly WITH PASSWORD 'readonly_password';
GRANT SELECT ON ALL TABLES IN SCHEMA public TO zendgo_readonly;
```

### 3. Rate Limiting

Adjust di `.env`:

```bash
RATE_LIMIT_COUNT=50       # Lebih ketat untuk production
RATE_LIMIT_WINDOW=3600
```

### 4. API Key Security

- Simpan API keys di secure vault (HashiCorp Vault, AWS Secrets Manager)
- Rotate API keys secara berkala
- Gunakan admin API key untuk operasi sensitif

---

## Monitoring & Logging

### 1. Access Metrics

```bash
# Prometheus metrics
curl http://localhost:9090/metrics

# JSON metrics
curl http://localhost:9090/metrics/json

# Health stats
curl http://localhost:3000/stats
```

### 2. Grafana Dashboard

Jika menggunakan Docker dengan monitoring profile:

```
URL: http://localhost:3001
Username: admin
Password: admin (change this!)
```

### 3. Log Aggregation

**Journalctl (systemd):**

```bash
# Real-time logs
sudo journalctl -u zendgo -f

# Last 100 lines
sudo journalctl -u zendgo -n 100

# Since specific time
sudo journalctl -u zendgo --since "2024-01-01 00:00:00"
```

**Docker logs:**

```bash
docker-compose logs -f zendgo
docker-compose logs --tail=100 zendgo
```

### 4. Alerting Setup

Setup alerting di Prometheus/Grafana untuk:
- Service down (health check failed)
- High memory usage (>80%)
- High error rate (>5%)
- Database connection pool exhausted
- Rate limit exceeded

---

## Backup & Recovery

### 1. Automated Backups (Docker)

Backup service sudah included di docker-compose:

```bash
# Backup location
docker-compose exec backup ls -lh /backups

# Copy backup to local
docker-compose cp backup:/backups ./backups
```

### 2. Manual Backup

```bash
chmod +x scripts/backup.sh
./scripts/backup.sh
```

### 3. Restore from Backup

```bash
chmod +x scripts/restore.sh
./scripts/restore.sh zendgo2_20240101_120000.sql.gz
```

### 4. Backup Schedule

Default: Daily at 2 AM (cron: `0 2 * * *`)

Change di `.env`:

```bash
BACKUP_SCHEDULE=0 */6 * * *  # Every 6 hours
```

---

## Performance Tuning

### 1. Database Connection Pool

Di `.env`:

```bash
DB_MAX_OPEN_CONNS=50      # Sesuaikan dengan RAM
DB_MAX_IDLE_CONNS=10
DB_CONN_MAX_LIFETIME=600
```

### 2. Go Runtime

```bash
# Set GOMAXPROCS
export GOMAXPROCS=4

# Set memory limit
export GOMEMLIMIT=2GiB
```

### 3. System Tuning

```bash
# Increase file descriptor limit
echo "zendgo soft nofile 65536" | sudo tee -a /etc/security/limits.conf
echo "zendgo hard nofile 65536" | sudo tee -a /etc/security/limits.conf

# Increase TCP connections
echo "net.core.somaxconn=65535" | sudo tee -a /etc/sysctl.conf
echo "net.ipv4.tcp_max_syn_backlog=65535" | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

---

## Troubleshooting

### Service Won't Start

```bash
# Check logs
sudo journalctl -u zendgo -n 50

# Check database connection
docker-compose exec postgres pg_isready

# Check port availability
sudo netstat -tulpn | grep :3000
```

### High Memory Usage

```bash
# Check memory stats
curl http://localhost:9090/metrics | grep zendgo_memory

# Profile application
go tool pprof http://localhost:9090/debug/pprof/heap
```

### Database Connection Issues

```bash
# Check PostgreSQL status
sudo systemctl status postgresql

# Check connection pool
curl http://localhost:9090/metrics/json | jq '.data.database'

# Restart database
sudo systemctl restart postgresql
```

### WhatsApp Connection Issues

```bash
# Check session status
curl -H "X-API-Key: YOUR_KEY" http://localhost:3000/api/sessions

# Check logs for session events
sudo journalctl -u zendgo | grep "Session"
```

---

## Production Checklist

- [ ] Change all default passwords
- [ ] Generate new JWT_SECRET dan ADMIN_API_KEY
- [ ] Enable TLS dengan valid certificate
- [ ] Configure firewall rules
- [ ] Setup automated backups
- [ ] Configure monitoring & alerting
- [ ] Test disaster recovery
- [ ] Document runbook untuk common issues
- [ ] Setup log aggregation (ELK/Loki)
- [ ] Configure rate limiting
- [ ] Load testing
- [ ] Security scanning
- [ ] Setup CI/CD pipeline

---

## Support

Untuk bantuan lebih lanjut:

- 📧 **Email**: support@zendgo.web.id
- 📖 **Website**: [zendgo.web.id](https://zendgo.web.id)
- 📚 **Documentation**: `/docs` folder

---

**Last Updated**: March 14, 2026
**Version**: 1.0.0

*Powered by zendgo.web.id*
