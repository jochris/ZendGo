# Go Comment Remover Script

Script untuk menghapus komentar `//` dari file Go dengan aman dan robust.

## Features

✅ **Safe**: Tidak menghapus `//` di dalam string atau URL  
✅ **Backup**: Otomatis membuat backup sebelum modify  
✅ **Dry-run**: Mode preview sebelum apply perubahan  
✅ **Verbose**: Output detail untuk debugging  
✅ **Skip dirs**: Otomatis skip vendor, .git, node_modules, dll  

## Usage

### Dry-run mode (default)
```bash
# Preview changes di current directory
node scripts/remove_comments.js

# Preview dengan verbose output
node scripts/remove_comments.js -v

# Preview di directory spesifik
node scripts/remove_comments.js -d /path/to/project
```

### Apply changes
```bash
# Apply dengan backup
node scripts/remove_comments.js --apply

# Apply tanpa backup (hati-hati!)
node scripts/remove_comments.js --apply --no-backup

# Apply dengan verbose
node scripts/remove_comments.js --apply -v
```

## Options

```
-d, --directory    Directory to process (default: current directory)
--apply            Actually apply changes (default: dry-run)
--no-backup        Don't create backup files (use with --apply)
-v, --verbose      Show verbose output
-h, --help         Show help message
```

## Examples

### 1. Preview changes
```bash
node scripts/remove_comments.js -v
```

Output:
```
======================================================================
🧹 Go Comment Remover
======================================================================
📁 Directory: /path/to/project
🔍 Mode: DRY RUN
======================================================================

📊 Found 11 Go file(s)

Processing: /path/to/project/main.go
  📝 Would modify: /path/to/project/main.go
     Line 20:
       - 	// Load configuration
       + 	

...
```

### 2. Apply changes
```bash
node scripts/remove_comments.js --apply
```

Output:
```
  💾 Backup created: /path/to/project/main.go.backup.2026-03-14_111544
  ✅ Modified: /path/to/project/main.go

======================================================================
📈 Summary
======================================================================
✅ Files with comments removed: 11
⏭️  Files unchanged: 0
❌ Errors: 0
======================================================================

💡 This was a DRY RUN. No files were modified.
   Use --apply to actually remove comments.
```

### 3. Restore from backup
```bash
# Backup files memiliki format: filename.go.backup.YYYY-MM-DD_HHMMSS
# Restore manual:
cp main.go.backup.2026-03-14_111544 main.go
```

## Safety Features

1. **String Preservation**: Tidak menghapus `//` dalam string
   ```go
   url := "https://example.com"  // ✅ Preserved
   ```

2. **Raw String Preservation**: Tidak menghapus `//` dalam backticks
   ```go
   query := `SELECT * FROM users // comment in raw string`  // ✅ Preserved
   ```

3. **URL Preservation**: Tidak menghapus `http://` atau `https://`
   ```go
   // URL ini tidak dihapus: https://example.com
   // Tapi komentar di atas akan dihapus
   ```

4. **Automatic Backup**: Setiap file di-backup sebelum dimodifikasi

5. **Skip Directories**: Otomatis skip:
   - `.git`
   - `vendor`
   - `node_modules`
   - `__pycache__`
   - `.venv`, `venv`
   - `go`, `pkg`, `bin`

## Restore Backup

Jika ingin restore backup:

```bash
# Restore semua file dari backup
for backup in $(find . -name "*.backup.*"); do
    original=$(echo $backup | sed 's/\.backup\.[0-9-]*_[0-9]*//')
    cp $backup $original
done
```

## Notes

⚠️ **PENTING**: Selalu review preview (dry-run) sebelum apply!  
⚠️ **BACKUP**: Script membuat backup otomatis, tapi tetap disarankan backup manual project Anda.  
⚠️ **BUILD**: Setelah remove comments, selalu test build untuk memastikan tidak ada yang rusak.

## License

MIT License - ZendGo Project
