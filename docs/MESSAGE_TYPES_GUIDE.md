# 💬 Message Types Guide

Panduan lengkap semua tipe pesan yang didukung ZendGo WhatsApp Gateway.

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

## 📋 Table of Contents

1. [Overview](#overview)
2. [Text Messages](#text-messages)
3. [Image Messages](#image-messages)
4. [Video Messages](#video-messages)
5. [Document Messages](#document-messages)
6. [Audio Messages](#audio-messages)
7. [Location Messages](#location-messages)
8. [Contact Messages](#contact-messages)
9. [CTA Button Messages](#cta-button-messages)
10. [List Messages](#list-messages)
11. [Message Footer](#message-footer)
12. [Best Practices](#best-practices)

---

## Overview

### Supported Message Types

| Type | Endpoint | Media Required | Max Size | Description |
|------|----------|----------------|----------|-------------|
| 📝 **Text** | `/text` | No | 4096 chars | Plain text message |
| 🖼️ **Image** | `/image` | Yes | 20 MB | Image with caption |
| 🎬 **Video** | `/video` | Yes | 20 MB | Video with caption |
| 📄 **Document** | `/document` | Yes | 100 MB | Any file type |
| 🎵 **Audio** | `/audio` | Yes | 20 MB | Audio message |
| 📍 **Location** | `/location` | No | - | GPS coordinates |
| 👤 **Contact** | `/contact` | No | - | VCard contact |
| 🔘 **CTA Button** | `/cta-button` | No | - | Interactive buttons |
| 📋 **List** | `/list` | No | - | Interactive list menu |

### Common Request Fields

All message endpoints share these common fields:

```json
{
  "session_id": "session_id_here",
  "recipient": "6281234567890"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `session_id` | string | ✅ Yes | Active session ID |
| `recipient` | string | ✅ Yes | Recipient phone number |

---

## Text Messages

### Overview

Send plain text messages with automatic formatting and footer.

### Endpoint

```
POST /api/messages/text
```

### Request

```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "message": "Hello from ZendGo!"
}
```

### Request Fields

| Field | Type | Required | Max Length | Description |
|-------|------|----------|------------|-------------|
| `session_id` | string | ✅ Yes | - | Session ID |
| `recipient` | string | ✅ Yes | - | Phone number |
| `message` | string | ✅ Yes | 4096 | Message text |

### Example

```bash
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "message": "Hello from ZendGo!"
  }'
```

### Response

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

### Text Formatting

WhatsApp supports basic text formatting:

```
*Bold text*
_Italic text_
~Strikethrough~
```

Example:
```json
{
  "message": "*Important Notice*\n\nPlease read the _instructions_ carefully.\n\n~Old price~ New price: $99"
}
```

Renders as:
```
Important Notice

Please read the instructions carefully.

Old price New price: $99
```

### Use Cases

1. **Order Confirmation**
```json
{
  "message": "*Order Confirmed!* 🎉\n\nOrder ID: #ORD123456\nTotal: Rp 250.000\n\nThank you for your purchase!"
}
```

2. **Appointment Reminder**
```json
{
  "message": "*Appointment Reminder*\n\nDate: Tomorrow, 2 PM\nDoctor: Dr. Smith\nLocation: Clinic A\n\nSee you there!"
}
```

3. **OTP Verification**
```json
{
  "message": "*Verification Code*\n\nYour OTP: *123456*\n\nValid for 5 minutes. Do not share this code."
}
```

---

## Image Messages

### Overview

Send images with custom captions from URLs.

### Endpoint

```
POST /api/messages/image
```

### Request

```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "image_url": "https://example.com/image.jpg",
  "caption": "Check out this product!"
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `session_id` | string | ✅ Yes | Session ID |
| `recipient` | string | ✅ Yes | Phone number |
| `image_url` | string | ✅ Yes | Public image URL |
| `caption` | string | ❌ No | Image caption |

### Supported Formats

| Format | Extension | Max Size |
|--------|-----------|----------|
| JPEG | .jpg, .jpeg | 20 MB |
| PNG | .png | 20 MB |
| GIF | .gif | 20 MB |
| WebP | .webp | 20 MB |

### Example

```bash
curl -X POST http://localhost:3000/api/messages/image \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "image_url": "https://example.com/products/shoe.jpg",
    "caption": "*New Arrival!* 👟\n\nPremium Running Shoes\nPrice: Rp 599.000\n\nOrder now!"
  }'
```

### Response

```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "image",
    "caption": "Check out this product!"
  },
  "message": "Image sent successfully"
}
```

### Best Practices

1. **Use CDN for Images**
```
✅ https://cdn.example.com/image.jpg
❌ http://localhost:3000/image.jpg
```

2. **Optimize Image Size**
```
Recommended: < 500 KB
Maximum: 20 MB
```

3. **Use Descriptive Captions**
```json
{
  "caption": "*Product Name*\nPrice: Rp 99.000\nStock: Available\n\nOrder: bit.ly/order-now"
}
```

---

## Video Messages

### Overview

Send videos with custom captions from URLs.

### Endpoint

```
POST /api/messages/video
```

### Request

```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "video_url": "https://example.com/video.mp4",
  "caption": "Watch our latest tutorial!"
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `session_id` | string | ✅ Yes | Session ID |
| `recipient` | string | ✅ Yes | Phone number |
| `video_url` | string | ✅ Yes | Public video URL |
| `caption` | string | ❌ No | Video caption |

### Supported Formats

| Format | Extension | Max Size | Max Duration |
|--------|-----------|----------|--------------|
| MP4 | .mp4 | 20 MB | 3 minutes |
| 3GPP | .3gp | 20 MB | 3 minutes |

### Example

```bash
curl -X POST http://localhost:3000/api/messages/video \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "video_url": "https://example.com/tutorials/product-demo.mp4",
    "caption": "*Product Demo* 🎬\n\nSee how our product works in 2 minutes!"
  }'
```

### Response

```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "video",
    "caption": "Watch our latest tutorial!"
  },
  "message": "Video sent successfully"
}
```

---

## Document Messages

### Overview

Send documents (PDF, DOC, XLS, etc.) with custom filenames.

### Endpoint

```
POST /api/messages/document
```

### Request

```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "document_url": "https://example.com/document.pdf",
  "caption": "Here's your invoice",
  "file_name": "invoice_123.pdf"
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `session_id` | string | ✅ Yes | Session ID |
| `recipient` | string | ✅ Yes | Phone number |
| `document_url` | string | ✅ Yes | Public document URL |
| `caption` | string | ❌ No | Document caption |
| `file_name` | string | ✅ Yes | Display filename |

### Supported Formats

Any file type up to 100 MB:
- 📄 PDF (.pdf)
- 📝 Word (.doc, .docx)
- 📊 Excel (.xls, .xlsx)
- 📊 PowerPoint (.ppt, .pptx)
- 📁 ZIP (.zip)
- 📄 TXT (.txt)
- And more...

### Example

```bash
curl -X POST http://localhost:3000/api/messages/document \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "document_url": "https://example.com/invoices/inv_123.pdf",
    "caption": "*Invoice #123*\n\nPlease review and process payment.",
    "file_name": "Invoice_123_March2026.pdf"
  }'
```

### Response

```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "document",
    "file_name": "Invoice_123_March2026.pdf",
    "caption": "Here's your invoice"
  },
  "message": "Document sent successfully"
}
```

### Use Cases

1. **Invoices**
```json
{
  "file_name": "INV-2026-001.pdf",
  "caption": "*Invoice Attached*\n\nAmount: Rp 1.500.000\nDue: March 30, 2026"
}
```

2. **Reports**
```json
{
  "file_name": "Monthly_Report_Feb2026.xlsx",
  "caption": "*Monthly Report*\n\nFebruary 2026 sales report is ready."
}
```

3. **Certificates**
```json
{
  "file_name": "Certificate_Completion.pdf",
  "caption": "*Congratulations!* 🎓\n\nYour certificate is attached."
}
```

---

## Audio Messages

### Overview

Send audio messages (voice notes, music, podcasts).

### Endpoint

```
POST /api/messages/audio
```

### Request

```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "audio_url": "https://example.com/audio.mp3",
  "caption": "Listen to this podcast!"
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `session_id` | string | ✅ Yes | Session ID |
| `recipient` | string | ✅ Yes | Phone number |
| `audio_url` | string | ✅ Yes | Public audio URL |
| `caption` | string | ❌ No | Audio caption |

### Supported Formats

| Format | Extension | Max Size |
|--------|-----------|----------|
| MP3 | .mp3 | 20 MB |
| AAC | .aac | 20 MB |
| M4A | .m4a | 20 MB |
| OGG | .ogg | 20 MB |

### Example

```bash
curl -X POST http://localhost:3000/api/messages/audio \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "audio_url": "https://example.com/podcasts/episode_5.mp3",
    "caption": "*New Podcast Episode!* 🎙️\n\nEpisode 5: Digital Marketing Tips"
  }'
```

### Response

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

## Location Messages

### Overview

Send GPS locations with optional name and address.

### Endpoint

```
POST /api/messages/location
```

### Request

```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "latitude": -6.2088,
  "longitude": 106.8456,
  "name": "Jakarta Office",
  "address": "Jl. Sudirman No. 123, Jakarta"
}
```

### Request Fields

| Field | Type | Required | Range | Description |
|-------|------|----------|-------|-------------|
| `session_id` | string | ✅ Yes | - | Session ID |
| `recipient` | string | ✅ Yes | - | Phone number |
| `latitude` | number | ✅ Yes | -90 to 90 | GPS latitude |
| `longitude` | number | ✅ Yes | -180 to 180 | GPS longitude |
| `name` | string | ❌ No | - | Location name |
| `address` | string | ❌ No | - | Full address |

### Example

```bash
curl -X POST http://localhost:3000/api/messages/location \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "name": "ZendGo Headquarters",
    "address": "Jl. Sudirman No. 123, Jakarta Pusat, DKI Jakarta"
  }'
```

### Response

```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "location",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "name": "Jakarta Office",
    "address": "Jl. Sudirman No. 123, Jakarta"
  },
  "message": "Location sent successfully"
}
```

### Use Cases

1. **Store Locator**
```json
{
  "latitude": -6.1944,
  "longitude": 106.8229,
  "name": "Our Store",
  "address": "Grand Indonesia, Jakarta"
}
```

2. **Event Location**
```json
{
  "latitude": -6.2253,
  "longitude": 106.8014,
  "name": "Conference Venue",
  "address": "JIExpo Kemayoran"
}
```

---

## Contact Messages

### Overview

Send contact cards (VCard format).

### Endpoint

```
POST /api/messages/contact
```

### Request

```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "display_name": "John Doe",
  "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:John Doe\nTEL;TYPE=CELL:+6281234567890\nEND:VCARD"
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `session_id` | string | ✅ Yes | Session ID |
| `recipient` | string | ✅ Yes | Phone number |
| `display_name` | string | ✅ Yes | Contact display name |
| `vcard` | string | ✅ Yes | VCard format string |

### VCard Format

```
BEGIN:VCARD
VERSION:3.0
FN:Full Name
TEL;TYPE=CELL:+6281234567890
EMAIL:email@example.com
ORG:Company Name
TITLE:Job Title
URL:https://website.com
ADR;TYPE=WORK:;;Street;City;State;ZIP;Country
END:VCARD
```

### VCard Fields

| Field | Description |
|-------|-------------|
| `FN` | Full name (required) |
| `TEL` | Phone number |
| `EMAIL` | Email address |
| `ORG` | Organization/Company |
| `TITLE` | Job title |
| `URL` | Website URL |
| `ADR` | Address |

### Example

```bash
curl -X POST http://localhost:3000/api/messages/contact \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "display_name": "Dr. Sarah Smith",
    "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:Dr. Sarah Smith\nTEL;TYPE=CELL:+6281234567890\nEMAIL:sarah@clinic.com\nORG:Healthy Clinic\nTITLE:Chief Doctor\nEND:VCARD"
  }'
```

### Response

```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "contact",
    "display_name": "Dr. Sarah Smith"
  },
  "message": "Contact sent successfully"
}
```

### Use Cases

1. **Business Card**
```json
{
  "display_name": "Sales Team",
  "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:Sales Team\nTEL;TYPE=CELL:+6281234567890\nEMAIL:sales@company.com\nORG:Company Name\nEND:VCARD"
}
```

2. **Support Contact**
```json
{
  "display_name": "Customer Support",
  "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:Customer Support\nTEL;TYPE=WORK:+6281234567890\nEMAIL:support@company.com\nEND:VCARD"
}
```

---

## CTA Button Messages

### Overview

Send interactive messages with Call-to-Action buttons.

### Endpoint

```
POST /api/messages/cta-button
```

### Request

```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "message": "How can we help you?",
  "footer": "Customer Service",
  "title": "Support Menu",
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

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `session_id` | string | ✅ Yes | Session ID |
| `recipient` | string | ✅ Yes | Phone number |
| `message` | string | ✅ Yes | Main message text |
| `footer` | string | ❌ No | Footer text |
| `title` | string | ❌ No | Message title |
| `buttons` | array | ✅ Yes | 1-3 buttons |

### Button Types

| Type | Description | Required Fields |
|------|-------------|-----------------|
| `cta_url` | Opens URL | `url` |
| `quick_reply` | Quick reply button | `payload` |
| `call` | Initiates call | `phone` |
| `copy_code` | Copies code | `payload` |

### Button Object

```json
{
  "id": "unique_button_id",
  "text": "Button Text",
  "type": "cta_url",
  "url": "https://example.com"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | string | ✅ Yes | Unique button ID |
| `text` | string | ✅ Yes | Button text (max 20 chars) |
| `type` | string | ✅ Yes | Button type |
| `url` | string | ❌ No | URL for cta_url |
| `phone` | string | ❌ No | Phone for call |
| `payload` | string | ❌ No | Payload for quick_reply/copy_code |

### Example

```bash
curl -X POST http://localhost:3000/api/messages/cta-button \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "message": "Thank you for your order! What would you like to do next?",
    "footer": "ZendGo Store",
    "title": "Order #12345",
    "buttons": [
      {
        "id": "track_order",
        "text": "Track Order",
        "type": "cta_url",
        "url": "https://zendgo.web.id/track/12345"
      },
      {
        "id": "contact_support",
        "text": "Contact Support",
        "type": "quick_reply",
        "payload": "SUPPORT_12345"
      }
    ]
  }'
```

### Response

```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "cta_button",
    "buttons": 2
  },
  "message": "CTA button message sent successfully"
}
```

### Button Limitations

- **Maximum**: 3 buttons per message
- **Text**: Maximum 20 characters per button
- **URL**: Must be valid HTTP/HTTPS URL
- **Phone**: Must include country code

---

## List Messages

### Overview

Send interactive list menus with sections and rows.

### Endpoint

```
POST /api/messages/list
```

### Request

```json
{
  "session_id": "6281234567890_1773456789",
  "recipient": "6289876543210",
  "title": "Restaurant Menu",
  "footer": "Enjoy your meal!",
  "button_text": "View Menu",
  "sections": [
    {
      "title": "Main Courses",
      "rows": [
        {
          "id": "nasi_goreng",
          "title": "Nasi Goreng",
          "description": "Fried rice with egg and chicken"
        },
        {
          "id": "mie_goreng",
          "title": "Mie Goreng",
          "description": "Fried noodles with vegetables"
        }
      ]
    },
    {
      "title": "Drinks",
      "rows": [
        {
          "id": "es_teh",
          "title": "Ice Tea",
          "description": "Sweet iced tea"
        },
        {
          "id": "es_jeruk",
          "title": "Ice Orange",
          "description": "Fresh orange juice"
        }
      ]
    }
  ]
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `session_id` | string | ✅ Yes | Session ID |
| `recipient` | string | ✅ Yes | Phone number |
| `title` | string | ✅ Yes | List title |
| `footer` | string | ❌ No | Footer text |
| `button_text` | string | ✅ Yes | Button text |
| `sections` | array | ✅ Yes | List sections |

### Section Object

```json
{
  "title": "Section Title",
  "rows": [
    {
      "id": "row_id",
      "title": "Row Title",
      "description": "Row description"
    }
  ]
}
```

### Row Object

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | string | ✅ Yes | Unique row ID |
| `title` | string | ✅ Yes | Row title (max 25 chars) |
| `description` | string | ❌ No | Row description (max 50 chars) |

### Example

```bash
curl -X POST http://localhost:3000/api/messages/list \
  -H "X-API-Key: zendgo_xxxxx..." \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "title": "Customer Service",
    "footer": "We are here to help",
    "button_text": "Select Service",
    "sections": [
      {
        "title": "Support Options",
        "rows": [
          {
            "id": "chat_support",
            "title": "Chat Support",
            "description": "Talk to our team"
          },
          {
            "id": "faq",
            "title": "FAQ",
            "description": "Common questions"
          },
          {
            "id": "callback",
            "title": "Request Callback",
            "description": "We will call you"
          }
        ]
      }
    ]
  }'
```

### Response

```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "list",
    "sections": 1
  },
  "message": "List message sent successfully"
}
```

### List Limitations

- **Sections**: Minimum 1, Maximum 10
- **Rows per Section**: Minimum 1, Maximum 10
- **Total Rows**: Maximum 100
- **Title**: Maximum 25 characters
- **Description**: Maximum 50 characters
- **Button Text**: Maximum 20 characters

---

## Message Footer

### Overview

All messages automatically include a footer:

```
└─ Powered by zendgo.web.id
```

### Footer Format

The footer is added 3 lines below the main message content:

```
[Main Message Content]




└─ Powered by zendgo.web.id
```

### Example Output

**Text Message**:
```
Hello from ZendGo!




└─ Powered by zendgo.web.id
```

**Image Caption**:
```
Check out our new product!




└─ Powered by zendgo.web.id
```

### Footer Customization

Currently, the footer is hardcoded. To customize:

1. **Modify Source Code**
```go
// In services/whatsapp.go
footer := "Powered by yourbrand.com"
```

2. **Environment Variable** (Recommended for future versions)
```bash
MESSAGE_FOOTER=Powered by yourbrand.com
```

---

## Best Practices

### Message Content

1. **Keep Messages Concise**
```
✅ Short and clear
❌ Long paragraphs
```

2. **Use Formatting Sparingly**
```
✅ *Important* text
❌ *Too* *much* *formatting*
```

3. **Include Call-to-Action**
```
✅ "Reply YES to confirm"
❌ No clear action
```

### Media Messages

1. **Optimize File Sizes**
```
Images: < 500 KB
Videos: < 5 MB
Documents: < 10 MB
```

2. **Use CDN for Media**
```
✅ https://cdn.example.com/file.pdf
❌ http://localhost/file.pdf
```

3. **Descriptive Filenames**
```
✅ Invoice_123_March2026.pdf
❌ document1.pdf
```

### Timing

1. **Respect Time Zones**
```
Send during business hours
Avoid late night messages
```

2. **Rate Limiting**
```
Batch large sends
Avoid spam behavior
```

### Testing

1. **Test All Message Types**
```
Send test messages for each type
Verify formatting
Check media rendering
```

2. **Monitor Delivery**
```
Check message status
Track delivery rates
Monitor errors
```

---

## Next Steps

After learning about message types:

1. [API Documentation](API_DOCUMENTATION.md) - Full API reference
2. [cURL Examples](CURL_EXAMPLES.md) - Practical examples
3. [SDK Examples](SDK_EXAMPLES.md) - Code samples

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
