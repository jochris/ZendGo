#!/bin/bash

# ZendGo Database Restore Script
# Script untuk restore database PostgreSQL dari backup

set -e

# Configuration
BACKUP_DIR="${BACKUP_DIR:-./backups}"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-postgres}"
DB_NAME="${DB_NAME:-zendgo2}"

echo "======================================"
echo "ZendGo Database Restore"
echo "======================================"
echo "Time: $(date)"
echo "Database: $DB_NAME"
echo "Host: $DB_HOST:$DB_PORT"
echo "======================================"

# Check if backup file is provided
if [ -z "$1" ]; then
    echo "Usage: $0 <backup_file.sql.gz>"
    echo ""
    echo "Available backups:"
    ls -lh "$BACKUP_DIR"/*.sql.gz 2>/dev/null || echo "No backups found in $BACKUP_DIR"
    exit 1
fi

BACKUP_FILE="$1"

# Check if backup file exists
if [ ! -f "$BACKUP_FILE" ]; then
    # Try with backup directory
    if [ -f "$BACKUP_DIR/$BACKUP_FILE" ]; then
        BACKUP_FILE="$BACKUP_DIR/$BACKUP_FILE"
    else
        echo "✗ Backup file not found: $BACKUP_FILE"
        exit 1
    fi
fi

echo "Backup File: $BACKUP_FILE"
BACKUP_SIZE=$(du -h "$BACKUP_FILE" | cut -f1)
echo "Backup Size: $BACKUP_SIZE"
echo ""

# Confirm restore
echo "WARNING: This will DROP and RECREATE the database '$DB_NAME'!"
echo "All existing data will be lost!"
echo ""
read -p "Are you sure you want to continue? (yes/no): " CONFIRM
if [ "$CONFIRM" != "yes" ]; then
    echo "Restore cancelled."
    exit 0
fi

# Check if PGPASSWORD is set
if [ -z "$PGPASSWORD" ]; then
    echo "Warning: PGPASSWORD not set. You may be prompted for password."
    echo "Set PGPASSWORD environment variable or create .pgpass file."
fi

# Drop and recreate database
echo ""
echo "Dropping database '$DB_NAME'..."
PGPASSWORD="$PGPASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "DROP DATABASE IF EXISTS $DB_NAME;"

echo "Creating database '$DB_NAME'..."
PGPASSWORD="$PGPASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "CREATE DATABASE $DB_NAME;"

# Restore from backup
echo ""
echo "Restoring from backup..."
if [[ "$BACKUP_FILE" == *.gz ]]; then
    gunzip -c "$BACKUP_FILE" | PGPASSWORD="$PGPASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME"
else
    PGPASSWORD="$PGPASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" < "$BACKUP_FILE"
fi

echo ""
echo "======================================"
echo "✓ Restore completed successfully!"
echo "======================================"
echo "Database: $DB_NAME"
echo "Restored from: $BACKUP_FILE"
echo "Completed at: $(date)"
echo "======================================"

# Verify restore
echo ""
echo "Verifying restore..."
TABLE_COUNT=$(PGPASSWORD="$PGPASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = CURRENT_SCHEMA();")
echo "Tables found: $TABLE_COUNT"
