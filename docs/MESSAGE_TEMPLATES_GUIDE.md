# 📝 ZendGo Message Templates Guide

Panduan lengkap untuk menggunakan Message Templates di ZendGo.

---

## 🎯 Apa itu Message Templates?

Message Templates memungkinkan Anda membuat template pesan yang dapat digunakan kembali dengan variable substitution.

### Benefits

- ✅ Reusable templates
- ✅ Consistent messaging
- ✅ Variable substitution ({{variable}})
- ✅ Multi-language support
- ✅ Category-based organization

---

## 📋 Template Categories

| Category | Description | Use Cases |
|----------|-------------|-----------|
| `TRANSACTIONAL` | Transaksional | OTP, order confirmation, payment receipt |
| `MARKETING` | Promotional | Sales, discounts, new products |
| `UTILITY` | Informational | Account updates, notifications, reminders |

---

## 🔧 Creating Templates

### Basic Template

```bash
curl -X POST http://localhost:3000/api/templates \
  -H "X-API-Key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "order_confirmation",
    "category": "TRANSACTIONAL",
    "content": "Hi {{name}}, your order {{order_id}} has been confirmed!",
    "variables": ["name", "order_id"],
    "language": "en"
  }'
```

Response:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "api_key": "zendgo_xxx",
    "name": "order_confirmation",
    "category": "TRANSACTIONAL",
    "content": "Hi {{name}}, your order {{order_id}} has been confirmed!",
    "variables": "[\"name\",\"order_id\"]",
    "language": "en",
    "status": "active",
    "created_at": "2026-03-14T10:00:00Z",
    "updated_at": "2026-03-14T10:00:00Z"
  },
  "message": "Template created successfully"
}
```

---

## 📡 API Reference

### List Templates

```bash
curl "http://localhost:3000/api/templates?category=TRANSACTIONAL&status=active" \
  -H "X-API-Key: YOUR_API_KEY"
```

Response:
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "name": "order_confirmation",
      "category": "TRANSACTIONAL",
      "content": "Hi {{name}}, your order {{order_id}} has been confirmed!",
      "variables": "[\"name\",\"order_id\"]",
      "language": "en",
      "status": "active",
      "created_at": "2026-03-14T10:00:00Z"
    }
  ],
  "count": 1
}
```

### Get Template by ID

```bash
curl "http://localhost:3000/api/templates/1" \
  -H "X-API-Key: YOUR_API_KEY"
```

### Update Template

```bash
curl -X PUT http://localhost:3000/api/templates/1 \
  -H "X-API-Key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "order_confirmation",
    "category": "TRANSACTIONAL",
    "content": "Hello {{name}}, order {{order_id}} is confirmed!",
    "variables": ["name", "order_id"],
    "language": "en"
  }'
```

### Delete Template

```bash
curl -X DELETE http://localhost:3000/api/templates/1 \
  -H "X-API-Key: YOUR_API_KEY"
```

---

## 🔄 Render Template

### Render with Variables

```bash
curl -X POST http://localhost:3000/api/templates/1/render \
  -H "X-API-Key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "order_id": "ORD12345"
  }'
```

Response:
```json
{
  "success": true,
  "data": {
    "template_id": 1,
    "template_name": "order_confirmation",
    "rendered": "Hello John Doe, order ORD12345 is confirmed!"
  }
}
```

---

## 💡 Template Examples

### 1. OTP Verification

```json
{
  "name": "otp_verification",
  "category": "TRANSACTIONAL",
  "content": "Your OTP code is {{otp}}. Valid for {{minutes}} minutes. Do not share this code with anyone.",
  "variables": ["otp", "minutes"],
  "language": "en"
}
```

Usage:
```json
{
  "otp": "123456",
  "minutes": "10"
}
```

Rendered:
```
Your OTP code is 123456. Valid for 10 minutes. Do not share this code with anyone.
```

### 2. Order Confirmation

```json
{
  "name": "order_confirmation",
  "category": "TRANSACTIONAL",
  "content": "Hi {{customer_name}}! Your order #{{order_id}} worth {{amount}} has been confirmed. Estimated delivery: {{delivery_date}}.",
  "variables": ["customer_name", "order_id", "amount", "delivery_date"],
  "language": "en"
}
```

### 3. Payment Receipt

```json
{
  "name": "payment_receipt",
  "category": "UTILITY",
  "content": "Payment received! {{amount}} has been credited to account {{account_number}}. Transaction ID: {{transaction_id}}. Thank you!",
  "variables": ["amount", "account_number", "transaction_id"],
  "language": "en"
}
```

### 4. Appointment Reminder

```json
{
  "name": "appointment_reminder",
  "category": "UTILITY",
  "content": "Reminder: You have an appointment with {{doctor_name}} on {{date}} at {{time}}. Location: {{location}}.",
  "variables": ["doctor_name", "date", "time", "location"],
  "language": "en"
}
```

### 5. Marketing Promotion

```json
{
  "name": "flash_sale",
  "category": "MARKETING",
  "content": "🔥 FLASH SALE! Get {{discount}}% OFF on {{product_name}}. Use code: {{promo_code}}. Valid until {{expiry_date}}. Shop now: {{link}}",
  "variables": ["discount", "product_name", "promo_code", "expiry_date", "link"],
  "language": "en"
}
```

### 6. Shipping Notification

```json
{
  "name": "shipping_update",
  "category": "TRANSACTIONAL",
  "content": "Your order {{order_id}} has been shipped! Tracking number: {{tracking_number}}. Expected delivery: {{delivery_date}}.",
  "variables": ["order_id", "tracking_number", "delivery_date"],
  "language": "en"
}
```

### 7. Account Verification

```json
{
  "name": "account_verified",
  "category": "UTILITY",
  "content": "Congratulations {{username}}! Your account has been verified successfully. You can now access all features.",
  "variables": ["username"],
  "language": "en"
}
```

### 8. Multi-language Template

```json
{
  "name": "welcome_message_id",
  "category": "UTILITY",
  "content": "Selamat datang {{name}}! Terima kasih telah bergabung dengan {{service_name}}.",
  "variables": ["name", "service_name"],
  "language": "id"
}
```

---

## 🔧 Send Template Message

### Step 1: Render Template

```bash
RENDERED=$(curl -X POST http://localhost:3000/api/templates/1/render \
  -H "X-API-Key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"name": "John", "order_id": "ORD123"}')

MESSAGE=$(echo $RENDERED | jq -r '.data.rendered')
```

### Step 2: Send Message

```bash
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d "{
    \"session_id\": \"session_123\",
    \"recipient\": \"6281234567890\",
    \"message\": \"$MESSAGE\"
  }"
```

---

## 📊 Template Analytics

### Usage Statistics

```sql
SELECT 
    t.name as template_name,
    t.category,
    COUNT(*) as usage_count,
    MAX(ml.created_at) as last_used
FROM message_templates t
LEFT JOIN message_logs ml ON ml.content LIKE '%' || t.name || '%'
WHERE t.api_key = 'zendgo_xxx'
GROUP BY t.id, t.name, t.category
ORDER BY usage_count DESC;
```

### Template Performance

```sql
-- Success rate by template
SELECT 
    t.name as template_name,
    COUNT(*) as total_sent,
    COUNT(CASE WHEN ml.status = 'sent' THEN 1 END) as successful,
    ROUND(100.0 * COUNT(CASE WHEN ml.status = 'sent' THEN 1 END) / COUNT(*), 2) as success_rate
FROM message_templates t
LEFT JOIN message_logs ml ON ml.content LIKE '%' || t.name || '%'
WHERE t.api_key = 'zendgo_xxx'
GROUP BY t.id, t.name
ORDER BY total_sent DESC;
```

---

## 🎯 Best Practices

### 1. **Use Descriptive Names**

```json
// ✅ Good
{
  "name": "otp_verification_transactional",
  "category": "TRANSACTIONAL"
}

// ❌ Bad
{
  "name": "template1",
  "category": "TRANSACTIONAL"
}
```

### 2. **Keep Variables Clear**

```json
// ✅ Good - Clear variable names
{
  "variables": ["customer_name", "order_id", "amount"]
}

// ❌ Bad - Unclear variable names
{
  "variables": ["var1", "var2", "var3"]
}
```

### 3. **Organize by Category**

- Use `TRANSACTIONAL` for user-initiated actions
- Use `MARKETING` for promotional content
- Use `UTILITY` for informational messages

### 4. **Test Before Production**

```bash
# Test render first
curl -X POST http://localhost:3000/api/templates/1/render \
  -H "X-API-Key: YOUR_API_KEY" \
  -d '{"variable": "test_value"}'

# Then send to test number
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: YOUR_API_KEY" \
  -d '{"recipient": "628TEST", "message": "rendered_message"}'
```

### 5. **Version Your Templates**

```json
{
  "name": "order_confirmation_v2",
  "category": "TRANSACTIONAL"
}
```

---

## 🌍 Multi-language Support

### Create Templates for Different Languages

```json
// English
{
  "name": "welcome_en",
  "content": "Welcome {{name}} to {{service}}!",
  "language": "en"
}

// Indonesian
{
  "name": "welcome_id",
  "content": "Selamat datang {{name}} di {{service}}!",
  "language": "id"
}

// Mandarin
{
  "name": "welcome_zh",
  "content": "欢迎{{name}}加入{{service}}!",
  "language": "zh"
}
```

---

## 🚨 Troubleshooting

### Template Not Found

```bash
# Check template exists
curl "http://localhost:3000/api/templates/1" \
  -H "X-API-Key: YOUR_API_KEY"
```

### Variable Not Replaced

- Ensure variable name matches exactly (case-sensitive)
- Check for typos in template content
- Verify variable is in variables array

### Render Returns Empty

- Check template status is "active"
- Verify API key matches template owner
- Ensure all required variables are provided

---

## 📚 Related Docs

- [Message Types Guide](MESSAGE_TYPES_GUIDE.md)
- [API Documentation](API_DOCUMENTATION.md)
- [Webhook Guide](WEBHOOK_GUIDE.md)

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

*Powered by zendgo.web.id*
