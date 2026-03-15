# ZendGo - AI Context & Engineering Standards

This document serves as the foundational mandate for all AI interactions within the ZendGo project. It outlines the project's architecture, technical constraints, and established engineering patterns.

## Project Overview
**ZendGo** is a high-performance, enterprise-grade WhatsApp Gateway built with Go (Golang). It leverages the `whatsmeow` library to provide a robust API for multi-session WhatsApp management.

- **Primary Stack:** Go 1.25, Gin (Web Framework), GORM (PostgreSQL), Whatsmeow (WhatsApp Protocol).
- **Architecture:** "Local-first" hybrid storage.
    - **PostgreSQL:** Reserved for persistent metadata: API Keys (`api_keys`), Rate Limits (`rate_limits`), and Session ownership/metadata (`sessions` table).
    - **Local Storage (`./users/sessions/`):** All volatile session state, Message History (`messages.jsonl`), and Webhook Execution Logs (`webhook_events.jsonl`) are stored as JSON Lines (JSONL) for high-performance append-only writes.

## Engineering Standards & Constraints

### 1. Storage & Performance
- **JSONL for Logs:** Do NOT use PostgreSQL for message logs or webhook event logs. Always use the `fileStore` (`storage/file_session_store.go`) to append to `.jsonl` files.
- **Startup Optimization:** GORM `AutoMigrate` is disabled by default to prevent introspective query overhead on startup. Database schema changes must be handled manually or explicitly enabled only during development.
- **Silent DB Logging:** Database logging is set to `Silent` to minimize I/O during high-concurrency operations.

### 2. WhatsApp Protocol & Button Logic
- **Native Flow Buttons:** Clickable buttons (URL, Call, Copy, List) require manual XML node injection via `GenerateWABinary` in `services/whatsapp.go`.
- **Android Compatibility Fixes:**
    - **Node Versioning:** Use `v="1"` for `native_flow` nodes when sending single CTA buttons. Use `v="9"` and `name="mixed"` for multiple/mixed buttons.
    - **JSON Payload:** For `cta_url`, the JSON structure **MUST** be strictly ordered (using Go structs) or manually constructed to ensure `display_text` or `url` field positioning that Android's parser expects.
    - **Merchant URL:** Always include `merchant_url` in `cta_url` params (often identical to the target `url`) to establish trust with the Android OS.
    - **Direct Messaging:** Prefer sending `InteractiveMessage` directly without `ViewOnce` or `ContextInfo` wrappers unless specific rendering styles (like Ads) are explicitly requested.
- **Private Messages Only:** The message history logic in `handleMessage` is filtered to ignore group messages. Only private one-on-one message history is captured.

### 3. Messaging Conventions
- **Footer Policy:** All outgoing text, image, and document messages should include a footer separated by exactly two newlines: `\n\n> Powered by zendgo.web.id`.
- **Identity:** The WhatsApp client identifies as `Chrome` on `macOS` to ensure stable connectivity and feature support.

## Building and Running

### Development
```bash
go run main.go
```

### Production Build
```bash
go build -o zendgo main.go
pm2 restart ZendGo-api # If managed by PM2
```

### Docker
```bash
docker-compose up -d
```

## Directory Structure
- `main.go`: Entry point and route definitions.
- `services/`: Core business logic, including `whatsapp.go` (protocol handling) and `webhook.go`.
- `handlers/`: HTTP request handlers (e.g., `button.go`, `message.go`).
- `storage/`: `file_session_store.go` handles the JSONL logic.
- `models/`: GORM models for PostgreSQL.
- `users/sessions/`: Local storage root for session-specific files.

## Testing Practices
- Standalone test files (e.g., `test_wa.go`, `test_proto.go`) are used for verifying protocol changes without booting the entire API.
- Always verify CTA button clickability on Android devices after any protocol-level change.
