# 📚 ZendGo Documentation

Dokumentasi lengkap **ZendGo WhatsApp Gateway** - Enterprise-grade WhatsApp Business API.

---

## 📖 Daftar Isi

### 🚀 Getting Started
| Dokumen | Deskripsi |
|---------|-----------|
| [🏠 Overview](README.md) | Pengenalan ZendGo dan fitur utama |
| [⚙️ Installation Guide](INSTALLATION_GUIDE.md) | Panduan instalasi step-by-step |
| [🔧 Configuration Guide](CONFIGURATION_GUIDE.md) | Konfigurasi environment dan settings |

### 📡 API Documentation
| Dokumen | Deskripsi |
|---------|-----------|
| [📋 API Documentation](API_DOCUMENTATION.md) | Referensi lengkap semua endpoint API |
| [🔑 API Key Management](API_KEY_MANAGEMENT.md) | Panduan mengelola API keys |
| [💬 Message Types Guide](MESSAGE_TYPES_GUIDE.md) | Panduan lengkap tipe pesan yang didukung |
| [📊 Rate Limiting Guide](RATE_LIMITING_GUIDE.md) | Memahami dan mengelola rate limits |
| [⚠️ Error Handling Guide](ERROR_HANDLING_GUIDE.md) | Panduan handling errors dan troubleshooting |

### 🔗 Production Features
| Dokumen | Deskripsi |
|---------|-----------|
| [🚀 Production Features](PRODUCTION_FEATURES.md) | Overview semua fitur production |
| [📬 Webhook Guide](WEBHOOK_GUIDE.md) | Real-time webhook notifications |
| [🔄 Message Queue](MESSAGE_QUEUE_GUIDE.md) | Async message processing |
| [📊 Audit Logging](AUDIT_LOGGING_GUIDE.md) | Security audit trail |
| [📝 Message Templates](MESSAGE_TEMPLATES_GUIDE.md) | Reusable message templates |
| [🔐 Security Guide](SECURITY_GUIDE.md) | Security best practices |
| [🏭 Production Deployment](PRODUCTION_DEPLOYMENT.md) | Deploy ke production |

### 🔗 Integration Guides
| Dokumen | Deskripsi |
|---------|-----------|
| [📡 cURL Examples](CURL_EXAMPLES.md) | Contoh lengkap menggunakan cURL |
| [🛠️ SDK Examples](SDK_EXAMPLES.md) | Contoh integrasi dengan Node.js, Python, PHP |

### 📚 Advanced Topics
| Dokumen | Deskripsi |
|---------|-----------|
| [🔐 Session & Pairing Guide](SESSION_PAIRING_GUIDE.md) | Panduan lengkap session management dan pairing |
| [🔄 Webhook Guide](WEBHOOK_GUIDE.md) | Setup webhooks untuk real-time updates |
| [🔍 Troubleshooting](TROUBLESHOOTING.md) | Solusi masalah umum |
| [❓ FAQ](FAQ.md) | Pertanyaan yang sering diajukan |
| [📝 Changelog](../CHANGELOG.md) | Riwayat perubahan versi |

---

## 🎯 Apa itu ZendGo?

**ZendGo** adalah WhatsApp Gateway API yang dibangun dengan Go (Golang) dan Whatsmeow library, dirancang untuk kebutuhan enterprise dengan fitur lengkap dan performa tinggi.

### ✨ Fitur Utama

#### 🔐 Session Management
- **Pairing Code Authentication** - Hubungkan WhatsApp tanpa scan QR code
- **Multi-Session Support** - Kelola multiple WhatsApp accounts
- **Session Persistence** - Session tersimpan dan dapat di-restore
- **Real-time Status** - Monitor status koneksi secara real-time

#### 💬 Rich Message Types
| Tipe | Deskripsi |
|------|-----------|
| 📝 **Text** | Pesan teks dengan formatting |
| 🖼️ **Image** | Gambar dengan caption custom |
| 🎬 **Video** | Video dengan caption custom |
| 📄 **Document** | Dokumen dengan filename custom |
| 🎵 **Audio** | Pesan suara |
| 📍 **Location** | Lokasi dengan nama dan alamat |
| 👤 **Contact** | Kontak dengan VCard |
| 🔘 **CTA Button** | Tombol Call-to-Action (1-3 tombol) |
| 📋 **List Message** | Menu list dengan sections |

#### 🛡️ Security & Management
- **API Key Authentication** - Secure access control
- **Rate Limiting** - configurable per API key
- **Message Logging** - Complete audit trail
- **User Management** - Multi-user support

#### ⚡ Performance
- **In-Memory Caching** - Fast response times
- **Connection Pooling** - Efficient resource usage
- **Auto-Reconnect** - Automatic connection recovery

---

## 🚀 Quick Start

### 1. Install Dependencies

```bash
go mod download
```

### 2. Setup Environment

```bash
cp .env.example .env
# Edit .env dengan konfigurasi Anda
```

### 3. Setup Database

```sql
CREATE DATABASE zendgo;
```

### 4. Run Application

```bash
go run main.go
```

Server akan berjalan di `http://localhost:3000`

---

## 📡 API Endpoints Overview

### 🔑 API Key Management

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| `POST` | `/api/keys` | Create API key baru |
| `GET` | `/api/keys` | List semua API keys |
| `GET` | `/api/keys/:key` | Get detail API key |
| `PUT` | `/api/keys/:key` | Update API key |
| `DELETE` | `/api/keys/:key` | Revoke API key |
| `DELETE` | `/api/keys/:key/permanent` | Delete API key permanen |

### 📱 Session Management

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| `POST` | `/api/sessions` | Create session baru |
| `GET` | `/api/sessions` | List semua sessions |
| `GET` | `/api/sessions/:session_id` | Get detail session |
| `GET` | `/api/sessions/:session_id/status` | Get connection status |
| `POST` | `/api/sessions/:session_id/pair` | Generate pairing code |
| `POST` | `/api/sessions/:session_id/disconnect` | Disconnect session |
| `DELETE` | `/api/sessions/:session_id` | Delete session |

### 💬 Send Messages

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| `POST` | `/api/messages/text` | Send text message |
| `POST` | `/api/messages/image` | Send image message |
| `POST` | `/api/messages/video` | Send video message |
| `POST` | `/api/messages/document` | Send document message |
| `POST` | `/api/messages/audio` | Send audio message |
| `POST` | `/api/messages/location` | Send location message |
| `POST` | `/api/messages/contact` | Send contact message |
| `POST` | `/api/messages/cta-button` | Send CTA button message |
| `POST` | `/api/messages/list` | Send list message |

### 📊 Message History

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| `GET` | `/api/messages/history` | Get message logs dengan filters |
| `GET` | `/api/messages/history/:id` | Get detail message log |

---

## 🔑 Authentication

Semua endpoint (kecuali health check dan docs) memerlukan API key.

### Cara Mengirim API Key

**Option 1: X-API-Key Header**
```bash
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: your_api_key_here" \
  -H "Content-Type: application/json" \
  -d '{"session_id":"xxx","recipient":"628xxx","message":"Hello"}'
```

**Option 2: Authorization Header**
```bash
curl -X POST http://localhost:3000/api/messages/text \
  -H "Authorization: Bearer your_api_key_here" \
  -H "Content-Type: application/json" \
  -d '{"session_id":"xxx","recipient":"628xxx","message":"Hello"}'
```

---

## 📝 Response Format

### Success Response

```json
{
  "success": true,
  "data": {
    // Response data
  },
  "message": "Operation successful"
}
```

### Error Response

```json
{
  "success": false,
  "error": "Error type",
  "message": "Detailed error description"
}
```

---

## 🎯 Use Cases

### 1. E-Commerce Notifications
```bash
# Order confirmation
POST /api/messages/text
{
  "session_id": "session_123",
  "recipient": "6281234567890",
  "message": "Terima kasih! Order #ORD123 telah diterima."
}
```

### 2. Appointment Reminders
```bash
# Appointment reminder dengan location
POST /api/messages/location
{
  "session_id": "session_123",
  "recipient": "6281234567890",
  "latitude": -6.2088,
  "longitude": 106.8456,
  "name": "Klinik Sehat",
  "address": "Jl. Sudirman No. 123, Jakarta"
}
```

### 3. Product Catalog
```bash
# Product catalog dengan image
POST /api/messages/image
{
  "session_id": "session_123",
  "recipient": "6281234567890",
  "image_url": "https://example.com/product.jpg",
  "caption": "Produk Terbaru!\nHarga: Rp 99.000\nStok terbatas!"
}
```

### 4. Interactive Menu
```bash
# Menu list
POST /api/messages/list
{
  "session_id": "session_123",
  "recipient": "6281234567890",
  "title": "Menu Layanan",
  "button_text": "Pilih Layanan",
  "sections": [
    {
      "title": "Layanan Utama",
      "rows": [
        {"id": "cek_resi", "title": "Cek Resi", "description": "Lacak pengiriman Anda"},
        {"id": "bantuan", "title": "Bantuan", "description": "Hubungi customer service"}
      ]
    }
  ]
}
```

---

## 📊 Rate Limiting

Setiap API key memiliki rate limit untuk mencegah abuse.

### Default Limits
- **100 requests** per **3600 detik** (1 jam)

### Custom Rate Limit

Saat membuat API key, Anda dapat menentukan limit custom:

```json
{
  "name": "Production Key",
  "rate_limit": 1000,
  "rate_window": 3600
}
```

### Rate Limit Headers

Response akan menyertakan headers:

```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1773460000
```

---

## 🖼️ Message Footer

Semua pesan otomatis menyertakan footer:

```
└─ Powered by zendgo.web.id
```

Footer ditambahkan 3 baris di bawah konten pesan utama.

---

## 📱 Phone Number Format

Nomor telepon harus dalam **format internasional**:

| Format | Status | Contoh |
|--------|--------|--------|
| ✅ Benar | Dengan kode negara | `6281234567890` |
| ✅ Benar | USA | `12025551234` |
| ❌ Salah | Dengan + | `+6281234567890` |
| ❌ Salah | Tanpa kode negara | `081234567890` |
| ❌ Salah | Dengan spasi/karakter | `+62 (812) 3456-7890` |

---

## 🛠️ Technology Stack

| Component | Technology |
|-----------|------------|
| **Language** | Go 1.25.0 |
| **Framework** | Gin v1.12.0 |
| **WhatsApp Library** | Whatsmeow |
| **Database** | PostgreSQL |
| **ORM** | GORM v1.31.1 |
| **Caching** | In-Memory Cache (Custom) |
| **Session Storage** | SQLite (per session) |

---

## 📖 Documentation Navigation

### Untuk Pengguna Baru
1. Mulai dari [Installation Guide](INSTALLATION_GUIDE.md)
2. Lanjut ke [Configuration Guide](CONFIGURATION_GUIDE.md)
3. Baca [Session & Pairing Guide](SESSION_PAIRING_GUIDE.md)
4. Pelajari [API Documentation](API_DOCUMENTATION.md)
5. Coba [cURL Examples](CURL_EXAMPLES.md)

### Untuk Developer
1. [API Documentation](API_DOCUMENTATION.md) - Referensi lengkap
2. [SDK Examples](SDK_EXAMPLES.md) - Contoh kode
3. [Error Handling Guide](ERROR_HANDLING_GUIDE.md) - Handle errors
4. [Troubleshooting](TROUBLESHOOTING.md) - Solusi masalah

### Untuk Admin/DevOps
1. [Configuration Guide](CONFIGURATION_GUIDE.md) - Setup environment
2. [Rate Limiting Guide](RATE_LIMITING_GUIDE.md) - Manage limits
3. [API Key Management](API_KEY_MANAGEMENT.md) - Manage access
4. [Troubleshooting](TROUBLESHOOTING.md) - Troubleshoot issues

---

## 🔗 External Links

- **Website**: [zendgo.web.id](https://zendgo.web.id)
- **GitHub**: [ZendGo Repository]
- **Whatsmeow**: [Whatsmeow Documentation](https://github.com/tulir/whatsmeow)
- **Gin Framework**: [Gin Documentation](https://gin-gonic.com/docs/)

---

## 📞 Support

Untuk bantuan lebih lanjut:

- 📧 **Email**: support@zendgo.web.id
- 💬 **Discord**: [Join Discord Server]
- 📖 **Website**: [zendgo.web.id](https://zendgo.web.id)

---

## 📄 License

MIT License - See LICENSE file for details.

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
