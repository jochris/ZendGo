# ZendGo WhatsApp Gateway - Documentation Index

Selamat datang di dokumentasi ZendGo WhatsApp Gateway!

## 📚 Available Documentation

### 1. [API Documentation (API.md)](./API.md)
Dokumentasi lengkap semua endpoint API yang tersedia:
- Authentication
- API Key Management
- Session Management  
- Send Messages (Text, Image, Video, Document, Audio, Location, Contact)
- Message History dengan detail lengkap

### 2. [Curl Examples (CURL_EXAMPLES.md)](./CURL_EXAMPLES.md) ⭐
Kumpulan contoh curl command lengkap untuk semua endpoint:
- Copy-paste ready curl commands
- Example requests dan responses
- Complete workflow example
- Tips dan notes

## 🚀 Quick Start

### 1. Create API Key
```bash
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{"name":"My API Key"}'
```

### 2. Create Session
```bash
curl -X POST http://localhost:3000/api/sessions \
  -H "Content-Type: application/json" \
  -H "X-API-Key: YOUR_API_KEY" \
  -d '{"phone_number":"6281234567890"}'
```

### 3. Generate Pairing Code
```bash
curl -X POST http://localhost:3000/api/sessions/SESSION_ID/pair \
  -H "X-API-Key: YOUR_API_KEY"
```

### 4. Send Message
```bash
curl -X POST http://localhost:3000/api/messages/text \
  -H "Content-Type: application/json" \
  -H "X-API-Key: YOUR_API_KEY" \
  -d '{
    "session_id":"SESSION_ID",
    "recipient":"6289876543210",
    "message":"Hello from ZendGo!"
  }'
```

### 5. View Message History
```bash
curl "http://localhost:3000/api/messages/history?limit=10" \
  -H "X-API-Key: YOUR_API_KEY"
```

## 📋 Available Endpoints

### Public Endpoints (No Auth Required)
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/api/keys` | Create API key |
| GET | `/api/keys` | List API keys |
| GET | `/api/keys/:key` | Get API key details |
| DELETE | `/api/keys/:key` | Revoke API key |
| PUT | `/api/keys/:key` | Update API key |
| DELETE | `/api/keys/:key/permanent` | Delete API key |

### Protected Endpoints (Auth Required)
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/sessions` | Create session |
| GET | `/api/sessions` | List sessions |
| GET | `/api/sessions/:id` | Get session details |
| GET | `/api/sessions/:id/status` | Get session status |
| POST | `/api/sessions/:id/pair` | Generate pairing code |
| POST | `/api/sessions/:id/disconnect` | Disconnect session |
| DELETE | `/api/sessions/:id` | Delete session |
| POST | `/api/messages/text` | Send text message |
| POST | `/api/messages/image` | Send image message |
| POST | `/api/messages/video` | Send video message |
| POST | `/api/messages/document` | Send document message |
| POST | `/api/messages/audio` | Send audio message |
| POST | `/api/messages/location` | Send location message |
| POST | `/api/messages/contact` | Send contact message |
| GET | `/api/messages/history` | Get message history |
| GET | `/api/messages/history/:id` | Get message detail |

## 🔐 Authentication

Semua endpoint protected memerlukan API key:
```
X-API-Key: your_api_key
```

atau

```
Authorization: Bearer your_api_key
```

## 📊 Message History Features

- **Filtering**: Filter by session_id, recipient, message_type, status
- **Pagination**: Support limit dan offset
- **Detailed Info**: Message ID, timestamps, retry count, metadata
- **Status Tracking**: sent, delivered, read, failed

## 🎯 Footer Format

Semua pesan otomatis menyertakan footer:
```
└─ Powered by zendgo.web.id
```

## 📞 Phone Number Format

- ✅ `6281234567890` (dengan kode negara)
- ❌ `+6281234567890` (tanpa +)
- ❌ `081234567890` (harus dengan kode negara)

## 💡 Examples

Lihat [API.md](./API.md) untuk contoh lengkap setiap endpoint.

---

**Version:** 1.0.0  
**Last Updated:** March 14, 2026  
**Website:** zendgo.web.id
