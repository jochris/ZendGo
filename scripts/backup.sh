#!/bin/bash

# ZendGo Database Backup Script
# Script untuk backup database PostgreSQL secara otomatis

set -e

# Configuration
BACKUP_DIR="${BACKUP_DIR:-./backups}"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_NAME="${DB_NAME:-zendgo2}"
RETENTION_DAYS="${RETENTION_DAYS:-7}"

# Create backup directory if not exists
mkdir -p "$BACKUP_DIR"

# Generate backup filename with timestamp
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
BACKUP_FILE="$BACKUP_DIR/${DB_NAME}_${TIMESTAMP}.sql.gz"

echo "======================================"
echo "ZendGo Database Backup"
echo "======================================"
echo "Time: $(date)"
echo "Database: $DB_NAME"
echo "Host: $DB_HOST:$DB_PORT"
echo "Backup File: $BACKUP_FILE"
echo "======================================"

# Check if PGPASSWORD is set
if [ -z "$PGPASSWORD" ]; then
    echo "Warning: PGPASSWORD not set. You may be prompted for password."
    echo "Set PGPASSWORD environment variable or create .pgpass file."
fi

# Perform backup using pg_dump
echo "Starting backup..."
PGPASSWORD="$PGPASSWORD" pg_dump -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" | gzip > "$BACKUP_FILE"

# Verify backup
if [ -f "$BACKUP_FILE" ]; then
    BACKUP_SIZE=$(du -h "$BACKUP_FILE" | cut -f1)
    echo "✓ Backup completed successfully!"
    echo "  File: $BACKUP_FILE"
    echo "  Size: $BACKUP_SIZE"
else
    echo "✗ Backup failed!"
    exit 1
fi

# Clean up old backups
echo ""
echo "Cleaning up backups older than $RETENTION_DAYS days..."
DELETED_COUNT=$(find "$BACKUP_DIR" -name "${DB_NAME}_*.sql.gz" -type f -mtime +$RETENTION_DAYS -delete | wc -l)
echo "Deleted $DELETED_COUNT old backup(s)"

# Show remaining backups
echo ""
echo "Current backups:"
ls -lh "$BACKUP_DIR"/${DB_NAME}_*.sql.gz 2>/dev/null || echo "No backups found"

echo ""
echo "======================================"
echo "Backup completed at $(date)"
echo "======================================"
