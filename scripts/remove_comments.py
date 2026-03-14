#!/usr/bin/env python3
"""
Script to safely remove // comments from Go files.
This script is designed to be robust and careful:
- Preserves // inside strings (double quotes)
- Preserves // inside raw strings (backticks)
- Preserves URLs (http://, https://)
- Only removes actual line comments
- Creates backup before modifying
"""

import os
import re
import sys
import shutil
from pathlib import Path
from datetime import datetime


def remove_comments_from_line(line):
    """
    Remove // comment from a single line while preserving:
    - Strings (double quotes)
    - Raw strings (backticks)
    - URLs (http://, https://)
    """
    result = []
    i = 0
    in_string = False
    in_raw_string = False
    in_char = False
    
    while i < len(line):
        # Check for escape character
        if i > 0 and line[i-1] == '\\':
            result.append(line[i])
            i += 1
            continue
        
        # Toggle double quote string
        if line[i] == '"' and not in_raw_string and not in_char:
            in_string = not in_string
            result.append(line[i])
            i += 1
            continue
        
        # Toggle backtick raw string
        if line[i] == '`' and not in_string and not in_char:
            in_raw_string = not in_raw_string
            result.append(line[i])
            i += 1
            continue
        
        # Toggle single quote char
        if line[i] == "'" and not in_string and not in_raw_string:
            in_char = not in_char
            result.append(line[i])
            i += 1
            continue
        
        # Check for // comment (only if not in string/raw string/char)
        if not in_string and not in_raw_string and not in_char:
            if i < len(line) - 1 and line[i:i+2] == '//':
                # Found a comment, stop here
                break
        
        result.append(line[i])
        i += 1
    
    return ''.join(result)


def remove_comments_from_content(content):
    """
    Remove // comments from entire file content.
    Handles multi-line strings carefully.
    """
    lines = content.split('\n')
    result_lines = []
    in_multiline_string = False
    multiline_char = None
    
    for line in lines:
        # Check if we're in a multi-line string
        if in_multiline_string:
            # Keep the line as is until we find the closing quote
            result_lines.append(line)
            # Check if this line closes the string
            count = 0
            i = 0
            while i < len(line):
                if i > 0 and line[i-1] == '\\':
                    i += 1
                    continue
                if line[i] == multiline_char:
                    count += 1
                i += 1
            if count % 2 == 1:
                in_multiline_string = False
                multiline_char = None
        else:
            # Check for multi-line string start
            has_open_quote = False
            quote_char = None
            
            i = 0
            while i < len(line):
                if i > 0 and line[i-1] == '\\':
                    i += 1
                    continue
                if line[i] in '"`':
                    has_open_quote = True
                    quote_char = line[i]
                i += 1
            
            # Count quotes to see if string is closed on same line
            quote_count = line.count(quote_char) if quote_char else 0
            
            if has_open_quote and quote_count % 2 == 1:
                # Multi-line string starts
                in_multiline_string = True
                multiline_char = quote_char
                result_lines.append(line)
            else:
                # Normal line, remove comments
                new_line = remove_comments_from_line(line)
                result_lines.append(new_line)
    
    return '\n'.join(result_lines)


def is_go_file(filepath):
    """Check if file is a Go source file."""
    return filepath.endswith('.go')


def should_skip_directory(dirpath):
    """Check if directory should be skipped."""
    skip_dirs = {
        '.git', 'vendor', 'node_modules', '__pycache__', 
        '.venv', 'venv', 'go', 'pkg', 'bin'
    }
    parts = Path(dirpath).parts
    return any(part in skip_dirs for part in parts)


def process_file(filepath, create_backup=True, dry_run=False):
    """
    Process a single Go file to remove comments.
    
    Args:
        filepath: Path to the Go file
        create_backup: Whether to create a backup file
        dry_run: If True, only show what would be done
    
    Returns:
        dict with stats: {'removed': int, 'unchanged': int, 'errors': int}
    """
    stats = {'removed': 0, 'unchanged': 0, 'errors': 0}
    
    try:
        with open(filepath, 'r', encoding='utf-8') as f:
            original_content = f.read()
    except Exception as e:
        print(f"  ❌ Error reading {filepath}: {e}")
        stats['errors'] += 1
        return stats
    
    # Remove comments
    new_content = remove_comments_from_content(original_content)
    
    # Check if anything changed
    if new_content == original_content:
        stats['unchanged'] += 1
        return stats
    
    if dry_run:
        print(f"  📝 Would modify: {filepath}")
        # Show diff preview
        orig_lines = original_content.split('\n')
        new_lines = new_content.split('\n')
        for i, (orig, new) in enumerate(zip(orig_lines, new_lines)):
            if orig != new:
                print(f"     Line {i+1}:")
                print(f"       - {orig[:80]}{'...' if len(orig) > 80 else ''}")
                print(f"       + {new[:80]}{'...' if len(new) > 80 else ''}")
                if i > 5:  # Show max 5 changes
                    break
        stats['removed'] += 1
        return stats
    
    # Create backup
    if create_backup:
        backup_path = f"{filepath}.backup.{datetime.now().strftime('%Y%m%d_%H%M%S')}"
        try:
            shutil.copy2(filepath, backup_path)
            print(f"  💾 Backup created: {backup_path}")
        except Exception as e:
            print(f"  ⚠️  Warning: Could not create backup: {e}")
    
    # Write new content
    try:
        with open(filepath, 'w', encoding='utf-8') as f:
            f.write(new_content)
        print(f"  ✅ Modified: {filepath}")
        stats['removed'] += 1
    except Exception as e:
        print(f"  ❌ Error writing {filepath}: {e}")
        stats['errors'] += 1
    
    return stats


def main():
    """Main function to process all Go files in the project."""
    import argparse
    
    parser = argparse.ArgumentParser(
        description='Safely remove // comments from Go files',
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Examples:
  %(prog)s                      # Process current directory (dry-run)
  %(prog)s -d /path/to/project  # Process specific directory (dry-run)
  %(prog)s --apply              # Actually apply changes
  %(prog)s --no-backup          # Don't create backups (use with --apply)
  %(prog)s --verbose            # Show detailed output
        """
    )
    
    parser.add_argument(
        '-d', '--directory',
        default='.',
        help='Directory to process (default: current directory)'
    )
    
    parser.add_argument(
        '--apply',
        action='store_true',
        help='Actually apply changes (default: dry-run)'
    )
    
    parser.add_argument(
        '--no-backup',
        action='store_true',
        help='Don\'t create backup files (use with --apply)'
    )
    
    parser.add_argument(
        '-v', '--verbose',
        action='store_true',
        help='Show verbose output'
    )
    
    args = parser.parse_args()
    
    # Convert to absolute path
    base_dir = Path(args.directory).resolve()
    
    if not base_dir.exists():
        print(f"❌ Error: Directory does not exist: {base_dir}")
        sys.exit(1)
    
    print("=" * 70)
    print("🧹 Go Comment Remover")
    print("=" * 70)
    print(f"📁 Directory: {base_dir}")
    print(f"🔍 Mode: {'APPLY CHANGES' if args.apply else 'DRY RUN'}")
    if args.apply:
        print(f"💾 Backups: {'Disabled' if args.no_backup else 'Enabled'}")
    print("=" * 70)
    print()
    
    # Find all Go files
    go_files = []
    skipped_dirs = []
    
    for root, dirs, files in os.walk(base_dir):
        # Skip certain directories
        dirs[:] = [d for d in dirs if not should_skip_directory(os.path.join(root, d))]
        skipped_dirs.extend([d for d in dirs if should_skip_directory(os.path.join(root, d))])
        
        for file in files:
            if is_go_file(file):
                go_files.append(os.path.join(root, file))
    
    print(f"📊 Found {len(go_files)} Go file(s)")
    if skipped_dirs:
        print(f"⏭️  Skipped directories: {', '.join(set(skipped_dirs))}")
    print()
    
    if not go_files:
        print("✅ No Go files found to process!")
        return
    
    # Process files
    total_stats = {'removed': 0, 'unchanged': 0, 'errors': 0}
    
    for filepath in sorted(go_files):
        if args.verbose:
            print(f"\nProcessing: {filepath}")
        
        stats = process_file(
            filepath,
            create_backup=not args.no_backup,
            dry_run=not args.apply
        )
        
        for key in total_stats:
            total_stats[key] += stats[key]
    
    # Print summary
    print()
    print("=" * 70)
    print("📈 Summary")
    print("=" * 70)
    print(f"✅ Files with comments removed: {total_stats['removed']}")
    print(f"⏭️  Files unchanged: {total_stats['unchanged']}")
    print(f"❌ Errors: {total_stats['errors']}")
    print("=" * 70)
    
    if not args.apply:
        print()
        print("💡 This was a DRY RUN. No files were modified.")
        print("   Use --apply to actually remove comments.")
    
    # Return exit code
    if total_stats['errors'] > 0:
        sys.exit(1)
    sys.exit(0)


if __name__ == '__main__':
    main()
