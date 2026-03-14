# 🚀 ZendGo - Enterprise WhatsApp Gateway

[![Go Version](https://img.shields.io/badge/Go-1.25.0-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-Ready-blue?logo=docker)](https://www.docker.com)

**ZendGo** adalah WhatsApp Gateway API enterprise-grade yang dibangun dengan Go (Golang) dan library Whatsmeow, dirancang untuk performa tinggi, skalabilitas, dan keamanan.

---

## ✨ Fitur Utama

### 📱 Messaging
- ✅ **Text Message** - Pesan teks dengan footer otomatis
- ✅ **Image Message** - Gambar dari URL + caption custom
- ✅ **Video Message** - Video dari URL + caption custom
- ✅ **Document Message** - Dokumen dari URL + filename custom
- ✅ **Audio Message** - Audio dari URL
- ✅ **Location Message** - Lokasi dengan lat/long + nama + alamat
- ✅ **Contact Message** - Kontak dengan VCard
- ✅ **CTA Button** - 1-3 tombol interaktif (URL, call, quick reply, copy code)
- ✅ **List Message** - Menu list dengan sections

### 🔐 Security & Management
- ✅ **API Key Authentication** - Secure access control
- ✅ **Rate Limiting** - Configurable per API key
- ✅ **Pairing Code** - Connect WhatsApp tanpa scan QR
- ✅ **Multi-Session** - Kelola multiple WhatsApp accounts
- ✅ **Message Logging** - Complete audit trail

### 🏗️ Production Ready
- ✅ **HTTPS/TLS Support** - Secure connections
- ✅ **Structured Logging** - Zerolog JSON logging
- ✅ **Health Checks** - Kubernetes-ready endpoints
- ✅ **Prometheus Metrics** - Monitoring & alerting
- ✅ **Graceful Shutdown** - Proper connection cleanup
- ✅ **Docker Support** - Multi-stage build, docker-compose
- ✅ **Automated Backups** - Database backup & restore

---

## 🚀 Quick Start

### 1. Clone & Setup

```bash
git clone https://github.com/your-org/zendgo.git
cd zendgo
cp .env.example .env
```

### 2. Setup Database

```bash
# PostgreSQL
createdb zendgo2
# Atau edit .env dengan database Anda
```

### 3. Run

```bash
# Development
go run main.go

# Production build
go build -o zendgo main.go
./zendgo
```

Server berjalan di `http://localhost:3000`

---

## 🐳 Docker Deployment

### Quick Start

```bash
# Start semua services
docker-compose up -d

# Check logs
docker-compose logs -f zendgo

# Verify
curl http://localhost:3000/health
```

### Dengan Monitoring

```bash
# Start dengan Prometheus & Grafana
docker-compose --profile monitoring up -d

# Akses Grafana
# http://localhost:3001 (admin/admin)
```

---

## 📡 API Usage

### 1. Create API Key

```bash
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Production Key",
    "rate_limit": 100,
    "rate_window": 3600
  }'
```

Response:
```json
{
  "success": true,
  "data": {
    "api_key": "zendgo_xxxxx...",
    "name": "Production Key",
    "is_active": true
  }
}
```

### 2. Create Session & Pairing

```bash
# Create session
curl -X POST http://localhost:3000/api/sessions \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "6281234567890"}'

# Generate pairing code
curl -X POST http://localhost:3000/api/sessions/SESSION_ID/pair \
  -H "X-API-Key: zendgo_xxxxx..."
```

### 3. Send Message

```bash
# Text message
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "SESSION_ID",
    "recipient": "6289876543210",
    "message": "Hello from ZendGo!"
  }'

# Image message
curl -X POST http://localhost:3000/api/messages/image \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "SESSION_ID",
    "recipient": "6289876543210",
    "image_url": "https://example.com/image.jpg",
    "caption": "Check this!"
  }'
```

---

## 📚 Documentation

| Document | Description |
|----------|-------------|
| [API Documentation](docs/API_DOCUMENTATION.md) | Lengkap semua endpoint API |
| [Production Deployment](docs/PRODUCTION_DEPLOYMENT.md) | Deploy ke production |
| [cURL Examples](docs/CURL_EXAMPLES.md) | Contoh lengkap cURL |
| [Session Pairing](docs/SESSION_PAIRING_GUIDE.md) | Panduan pairing |
| [Message Types](docs/MESSAGE_TYPES_GUIDE.md) | Semua tipe pesan |
| [Rate Limiting](docs/RATE_LIMITING_GUIDE.md) | Rate limit configuration |
| [Troubleshooting](docs/TROUBLESHOOTING.md) | Solusi masalah umum |

---

## 🔧 Configuration

### Environment Variables

```bash
# Server
PORT=3000
ENVIRONMENT=production

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=zendgo2

# Security
JWT_SECRET=change-this-in-production
ADMIN_API_KEY=your_admin_key

# TLS/HTTPS
ENABLE_TLS=false
TLS_CERT_FILE=/path/to/cert.pem
TLS_KEY_FILE=/path/to/key.pem

# Logging
LOG_LEVEL=info
LOG_FORMAT=json

# Metrics
ENABLE_METRICS=true
METRICS_PORT=9090

# Rate Limiting
RATE_LIMIT_COUNT=100
RATE_LIMIT_WINDOW=3600

# Backup
BACKUP_ENABLED=true
BACKUP_DIR=./backups
```

Lihat `.env.example` untuk semua opsi.

---

## 📊 Monitoring

### Health Checks

```bash
# Basic health
curl http://localhost:3000/health

# Detailed health
curl http://localhost:3000/health?detailed=true

# Readiness probe
curl http://localhost:3000/ready

# Liveness probe
curl http://localhost:3000/live

# Statistics
curl http://localhost:3000/stats
```

### Prometheus Metrics

```bash
# Prometheus format
curl http://localhost:9090/metrics

# JSON format
curl http://localhost:9090/metrics/json
```

Metrics tersedia:
- Uptime
- Memory usage (heap, alloc, sys)
- Goroutines count
- GC stats
- Database connections
- Service info

---

## 🛠️ Development

### Requirements

- Go 1.25+
- PostgreSQL 14+
- Docker (optional)

### Run Tests

```bash
go test ./... -v
```

### Build

```bash
# Development
go build -o zendgo main.go

# Production
CGO_ENABLED=0 go build -ldflags="-w -s" -o zendgo main.go
```

### Project Structure

```
zendgo/
├── main.go                 # Entry point
├── config/                 # Configuration
├── handlers/               # HTTP handlers
├── services/               # Business logic
├── middleware/             # HTTP middleware
├── models/                 # Database models
├── database/               # Database connection
├── cache/                  # Caching
├── utils/                  # Utilities
│   ├── logger/            # Structured logging
│   └── validator/         # Input validation
├── templates/              # HTML templates
├── docs/                   # Documentation
├── scripts/                # Utility scripts
└── docker-compose.yml      # Docker setup
```

---

## 🔐 Security Best Practices

1. **Change Secrets** - Generate new JWT_SECRET dan ADMIN_API_KEY
2. **Enable TLS** - Gunakan Let's Encrypt untuk production
3. **Firewall** - Hanya expose port yang diperlukan
4. **Rate Limiting** - Adjust sesuai kebutuhan
5. **Backups** - Enable automated backups
6. **Monitoring** - Setup alerting untuk errors
7. **Updates** - Keep dependencies updated

---

## 📦 Backup & Restore

### Backup

```bash
chmod +x scripts/backup.sh
./scripts/backup.sh
```

### Restore

```bash
chmod +x scripts/restore.sh
./scripts/restore.sh backups/zendgo2_20240101_120000.sql.gz
```

### Automated Backups

Docker compose sudah include backup service yang berjalan otomatis setiap hari jam 2 AM.

---

## 🐛 Troubleshooting

### Service won't start

```bash
# Check logs
docker-compose logs zendgo

# Check database
docker-compose exec postgres pg_isready

# Check port
netstat -tulpn | grep :3000
```

### WhatsApp not connecting

```bash
# Check session status
curl -H "X-API-Key: YOUR_KEY" http://localhost:3000/api/sessions

# Regenerate pairing code
curl -X POST http://localhost:3000/api/sessions/SESSION_ID/pair \
  -H "X-API-Key: YOUR_KEY"
```

### High memory usage

```bash
# Check metrics
curl http://localhost:9090/metrics/json

# Restart service
docker-compose restart zendgo
```

---

## 🤝 Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit changes (`git commit -m 'Add AmazingFeature'`)
4. Push to branch (`git push origin feature/AmazingFeature`)
5. Open Pull Request

---

## 📄 License

Distributed under the MIT License. See `LICENSE` for more information.

---

## 📞 Support

- 📧 **Email**: support@zendgo.web.id
- 🌐 **Website**: [zendgo.web.id](https://zendgo.web.id)
- 📚 **Docs**: `/docs` folder

---

## 🙏 Acknowledgments

- [Whatsmeow](https://github.com/tulir/whatsmeow) - WhatsApp library
- [Gin Framework](https://gin-gonic.com) - Web framework
- [GORM](https://gorm.io) - ORM library
- [Zerolog](https://github.com/rs/zerolog) - Logging library

---

**Version**: 1.0.0  
**Last Updated**: March 14, 2026

*Powered by zendgo.web.id*
