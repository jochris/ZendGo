# ZendGo WhatsApp Gateway - API Documentation

Dokumentasi lengkap API ZendGo WhatsApp Gateway.

**Base URL:** `http://localhost:3000/api`

---

## Table of Contents

1. [Authentication](#authentication)
2. [API Key Management](#api-key-management)
3. [Session Management](#session-management)
4. [Send Messages](#send-messages)
5. [Message History](#message-history)

---

## Authentication

Semua endpoint kecuali **API Key Management** memerlukan API key.

### Header Required

```
X-API-Key: your_api_key
```

atau

```
Authorization: Bearer your_api_key
```

---

## API Key Management

### 1. Create API Key

Membuat API key baru untuk autentikasi.

**Endpoint:** `POST /api/keys`

**Request Body:**
```json
{
  "name": "My API Key",
  "user_id": "user123",
  "rate_limit": 100,
  "rate_window": 3600
}
```

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| name | string | ✅ Yes | - | Nama API key |
| user_id | string | ❌ No | "" | ID pengguna |
| rate_limit | integer | ❌ No | 100 | Jumlah request maksimal |
| rate_window | integer | ❌ No | 3600 | Waktu window dalam detik |

**Response:**
```json
{
  "success": true,
  "data": {
    "api_key": "zendgo_xxxxx...",
    "name": "My API Key",
    "user_id": "user123",
    "rate_limit": 100,
    "rate_window": 3600,
    "is_active": true,
    "created_at": "2026-03-14T03:00:00Z"
  },
  "message": "API key created successfully"
}
```

**Example Curl:**
```bash
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My API Key",
    "user_id": "user123",
    "rate_limit": 100,
    "rate_window": 3600
  }'
```

**Response Example:**
```json
{
  "success": true,
  "data": {
    "api_key": "zendgo_cc49c7c58142a7d5841aea1173e8a6a3480a6742f112ea4b87130c2fb726ea07",
    "name": "My API Key",
    "user_id": "user123",
    "rate_limit": 100,
    "rate_window": 3600,
    "is_active": true,
    "created_at": "2026-03-14T03:25:47Z"
  },
  "message": "API key created successfully"
}
```

---

### 2. List API Keys

Melihat semua API key yang terdaftar.

**Endpoint:** `GET /api/keys?user_id=xxx`

**Query Parameters:**
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| user_id | string | ❌ No | Filter berdasarkan user ID |

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "key": "zendgo_xxxxx...",
      "name": "My API Key",
      "user_id": "user123",
      "rate_limit": 100,
      "rate_window": 3600,
      "is_active": true,
      "created_at": "2026-03-14T03:00:00Z"
    }
  ],
  "count": 1
}
```

---

### 3. Get API Key Details

Melihat detail API key.

**Endpoint:** `GET /api/keys/:key`

**Response:**
```json
{
  "success": true,
  "data": {
    "key": "zendgo_xxxxx...",
    "name": "My API Key",
    "user_id": "user123",
    "rate_limit": 100,
    "rate_window": 3600,
    "is_active": true,
    "created_at": "2026-03-14T03:00:00Z"
  }
}
```

---

### 4. Revoke API Key

Menonaktifkan API key (tidak menghapus).

**Endpoint:** `DELETE /api/keys/:key`

**Response:**
```json
{
  "success": true,
  "message": "API key revoked successfully"
}
```

---

### 5. Update API Key

Update konfigurasi API key.

**Endpoint:** `PUT /api/keys/:key`

**Request Body:**
```json
{
  "name": "Updated Name",
  "rate_limit": 200,
  "rate_window": 7200
}
```

**Response:**
```json
{
  "success": true,
  "message": "API key updated successfully"
}
```

---

### 6. Delete API Key (Permanent)

Menghapus API key secara permanen.

**Endpoint:** `DELETE /api/keys/:key/permanent`

**Response:**
```json
{
  "success": true,
  "message": "API key deleted successfully"
}
```

---

## Session Management

### 1. Create Session

Membuat session WhatsApp baru.

**Endpoint:** `POST /api/sessions`

**Headers:**
```
X-API-Key: your_api_key
Content-Type: application/json
```

**Request Body:**
```json
{
  "phone_number": "6281234567890"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| phone_number | string | ✅ Yes | Nomor telepon dengan kode negara (tanpa +, -, (), atau spasi) |

**Response:**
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

---

### 2. Generate Pairing Code

Membuat kode pairing untuk menghubungkan WhatsApp.

**Endpoint:** `POST /api/sessions/:session_id/pair`

**Headers:**
```
X-API-Key: your_api_key
```

**Response:**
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

| Field | Type | Description |
|-------|------|-------------|
| session_id | string | ID session |
| pairing_code | string | Kode pairing (8 karakter, format: XXXX-XXXX) |
| expires_in | integer | Waktu kadaluarsa dalam detik (900 = 15 menit) |

---

### 3. Get Session Details

Melihat detail session.

**Endpoint:** `GET /api/sessions/:session_id`

**Headers:**
```
X-API-Key: your_api_key
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "session_id": "6281234567890_1773456789",
    "phone_number": "6281234567890",
    "status": "paired",
    "is_connected": true,
    "device_name": "",
    "device_manufacturer": "",
    "device_model": "",
    "platform_type": "",
    "created_at": "2026-03-14T03:00:00Z",
    "last_active_at": "2026-03-14T03:10:00Z"
  }
}
```

---

### 4. Get Session Status

Cek status koneksi session.

**Endpoint:** `GET /api/sessions/:session_id/status`

**Headers:**
```
X-API-Key: your_api_key
```

**Response:**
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

### 5. List Sessions

Melihat semua session untuk API key saat ini.

**Endpoint:** `GET /api/sessions`

**Headers:**
```
X-API-Key: your_api_key
```

**Response:**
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
      "created_at": "2026-03-14T03:00:00Z",
      "updated_at": "2026-03-14T03:10:00Z",
      "last_active_at": "2026-03-14T03:10:00Z"
    }
  ],
  "count": 1
}
```

---

### 6. Disconnect Session

Memutuskan koneksi session (session tetap tersimpan).

**Endpoint:** `POST /api/sessions/:session_id/disconnect`

**Headers:**
```
X-API-Key: your_api_key
```

**Response:**
```json
{
  "success": true,
  "message": "Session disconnected successfully"
}
```

---

### 7. Delete Session

Menghapus session secara permanen.

**Endpoint:** `DELETE /api/sessions/:session_id`

**Headers:**
```
X-API-Key: your_api_key
```

**Response:**
```json
{
  "success": true,
  "message": "Session deleted successfully"
}
```

---

## Send Messages

Semua endpoint send message memerlukan:
- Header: `X-API-Key: your_api_key`
- Header: `Content-Type: application/json`

### 1. Send Text Message

**Endpoint:** `POST /api/messages/text`

**Request Body:**
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "message": "Hello from ZendGo!"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| session_id | string | ✅ Yes | ID session yang aktif |
| recipient | string | ✅ Yes | Nomor penerima (dengan kode negara) |
| message | string | ✅ Yes | Isi pesan teks |

**Response:**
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

---

### 2. Send Image Message

**Endpoint:** `POST /api/messages/image`

**Request Body:**
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "image_url": "https://example.com/image.jpg",
  "caption": "Check this image!"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| session_id | string | ✅ Yes | ID session |
| recipient | string | ✅ Yes | Nomor penerima |
| image_url | string | ✅ Yes | URL gambar |
| caption | string | ❌ No | Caption gambar |

**Response:**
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

---

### 3. Send Video Message

**Endpoint:** `POST /api/messages/video`

**Request Body:**
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "video_url": "https://example.com/video.mp4",
  "caption": "Watch this video!"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| session_id | string | ✅ Yes | ID session |
| recipient | string | ✅ Yes | Nomor penerima |
| video_url | string | ✅ Yes | URL video |
| caption | string | ❌ No | Caption video |

---

### 4. Send Document Message

**Endpoint:** `POST /api/messages/document`

**Request Body:**
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "document_url": "https://example.com/document.pdf",
  "caption": "Here's the document",
  "file_name": "document.pdf"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| session_id | string | ✅ Yes | ID session |
| recipient | string | ✅ Yes | Nomor penerima |
| document_url | string | ✅ Yes | URL dokumen |
| caption | string | ❌ No | Caption dokumen |
| file_name | string | ✅ Yes | Nama file |

---

### 5. Send Audio Message

**Endpoint:** `POST /api/messages/audio`

**Request Body:**
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "audio_url": "https://example.com/audio.mp3",
  "caption": "Listen to this!"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| session_id | string | ✅ Yes | ID session |
| recipient | string | ✅ Yes | Nomor penerima |
| audio_url | string | ✅ Yes | URL audio |
| caption | string | ❌ No | Caption audio |

---

### 6. Send Location Message

**Endpoint:** `POST /api/messages/location`

**Request Body:**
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

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| session_id | string | ✅ Yes | ID session |
| recipient | string | ✅ Yes | Nomor penerima |
| latitude | number | ✅ Yes | Garis lintang |
| longitude | number | ✅ Yes | Garis bujur |
| name | string | ❌ No | Nama lokasi |
| address | string | ❌ No | Alamat lengkap |

---

### 7. Send Contact Message

**Endpoint:** `POST /api/messages/contact`

**Request Body:**
```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "display_name": "John Doe",
  "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:John Doe\nTEL;TYPE=CELL:+6281234567890\nEND:VCARD"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| session_id | string | ✅ Yes | ID session |
| recipient | string | ✅ Yes | Nomor penerima |
| display_name | string | ✅ Yes | Nama kontak |
| vcard | string | ✅ Yes | VCard format |

---

## Message History

### 1. Get Message History

Melihat riwayat pesan yang dikirim dengan filter dan pagination lengkap.

**Endpoint:** `GET /api/messages/history`

**Headers:**
```
X-API-Key: your_api_key
```

**Query Parameters:**
| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| session_id | string | ❌ No | - | Filter berdasarkan session |
| recipient | string | ❌ No | - | Filter berdasarkan penerima (supports partial match) |
| message_type | string | ❌ No | - | Filter berdasarkan tipe (text, image, video, document, audio, location, contact) |
| status | string | ❌ No | - | Filter berdasarkan status (sent, delivered, read, failed) |
| limit | integer | ❌ No | 50 | Jumlah maksimal data (max: 100) |
| offset | integer | ❌ No | 0 | Offset untuk pagination |

**Example:**
```
GET /api/messages/history?session_id=6281234567890_1773456789&limit=20&offset=0
GET /api/messages/history?recipient=628954&message_type=text&status=sent
```

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": 16,
      "api_key": "zendgo_xxxxx...",
      "session_id": "6289526974458_1773459297",
      "recipient": "62895416602000",
      "message_type": "text",
      "content": "Test message with history",
      "message_id": "3EB0XXXXXXXXXXXX",
      "status": "sent",
      "error": "",
      "retry_count": 0,
      "created_at": "2026-03-14T03:51:06Z"
    }
  ],
  "count": 3,
  "pagination": {
    "limit": 3,
    "offset": 0,
    "total": 16
  }
}
```

---

### 2. Get Message Detail

Melihat detail lengkap pesan berdasarkan ID.

**Endpoint:** `GET /api/messages/history/:id`

**Headers:**
```
X-API-Key: your_api_key
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": 16,
    "api_key": "zendgo_xxxxx...",
    "session_id": "6289526974458_1773459297",
    "recipient": "62895416602000",
    "message_type": "text",
    "content": "Test message with history",
    "message_id": "3EB0XXXXXXXXXXXX",
    "status": "sent",
    "error": "",
    "footer": "Powered by zendgo.web.id",
    "metadata": {
      "footer": "Powered by zendgo.web.id",
      "character_count": 25
    },
    "retry_count": 0,
    "created_at": "2026-03-14T03:51:06Z",
    "delivered_at": "2026-03-14T03:51:10Z",
    "read_at": "2026-03-14T03:51:15Z"
  }
}
```

**Field Descriptions:**
| Field | Type | Description |
|-------|------|-------------|
| id | integer | ID unik message log |
| api_key | string | API key yang mengirim |
| session_id | string | Session ID yang digunakan |
| recipient | string | Nomor penerima |
| message_type | string | Tipe pesan (text, image, video, dll) |
| content | string | Isi pesan/media URL |
| message_id | string | WhatsApp message ID |
| status | string | Status (sent, delivered, read, failed) |
| error | string | Error message jika failed |
| footer | string | Footer yang ditambahkan |
| metadata | object | Additional metadata (JSON) |
| retry_count | integer | Jumlah retry pengiriman |
| created_at | timestamp | Waktu pesan dikirim |
| delivered_at | timestamp | Waktu pesan delivered (optional) |
| read_at | timestamp | Waktu pesan dibaca (optional) |

---

## Error Responses

Semua error response mengikuti format:

```json
{
  "success": false,
  "error": "Error type",
  "message": "Detailed error description"
}
```

### Common Error Codes

| HTTP Code | Error | Description |
|-----------|-------|-------------|
| 400 | Bad Request | Request tidak valid |
| 401 | Unauthorized | API key tidak valid atau tidak disertakan |
| 404 | Not Found | Resource tidak ditemukan |
| 429 | Too Many Requests | Rate limit exceeded |
| 500 | Internal Server Error | Error pada server |

### Example Error Response

```json
{
  "success": false,
  "error": "Invalid API key",
  "message": "The provided API key is not valid or has been revoked"
}
```

---

## Rate Limiting

Setiap API key memiliki rate limit untuk mencegah abuse.

**Default:** 100 requests per 3600 detik (1 jam)

### Rate Limit Headers

Response akan menyertakan header:

```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1773460000
```

| Header | Description |
|--------|-------------|
| X-RateLimit-Limit | Maksimal request per window |
| X-RateLimit-Remaining | Sisa request yang tersedia |
| X-RateLimit-Reset | Unix timestamp ketika limit di-reset |

### Rate Limit Exceeded Response

```json
{
  "success": false,
  "error": "Rate limit exceeded",
  "message": "You have exceeded your rate limit. Please try again later.",
  "retry_after": 3600
}
```

---

## Footer Format

Semua pesan otomatis menyertakan footer:

```
└─ Powered by zendgo.web.id
```

Footer ditambahkan 3 baris di bawah konten pesan utama.

---

## Phone Number Format

Nomor telepon harus dalam format internasional:

- ✅ `6281234567890` (Indonesia)
- ✅ `12025551234` (USA)
- ❌ `+6281234567890` (tanpa +)
- ❌ `081234567890` (harus dengan kode negara)
- ❌ `+62 (812) 3456-7890` (tanpa spasi atau karakter khusus)

---

## Support

Untuk bantuan lebih lanjut, silakan hubungi tim support ZendGo.

**Website:** [zendgo.web.id](https://zendgo.web.id)

---

*Last Updated: March 14, 2026*
