# Changelog

Semua perubahan penting pada proyek ZendGo akan didokumentasikan di file ini.

Format berdasarkan [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

---

## [1.0.0] - 2026-03-14

### ✨ Added - Fitur Baru

#### Production Readiness
- **HTTPS/TLS Support** - Konfigurasi TLS untuk secure connection
- **Structured Logging** - Zerolog dengan format JSON/console
- **Comprehensive Health Checks** - `/health`, `/ready`, `/live`, `/stats` endpoints
- **Prometheus Metrics** - `/metrics` endpoint untuk monitoring
- **Graceful Shutdown** - Proper shutdown dengan timeout
- **Environment-based Configuration** - development/staging/production modes

#### Security
- **Input Validation & Sanitization** - Utility untuk validasi phone, email, URL
- **Admin API Key Support** - Separate API key untuk admin operations
- **Database Connection Pool** - Configurable pool untuk performance
- **Rate Limit Headers Fix** - Fixed bug pada header generation

#### Monitoring & Observability
- **Runtime Metrics** - Goroutines, memory, GC stats
- **Database Metrics** - Connection pool monitoring
- **Prometheus Integration** - Ready-to-use metrics endpoint
- **Grafana Dashboard** - Optional monitoring stack

#### DevOps
- **Docker Support** - Multi-stage Dockerfile (development & production)
- **Docker Compose** - Complete stack dengan PostgreSQL, backup, monitoring
- **Backup Scripts** - Automated database backup & restore
- **SSL Certificate Generator** - Script untuk generate self-signed cert
- **Systemd Service** - Production-ready service configuration

#### Documentation
- **Production Deployment Guide** - Comprehensive deployment documentation
- **Security Hardening Guide** - Best practices untuk production security
- **Monitoring Setup** - Prometheus & Grafana configuration

### 🐛 Fixed - Bug Fixes

- **Rate Limit Headers** - Fixed incorrect header generation (string(rune()) → fmt.Sprintf)
- **Location Logging** - Fixed coordinate logging (string(rune()) → fmt.Sprintf)
- **WhatsApp Event Logging** - Replaced log.Printf dengan structured logging

### 🔧 Changed - Changes

- **Config Structure** - Extended dengan TLS, logging, metrics, backup settings
- **Logging System** - Dari log.Printf ke Zerolog structured logging
- **Main.go Refactoring** - Improved server setup dengan graceful shutdown
- **WhatsApp Service** - Added DisconnectAll() method untuk cleanup

### ⚙️ Technical Details

#### Configuration Changes
```bash
# New environment variables
ENVIRONMENT=development|staging|production
ENABLE_TLS=true|false
TLS_CERT_FILE=/path/to/cert.pem
TLS_KEY_FILE=/path/to/key.pem
LOG_LEVEL=debug|info|warn|error
LOG_FORMAT=json|console
ENABLE_METRICS=true|false
METRICS_PORT=9090
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=300
ADMIN_API_KEY=your_admin_key
BACKUP_ENABLED=true|false
BACKUP_DIR=./backups
BACKUP_SCHEDULE="0 2 * * *"
```

#### New Endpoints
```
GET /health          - Comprehensive health check (with ?detailed=true)
GET /ready           - Kubernetes readiness probe
GET /live            - Kubernetes liveness probe
GET /stats           - Service statistics
GET /metrics         - Prometheus-format metrics
GET /metrics/json    - JSON-format metrics
```

#### New Utilities
```go
// utils/logger
logger.Init(level, format)
logger.GetLogger(component)
logger.Info(msg, fields)
logger.Error(msg, fields)

// utils/validator
validator.ValidatePhone(phone)
validator.ValidateEmail(email)
validator.ValidateURL(url)
validator.SanitizeString(s)
validator.SanitizePhoneNumber(phone)
```

### 📦 Dependencies

No new external dependencies added.

Using existing dependencies more effectively:
- `github.com/rs/zerolog` - Already in go.mod, now properly utilized
- `github.com/gin-gonic/gin` - Enhanced usage for test contexts

### 📝 Notes

#### Breaking Changes
None. All changes are backward compatible.

#### Migration Guide
1. Copy `.env.example` to `.env`
2. Review new configuration options
3. Update environment variables as needed
4. For Docker: `docker-compose up -d`
5. For manual: Rebuild with `go build`

#### Security Recommendations
1. **Change JWT_SECRET** - Generate new random string (min 32 chars)
2. **Set ADMIN_API_KEY** - For admin operations
3. **Enable TLS** - Use Let's Encrypt for production
4. **Configure Firewall** - Only expose necessary ports
5. **Setup Backups** - Enable automated backups
6. **Monitor Logs** - Setup alerting for errors

### 🎯 Production Checklist

Before deploying to production:

- [ ] Change all default secrets (JWT_SECRET, DB_PASSWORD, ADMIN_API_KEY)
- [ ] Enable TLS with valid certificate
- [ ] Configure firewall rules
- [ ] Setup automated backups
- [ ] Configure monitoring (Prometheus/Grafana)
- [ ] Test health check endpoints
- [ ] Review rate limiting settings
- [ ] Setup log aggregation
- [ ] Test disaster recovery
- [ ] Document runbook

---

## [0.1.0] - 2024-XX-XX

### Initial Release

#### Features
- WhatsApp Gateway dengan Whatsmeow library
- Pairing Code authentication
- Multi-session support
- 9 message types (text, image, video, document, audio, location, contact, CTA button, list)
- API Key management
- Rate limiting
- In-memory caching
- PostgreSQL database
- RESTful API
- Dashboard HTML

#### Endpoints
- API Key CRUD
- Session management
- Send messages
- Message history

---

## Version Guidelines

Format: `[MAJOR.MINOR.PATCH]`

- **MAJOR**: Breaking changes
- **MINOR**: New features (backward compatible)
- **PATCH**: Bug fixes (backward compatible)

### Change Categories

- **Added**: New features
- **Changed**: Changes in existing functionality
- **Deprecated**: Soon-to-be removed features
- **Removed**: Removed features
- **Fixed**: Bug fixes
- **Security**: Security improvements

---

**For more information:**
- Website: [zendgo.web.id](https://zendgo.web.id)
- Documentation: `/docs` folder
- Support: support@zendgo.web.id

*Powered by zendgo.web.id*
