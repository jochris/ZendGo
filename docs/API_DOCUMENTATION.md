# 📋 ZendGo API Documentation

Dokumentasi lengkap semua endpoint API ZendGo WhatsApp Gateway.

**Base URL**: `http://localhost:3000/api`  
**Version**: 1.0.0  
**Last Updated**: March 14, 2026

---

## 📑 Table of Contents

1. [Authentication](#authentication)
2. [Health & Info Endpoints](#health--info-endpoints)
3. [API Key Management](#api-key-management)
4. [Session Management](#session-management)
5. [Send Messages](#send-messages)
6. [Message History](#message-history)
7. [Response Codes](#response-codes)

---

## 🔐 Authentication

### Header Requirements

Semua endpoint (kecuali health check) memerlukan API key.

**Option 1: X-API-Key Header**
```
X-API-Key: zendgo_xxxxx...
```

**Option 2: Authorization Header**
```
Authorization: Bearer zendgo_xxxxx...
```

---

## 🏥 Health & Info Endpoints

### GET /health

Cek status kesehatan server.

**Authentication**: ❌ Tidak diperlukan

**Response**:
```json
{
  "status": "healthy",
  "service": "ZendGo WhatsApp Gateway",
  "version": "1.0.0"
}
```

**Status Codes**:
| Code | Deskripsi |
|------|-----------|
| 200 | Server healthy |

---

### GET /docs

Dapatkan informasi dokumentasi API.

**Authentication**: ❌ Tidak diperlukan

**Response**:
```json
{
  "success": true,
  "service": "ZendGo WhatsApp Gateway",
  "version": "1.0.0",
  "documentation": {
    "endpoints": {
      "health": "GET /health",
      "docs": "GET /docs",
      "apiKeys": {
        "create": "POST /api/keys",
        "list": "GET /api/keys",
        "get": "GET /api/keys/:key",
        "update": "PUT /api/keys/:key",
        "revoke": "DELETE /api/keys/:key",
        "delete": "DELETE /api/keys/:key/permanent"
      },
      "sessions": {
        "create": "POST /api/sessions",
        "list": "GET /api/sessions",
        "get": "GET /api/sessions/:session_id",
        "status": "GET /api/sessions/:session_id/status",
        "pair": "POST /api/sessions/:session_id/pair",
        "disconnect": "POST /api/sessions/:session_id/disconnect",
        "delete": "DELETE /api/sessions/:session_id"
      },
      "messages": {
        "text": "POST /api/messages/text",
        "image": "POST /api/messages/image",
        "video": "POST /api/messages/video",
        "document": "POST /api/messages/document",
        "audio": "POST /api/messages/audio",
        "location": "POST /api/messages/location",
        "contact": "POST /api/messages/contact",
        "cta-button": "POST /api/messages/cta-button",
        "list": "POST /api/messages/list"
      },
      "history": {
        "list": "GET /api/messages/history",
        "detail": "GET /api/messages/history/:id"
      }
    },
    "authentication": "Include API key in X-API-Key header or Authorization: Bearer <your-api-key>",
    "footer": "Powered by zendgo.web.id"
  }
}
```

---

## 🔑 API Key Management

### POST /api/keys

Membuat API key baru.

**Authentication**: ❌ Tidak diperlukan

**Request Body**:
```json
{
  "name": "Production API Key",
  "user_id": "user_123",
  "rate_limit": 100,
  "rate_window": 3600
}
```

**Request Fields**:
| Field | Type | Required | Default | Deskripsi |
|-------|------|----------|---------|-----------|
| name | string | ✅ Yes | - | Nama API key |
| user_id | string | ❌ No | `""` | ID pengguna |
| rate_limit | integer | ❌ No | `100` | Maksimal requests per window |
| rate_window | integer | ❌ No | `3600` | Window time dalam detik |

**Success Response** (201):
```json
{
  "success": true,
  "data": {
    "api_key": "zendgo_cc49c7c58142a7d5841aea1173e8a6a3480a6742f112ea4b87130c2fb726ea07",
    "name": "Production API Key",
    "user_id": "user_123",
    "rate_limit": 100,
    "rate_window": 3600,
    "is_active": true,
    "created_at": "2026-03-14T03:25:47Z"
  },
  "message": "API key created successfully"
}
```

**Error Response** (500):
```json
{
  "success": false,
  "error": "Failed to create API key",
  "message": "Database error details"
}
```

---

### GET /api/keys

List semua API keys (dengan filter opsional).

**Authentication**: ❌ Tidak diperlukan

**Query Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| user_id | string | ❌ No | Filter berdasarkan user ID |

**Example**:
```
GET /api/keys?user_id=user_123
```

**Success Response** (200):
```json
{
  "success": true,
  "data": [
    {
      "key": "zendgo_xxxxx...",
      "name": "Production API Key",
      "user_id": "user_123",
      "rate_limit": 100,
      "rate_window": 3600,
      "is_active": true,
      "created_at": "2026-03-14T03:25:47Z",
      "updated_at": "2026-03-14T03:25:47Z"
    }
  ],
  "count": 1
}
```

---

### GET /api/keys/:key

Get detail API key.

**Authentication**: ❌ Tidak diperlukan

**Path Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| key | string | ✅ Yes | API key value |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "key": "zendgo_xxxxx...",
    "name": "Production API Key",
    "user_id": "user_123",
    "rate_limit": 100,
    "rate_window": 3600,
    "is_active": true,
    "created_at": "2026-03-14T03:25:47Z",
    "updated_at": "2026-03-14T03:25:47Z"
  }
}
```

**Error Response** (404):
```json
{
  "success": false,
  "error": "API key not found"
}
```

---

### PUT /api/keys/:key

Update API key.

**Authentication**: ❌ Tidak diperlukan

**Path Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| key | string | ✅ Yes | API key value |

**Request Body**:
```json
{
  "name": "Updated API Key Name",
  "rate_limit": 200,
  "rate_window": 7200
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| name | string | ❌ No | Nama baru API key |
| rate_limit | integer | ❌ No | Rate limit baru |
| rate_window | integer | ❌ No | Rate window baru (detik) |

**Success Response** (200):
```json
{
  "success": true,
  "message": "API key updated successfully"
}
```

**Error Response** (500):
```json
{
  "success": false,
  "error": "Failed to update API key",
  "message": "Error details"
}
```

---

### DELETE /api/keys/:key

Revoke (nonaktifkan) API key.

**Authentication**: ❌ Tidak diperlukan

**Path Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| key | string | ✅ Yes | API key value |

**Success Response** (200):
```json
{
  "success": true,
  "message": "API key revoked successfully"
}
```

---

### DELETE /api/keys/:key/permanent

Delete API key secara permanen.

**Authentication**: ❌ Tidak diperlukan

**Path Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| key | string | ✅ Yes | API key value |

**Success Response** (200):
```json
{
  "success": true,
  "message": "API key deleted successfully"
}
```

---

## 📱 Session Management

### POST /api/sessions

Membuat session WhatsApp baru.

**Authentication**: ✅ Required

**Request Body**:
```json
{
  "phone_number": "6281234567890"
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| phone_number | string | ✅ Yes | Nomor telepon dengan kode negara (tanpa +, -, (), spasi) |

**Phone Number Format**:
| Format | Status |
|--------|--------|
| `6281234567890` | ✅ Benar |
| `12025551234` | ✅ Benar (USA) |
| `+6281234567890` | ❌ Salah (ada +) |
| `081234567890` | ❌ Salah (tanpa kode negara) |
| `+62 (812) 3456-7890` | ❌ Salah (ada spasi/karakter) |

**Success Response** (201):
```json
{
  "success": true,
  "data": {
    "id": 1,
    "session_id": "6281234567890_1773456789",
    "phone_number": "6281234567890",
    "status": "pending",
    "created_at": "2026-03-14T03:00:00Z"
  },
  "message": "Session created successfully. Use the session_id to generate pairing code."
}
```

**Error Response** (400):
```json
{
  "success": false,
  "error": "Invalid request",
  "message": "Key: 'CreateSessionRequest.PhoneNumber' Error:Field validation for 'PhoneNumber' failed on the 'required' tag"
}
```

**Error Response** (500):
```json
{
  "success": false,
  "error": "Failed to create session",
  "message": "invalid phone number format"
}
```

---

### GET /api/sessions

List semua sessions untuk API key saat ini.

**Authentication**: ✅ Required

**Success Response** (200):
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "api_key": "zendgo_xxxxx...",
      "phone_number": "6281234567890",
      "session_id": "6281234567890_1773456789",
      "status": "paired",
      "pairing_code": "ABCD-1234",
      "pairing_code_exp": "2026-03-14T03:30:00Z",
      "device_name": "",
      "device_manufacturer": "",
      "device_model": "",
      "platform_type": "",
      "created_at": "2026-03-14T03:00:00Z",
      "updated_at": "2026-03-14T03:10:00Z",
      "last_active_at": "2026-03-14T03:10:00Z"
    }
  ],
  "count": 1
}
```

---

### GET /api/sessions/:session_id

Get detail session.

**Authentication**: ✅ Required

**Path Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "id": 1,
    "session_id": "6281234567890_1773456789",
    "phone_number": "6281234567890",
    "status": "paired",
    "is_connected": true,
    "device_name": "Chrome (Linux)",
    "device_manufacturer": "",
    "device_model": "",
    "platform_type": "chrome",
    "created_at": "2026-03-14T03:00:00Z",
    "last_active_at": "2026-03-14T03:10:00Z"
  }
}
```

**Error Response** (404):
```json
{
  "success": false,
  "error": "Session not found"
}
```

---

### GET /api/sessions/:session_id/status

Get connection status session.

**Authentication**: ✅ Required

**Path Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "session_id": "6281234567890_1773456789",
    "is_connected": true,
    "status": "connected",
    "checked_at": "2026-03-14T03:15:00Z"
  }
}
```

---

### POST /api/sessions/:session_id/pair

Generate pairing code untuk session.

**Authentication**: ✅ Required

**Path Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "session_id": "6281234567890_1773456789",
    "pairing_code": "ABCD-1234",
    "expires_in": 900
  },
  "message": "Pairing code generated successfully. Enter this code on WhatsApp Web to connect.",
  "instructions": [
    "Open WhatsApp Web on your phone",
    "Go to Settings > Linked Devices",
    "Tap 'Link a Device'",
    "Enter the pairing code when prompted"
  ]
}
```

**Response Fields**:
| Field | Type | Deskripsi |
|-------|------|-----------|
| session_id | string | Session ID |
| pairing_code | string | Kode pairing (8 karakter, format: XXXX-XXXX) |
| expires_in | integer | Waktu kadaluarsa dalam detik (900 = 15 menit) |

**Error Response** (500):
```json
{
  "success": false,
  "error": "Failed to generate pairing code",
  "message": "session not found: record not found"
}
```

---

### POST /api/sessions/:session_id/disconnect

Disconnect session (session tetap tersimpan).

**Authentication**: ✅ Required

**Path Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |

**Success Response** (200):
```json
{
  "success": true,
  "message": "Session disconnected successfully"
}
```

---

### DELETE /api/sessions/:session_id

Delete session secara permanen.

**Authentication**: ✅ Required

**Path Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |

**Success Response** (200):
```json
{
  "success": true,
  "message": "Session deleted successfully"
}
```

---

## 💬 Send Messages

### POST /api/messages/text

Mengirim pesan teks.

**Authentication**: ✅ Required

**Request Body**:
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "message": "Hello from ZendGo!"
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID yang aktif |
| recipient | string | ✅ Yes | Nomor penerima (dengan kode negara) |
| message | string | ✅ Yes | Isi pesan teks |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "text"
  },
  "message": "Message sent successfully"
}
```

**Error Response** (500):
```json
{
  "success": false,
  "error": "Failed to send message",
  "message": "session is not paired"
}
```

---

### POST /api/messages/image

Mengirim pesan gambar.

**Authentication**: ✅ Required

**Request Body**:
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "image_url": "https://example.com/image.jpg",
  "caption": "Check this image!"
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |
| recipient | string | ✅ Yes | Nomor penerima |
| image_url | string | ✅ Yes | URL gambar (harus publicly accessible) |
| caption | string | ❌ No | Caption gambar |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "image",
    "caption": "Check this image!"
  },
  "message": "Image sent successfully"
}
```

**Error Response** (500):
```json
{
  "success": false,
  "error": "Failed to send image",
  "message": "failed to download image: failed to download: Get \"https://example.com/image.jpg\": dial tcp: lookup example.com: no such host"
}
```

---

### POST /api/messages/video

Mengirim pesan video.

**Authentication**: ✅ Required

**Request Body**:
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "video_url": "https://example.com/video.mp4",
  "caption": "Watch this video!"
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |
| recipient | string | ✅ Yes | Nomor penerima |
| video_url | string | ✅ Yes | URL video (harus publicly accessible) |
| caption | string | ❌ No | Caption video |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "video",
    "caption": "Watch this video!"
  },
  "message": "Video sent successfully"
}
```

---

### POST /api/messages/document

Mengirim pesan dokumen.

**Authentication**: ✅ Required

**Request Body**:
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "document_url": "https://example.com/document.pdf",
  "caption": "Here's the document",
  "file_name": "document.pdf"
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |
| recipient | string | ✅ Yes | Nomor penerima |
| document_url | string | ✅ Yes | URL dokumen |
| caption | string | ❌ No | Caption dokumen |
| file_name | string | ✅ Yes | Nama file yang akan ditampilkan |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "document",
    "file_name": "document.pdf",
    "caption": "Here's the document"
  },
  "message": "Document sent successfully"
}
```

---

### POST /api/messages/audio

Mengirim pesan audio.

**Authentication**: ✅ Required

**Request Body**:
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "audio_url": "https://example.com/audio.mp3",
  "caption": "Listen to this!"
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |
| recipient | string | ✅ Yes | Nomor penerima |
| audio_url | string | ✅ Yes | URL audio |
| caption | string | ❌ No | Caption audio (opsional) |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "audio"
  },
  "message": "Audio sent successfully"
}
```

---

### POST /api/messages/location

Mengirim pesan lokasi.

**Authentication**: ✅ Required

**Request Body**:
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "latitude": -6.2088,
  "longitude": 106.8456,
  "name": "Jakarta",
  "address": "Jakarta, Indonesia"
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |
| recipient | string | ✅ Yes | Nomor penerima |
| latitude | number | ✅ Yes | Garis lintang (-90 to 90) |
| longitude | number | ✅ Yes | Garis bujur (-180 to 180) |
| name | string | ❌ No | Nama lokasi |
| address | string | ❌ No | Alamat lengkap |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "location",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "name": "Jakarta",
    "address": "Jakarta, Indonesia"
  },
  "message": "Location sent successfully"
}
```

---

### POST /api/messages/contact

Mengirim pesan kontak (VCard).

**Authentication**: ✅ Required

**Request Body**:
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "display_name": "John Doe",
  "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:John Doe\nTEL;TYPE=CELL:+6281234567890\nEND:VCARD"
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |
| recipient | string | ✅ Yes | Nomor penerima |
| display_name | string | ✅ Yes | Nama kontak yang ditampilkan |
| vcard | string | ✅ Yes | VCard format (RFC 6350) |

**VCard Example**:
```
BEGIN:VCARD
VERSION:3.0
FN:John Doe
TEL;TYPE=CELL:+6281234567890
EMAIL:john@example.com
ORG:Company Name
TITLE:Manager
END:VCARD
```

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "contact",
    "display_name": "John Doe"
  },
  "message": "Contact sent successfully"
}
```

---

### POST /api/messages/cta-button

Mengirim pesan dengan tombol CTA (Call-to-Action).

**Authentication**: ✅ Required

**Request Body**:
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "message": "Silakan pilih tombol di bawah:",
  "footer": "Terima kasih",
  "title": "Menu Layanan",
  "buttons": [
    {
      "id": "btn_1",
      "text": "Visit Website",
      "type": "cta_url",
      "url": "https://zendgo.web.id"
    },
    {
      "id": "btn_2",
      "text": "Call Us",
      "type": "call",
      "phone": "+6281234567890"
    },
    {
      "id": "btn_3",
      "text": "Copy Code",
      "type": "copy_code",
      "payload": "PROMO2026"
    }
  ]
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |
| recipient | string | ✅ Yes | Nomor penerima |
| message | string | ✅ Yes | Isi pesan utama |
| footer | string | ❌ No | Footer pesan |
| title | string | ❌ No | Judul pesan |
| buttons | array | ✅ Yes | Array tombol (1-3 tombol) |

**Button Object**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| id | string | ✅ Yes | Unique ID tombol |
| text | string | ✅ Yes | Teks tombol |
| type | string | ✅ Yes | Tipe tombol: `cta_url`, `quick_reply`, `call`, `copy_code` |
| url | string | ❌ No | URL (untuk type: cta_url) |
| phone | string | ❌ No | Nomor telepon (untuk type: call) |
| payload | string | ❌ No | Payload (untuk type: quick_reply, copy_code) |

**Button Types**:
| Type | Deskripsi | Required Fields |
|------|-----------|-----------------|
| `cta_url` | Tombol yang membuka URL | `url` |
| `quick_reply` | Tombol quick reply | `payload` |
| `call` | Tombol untuk menelpon | `phone` |
| `copy_code` | Tombol untuk copy kode | `payload` |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "cta_button",
    "buttons": 3
  },
  "message": "CTA button message sent successfully"
}
```

**Error Response** (400):
```json
{
  "success": false,
  "error": "Invalid button count",
  "message": "Buttons must be between 1 and 3"
}
```

---

### POST /api/messages/list

Mengirim pesan list menu interaktif.

**Authentication**: ✅ Required

**Request Body**:
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "title": "Menu Restoran",
  "footer": "Selamat menikmati!",
  "button_text": "Lihat Menu",
  "sections": [
    {
      "title": "Makanan Utama",
      "rows": [
        {
          "id": "nasi_goreng",
          "title": "Nasi Goreng",
          "description": "Nasi goreng spesial dengan telur"
        },
        {
          "id": "mie_goreng",
          "title": "Mie Goreng",
          "description": "Mie goreng dengan sayuran"
        }
      ]
    },
    {
      "title": "Minuman",
      "rows": [
        {
          "id": "es_teh",
          "title": "Es Teh Manis",
          "description": "Teh manis dingin"
        },
        {
          "id": "es_jeruk",
          "title": "Es Jeruk",
          "description": "Jeruk peras dingin"
        }
      ]
    }
  ]
}
```

**Request Fields**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| session_id | string | ✅ Yes | Session ID |
| recipient | string | ✅ Yes | Nomor penerima |
| title | string | ✅ Yes | Judul list |
| footer | string | ❌ No | Footer pesan |
| button_text | string | ✅ Yes | Teks tombol pembuka list |
| sections | array | ✅ Yes | Array sections (minimal 1) |

**Section Object**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| title | string | ❌ No | Judul section |
| rows | array | ✅ Yes | Array rows (minimal 1) |

**Row Object**:
| Field | Type | Required | Deskripsi |
|-------|------|----------|-----------|
| id | string | ✅ Yes | Unique ID row |
| title | string | ✅ Yes | Judul row |
| description | string | ❌ No | Deskripsi row |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "list",
    "sections": 2
  },
  "message": "List message sent successfully"
}
```

**Error Response** (400):
```json
{
  "success": false,
  "error": "Invalid request",
  "message": "Key: 'ListMessageRequest.Sections' Error:Field validation for 'Sections' failed on the 'min' tag"
}
```

---

## 📊 Message History

### GET /api/messages/history

Get message logs dengan filters dan pagination.

**Authentication**: ✅ Required

**Query Parameters**:
| Parameter | Type | Required | Default | Deskripsi |
|-----------|------|----------|---------|-----------|
| session_id | string | ❌ No | - | Filter berdasarkan session ID |
| recipient | string | ❌ No | - | Filter berdasarkan penerima (supports partial match) |
| message_type | string | ❌ No | - | Filter berdasarkan tipe pesan |
| status | string | ❌ No | - | Filter berdasarkan status |
| limit | integer | ❌ No | `50` | Jumlah maksimal data (max: 100) |
| offset | integer | ❌ No | `0` | Offset untuk pagination |

**Valid Message Types**:
- `text`
- `image`
- `video`
- `document`
- `audio`
- `location`
- `contact`
- `cta_button`
- `list`

**Valid Statuses**:
- `sent`
- `delivered`
- `read`
- `failed`

**Example Request**:
```
GET /api/messages/history?session_id=6281234567890_1773456789&limit=20&offset=0
```

**Success Response** (200):
```json
{
  "success": true,
  "data": [
    {
      "id": 16,
      "api_key": "zendgo_xxxxx...",
      "session_id": "6281234567890_1773456789",
      "recipient": "6289876543210",
      "message_type": "text",
      "content": "Hello from ZendGo!",
      "message_id": "3EB0XXXXXXXXXXXX",
      "status": "sent",
      "error": "",
      "footer": "Powered by zendgo.web.id",
      "metadata": {
        "footer": "Powered by zendgo.web.id",
        "character_count": 20
      },
      "retry_count": 0,
      "created_at": "2026-03-14T03:51:06Z",
      "delivered_at": null,
      "read_at": null
    }
  ],
  "count": 1,
  "pagination": {
    "limit": 20,
    "offset": 0,
    "total": 16
  }
}
```

**Response Fields**:
| Field | Type | Deskripsi |
|-------|------|-----------|
| id | integer | ID unik message log |
| api_key | string | API key yang mengirim |
| session_id | string | Session ID yang digunakan |
| recipient | string | Nomor penerima |
| message_type | string | Tipe pesan |
| content | string | Isi pesan atau media URL |
| message_id | string | WhatsApp message ID |
| status | string | Status pengiriman |
| error | string | Error message jika failed |
| footer | string | Footer yang ditambahkan |
| metadata | object | Additional metadata (JSON) |
| retry_count | integer | Jumlah retry pengiriman |
| created_at | timestamp | Waktu pesan dikirim |
| delivered_at | timestamp | Waktu delivered (optional) |
| read_at | timestamp | Waktu dibaca (optional) |

---

### GET /api/messages/history/:id

Get detail message log berdasarkan ID.

**Authentication**: ✅ Required

**Path Parameters**:
| Parameter | Type | Required | Deskripsi |
|-----------|------|----------|-----------|
| id | integer | ✅ Yes | Message log ID |

**Success Response** (200):
```json
{
  "success": true,
  "data": {
    "id": 16,
    "api_key": "zendgo_xxxxx...",
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "message_type": "text",
    "content": "Hello from ZendGo!",
    "message_id": "3EB0XXXXXXXXXXXX",
    "status": "sent",
    "error": "",
    "footer": "Powered by zendgo.web.id",
    "metadata": {
      "footer": "Powered by zendgo.web.id",
      "character_count": 20
    },
    "retry_count": 0,
    "created_at": "2026-03-14T03:51:06Z",
    "delivered_at": "2026-03-14T03:51:10Z",
    "read_at": "2026-03-14T03:51:15Z"
  }
}
```

**Error Response** (404):
```json
{
  "success": false,
  "error": "Message log not found"
}
```

---

## 📊 Response Codes

### HTTP Status Codes

| Code | Deskripsi |
|------|-----------|
| 200 | OK - Request berhasil |
| 201 | Created - Resource berhasil dibuat |
| 400 | Bad Request - Request tidak valid |
| 401 | Unauthorized - API key tidak valid |
| 404 | Not Found - Resource tidak ditemukan |
| 429 | Too Many Requests - Rate limit exceeded |
| 500 | Internal Server Error - Server error |

### Error Response Format

```json
{
  "success": false,
  "error": "Error type",
  "message": "Detailed error description"
}
```

### Common Error Messages

| Error | Message | Solusi |
|-------|---------|--------|
| `Invalid API key` | The provided API key is not valid or has been revoked | Periksa API key atau buat baru |
| `Rate limit exceeded` | You have exceeded your rate limit | Tunggu hingga limit reset atau upgrade limit |
| `Session not found` | Session ID tidak ditemukan | Periksa session_id atau buat session baru |
| `Session is not paired` | Session belum dipairing | Lakukan pairing dengan pairing code |
| `Invalid phone number format` | Format nomor telepon salah | Gunakan format internasional tanpa + atau spasi |
| `Failed to download media` | Tidak dapat mengunduh media | Periksa URL media harus publicly accessible |

---

## 🔗 Related Documentation

- [Installation Guide](INSTALLATION_GUIDE.md)
- [Configuration Guide](CONFIGURATION_GUIDE.md)
- [cURL Examples](CURL_EXAMPLES.md)
- [SDK Examples](SDK_EXAMPLES.md)
- [Troubleshooting](TROUBLESHOOTING.md)

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
