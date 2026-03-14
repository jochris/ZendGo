#!/bin/bash

# ZendGo SSL Certificate Generator
# Script untuk generate self-signed SSL certificate untuk development

set -e

CERT_DIR="${CERT_DIR:-./certs}"
DAYS_VALID="${DAYS_VALID:-365}"
DOMAIN="${DOMAIN:-localhost}"

echo "======================================"
echo "ZendGo SSL Certificate Generator"
echo "======================================"
echo "Certificate Directory: $CERT_DIR"
echo "Valid for: $DAYS_VALID days"
echo "Domain: $DOMAIN"
echo "======================================"

# Create certificate directory
mkdir -p "$CERT_DIR"

# Generate private key
echo "Generating private key..."
openssl genrsa -out "$CERT_DIR/server.key" 2048

# Generate certificate signing request (CSR)
echo "Generating certificate signing request..."
openssl req -new -key "$CERT_DIR/server.key" -out "$CERT_DIR/server.csr" \
    -subj "/C=ID/ST=Indonesia/L=Jakarta/O=ZendGo/OU=IT/CN=$DOMAIN"

# Generate self-signed certificate
echo "Generating self-signed certificate..."
openssl x509 -req -days "$DAYS_VALID" -in "$CERT_DIR/server.csr" \
    -signkey "$CERT_DIR/server.key" -out "$CERT_DIR/server.crt"

# Set permissions
chmod 600 "$CERT_DIR/server.key"
chmod 644 "$CERT_DIR/server.crt"
chmod 644 "$CERT_DIR/server.csr"

echo ""
echo "======================================"
echo "✓ SSL Certificate generated successfully!"
echo "======================================"
echo "Files created:"
echo "  - $CERT_DIR/server.key (private key)"
echo "  - $CERT_DIR/server.crt (certificate)"
echo "  - $CERT_DIR/server.csr (signing request)"
echo ""
echo "To enable HTTPS, set in .env:"
echo "  ENABLE_TLS=true"
echo "  TLS_CERT_FILE=$CERT_DIR/server.crt"
echo "  TLS_KEY_FILE=$CERT_DIR/server.key"
echo "======================================"

# Clean up CSR (optional)
# rm "$CERT_DIR/server.csr"
