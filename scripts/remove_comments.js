#!/usr/bin/env node

/**
 * Script to safely remove // comments from Go files.
 * This script is designed to be robust and careful:
 * - Preserves // inside strings (double quotes)
 * - Preserves // inside raw strings (backticks)
 * - Preserves URLs (http://, https://)
 * - Only removes actual line comments
 * - Creates backup before modifying
 */

const fs = require('fs');
const path = require('path');
const readline = require('readline');

/**
 * Remove // comment from a single line while preserving:
 * - Strings (double quotes)
 * - Raw strings (backticks)
 * - URLs (http://, https://)
 */
function removeCommentsFromLine(line) {
    let result = '';
    let inString = false;
    let inRawString = false;
    let inChar = false;
    
    for (let i = 0; i < line.length; i++) {
        const char = line[i];
        const prevChar = i > 0 ? line[i - 1] : '';
        
        // Skip if escaped
        if (prevChar === '\\') {
            result += char;
            continue;
        }
        
        // Toggle double quote string
        if (char === '"' && !inRawString && !inChar) {
            inString = !inString;
            result += char;
            continue;
        }
        
        // Toggle backtick raw string
        if (char === '`' && !inString && !inChar) {
            inRawString = !inRawString;
            result += char;
            continue;
        }
        
        // Toggle single quote char
        if (char === "'" && !inString && !inRawString) {
            inChar = !inChar;
            result += char;
            continue;
        }
        
        // Check for // comment (only if not in string/raw string/char)
        if (!inString && !inRawString && !inChar) {
            if (i < line.length - 1 && line[i] === '/' && line[i + 1] === '/') {
                // Found a comment, stop here
                break;
            }
        }
        
        result += char;
    }
    
    return result;
}

/**
 * Remove // comments from entire file content.
 * Handles multi-line strings carefully.
 */
function removeCommentsFromContent(content) {
    const lines = content.split('\n');
    const resultLines = [];
    let inMultilineString = false;
    let multilineChar = null;
    
    for (let line of lines) {
        // Check if we're in a multi-line string
        if (inMultilineString) {
            // Keep the line as is until we find the closing quote
            resultLines.push(line);
            // Check if this line closes the string
            let count = 0;
            for (let i = 0; i < line.length; i++) {
                if (i > 0 && line[i - 1] === '\\') continue;
                if (line[i] === multilineChar) count++;
            }
            if (count % 2 === 1) {
                inMultilineString = false;
                multilineChar = null;
            }
        } else {
            // Check for multi-line string start
            let hasOpenQuote = false;
            let quoteChar = null;
            
            for (let i = 0; i < line.length; i++) {
                if (i > 0 && line[i - 1] === '\\') continue;
                if (line[i] === '"' || line[i] === '`') {
                    hasOpenQuote = true;
                    quoteChar = line[i];
                }
            }
            
            // Count quotes to see if string is closed on same line
            const quoteCount = quoteChar ? (line.match(new RegExp(quoteChar.replace(/[`\\]/g, '\\$&'), 'g')) || []).length : 0;
            
            if (hasOpenQuote && quoteCount % 2 === 1) {
                // Multi-line string starts
                inMultilineString = true;
                multilineChar = quoteChar;
                resultLines.push(line);
            } else {
                // Normal line, remove comments
                const newLine = removeCommentsFromLine(line);
                resultLines.push(newLine);
            }
        }
    }
    
    return resultLines.join('\n');
}

/**
 * Check if directory should be skipped.
 */
function shouldSkipDirectory(dirpath) {
    const skipDirs = [
        '.git', 'vendor', 'node_modules', '__pycache__',
        '.venv', 'venv', 'go', 'pkg', 'bin'
    ];
    const parts = dirpath.split(path.sep);
    return skipDirs.some(skip => parts.includes(skip));
}

/**
 * Process a single Go file to remove comments.
 */
async function processFile(filepath, options = {}) {
    const { createBackup = true, dryRun = false, verbose = false } = options;
    const stats = { removed: 0, unchanged: 0, errors: 0 };
    
    try {
        const originalContent = fs.readFileSync(filepath, 'utf8');
        
        // Remove comments
        const newContent = removeCommentsFromContent(originalContent);
        
        // Check if anything changed
        if (newContent === originalContent) {
            stats.unchanged++;
            return stats;
        }
        
        if (dryRun) {
            console.log(`  📝 Would modify: ${filepath}`);
            // Show diff preview
            const origLines = originalContent.split('\n');
            const newLines = newContent.split('\n');
            let shown = 0;
            for (let i = 0; i < Math.min(origLines.length, newLines.length); i++) {
                if (origLines[i] !== newLines[i]) {
                    console.log(`     Line ${i + 1}:`);
                    console.log(`       - ${origLines[i].substring(0, 80)}${origLines[i].length > 80 ? '...' : ''}`);
                    console.log(`       + ${newLines[i].substring(0, 80)}${newLines[i].length > 80 ? '...' : ''}`);
                    shown++;
                    if (shown > 5) break;
                }
            }
            stats.removed++;
            return stats;
        }
        
        // Create backup
        if (createBackup) {
            const timestamp = new Date().toISOString().replace(/[:.]/g, '-').split('T')[0] + '_' + new Date().toTimeString().split(' ')[0].replace(/:/g, '');
            const backupPath = `${filepath}.backup.${timestamp}`;
            try {
                fs.copyFileSync(filepath, backupPath);
                console.log(`  💾 Backup created: ${backupPath}`);
            } catch (e) {
                console.log(`  ⚠️  Warning: Could not create backup: ${e.message}`);
            }
        }
        
        // Write new content
        fs.writeFileSync(filepath, newContent, 'utf8');
        console.log(`  ✅ Modified: ${filepath}`);
        stats.removed++;
        
    } catch (e) {
        console.log(`  ❌ Error processing ${filepath}: ${e.message}`);
        stats.errors++;
    }
    
    return stats;
}

/**
 * Find all Go files in directory.
 */
function findGoFiles(dir, files = []) {
    if (shouldSkipDirectory(dir)) {
        return files;
    }
    
    const items = fs.readdirSync(dir);
    
    for (const item of items) {
        const fullPath = path.join(dir, item);
        const stat = fs.statSync(fullPath);
        
        if (stat.isDirectory()) {
            findGoFiles(fullPath, files);
        } else if (item.endsWith('.go')) {
            files.push(fullPath);
        }
    }
    
    return files;
}

/**
 * Main function.
 */
async function main() {
    const args = process.argv.slice(2);
    
    // Parse arguments
    const options = {
        directory: '.',
        apply: false,
        noBackup: false,
        verbose: false
    };
    
    for (let i = 0; i < args.length; i++) {
        const arg = args[i];
        if (arg === '-d' || arg === '--directory') {
            options.directory = args[++i];
        } else if (arg === '--apply') {
            options.apply = true;
        } else if (arg === '--no-backup') {
            options.noBackup = true;
        } else if (arg === '-v' || arg === '--verbose') {
            options.verbose = true;
        } else if (arg === '-h' || arg === '--help') {
            console.log(`
🧹 Go Comment Remover

Usage: node remove_comments.js [options]

Options:
  -d, --directory    Directory to process (default: current directory)
  --apply            Actually apply changes (default: dry-run)
  --no-backup        Don't create backup files (use with --apply)
  -v, --verbose      Show verbose output
  -h, --help         Show this help message

Examples:
  node remove_comments.js                      # Process current directory (dry-run)
  node remove_comments.js -d /path/to/project  # Process specific directory (dry-run)
  node remove_comments.js --apply              # Actually apply changes
  node remove_comments.js --apply --no-backup  # Apply without backups
  node remove_comments.js -v                   # Show detailed output
`);
            process.exit(0);
        }
    }
    
    // Convert to absolute path
    const baseDir = path.resolve(options.directory);
    
    if (!fs.existsSync(baseDir)) {
        console.log(`❌ Error: Directory does not exist: ${baseDir}`);
        process.exit(1);
    }
    
    console.log('='.repeat(70));
    console.log('🧹 Go Comment Remover');
    console.log('='.repeat(70));
    console.log(`📁 Directory: ${baseDir}`);
    console.log(`🔍 Mode: ${options.apply ? 'APPLY CHANGES' : 'DRY RUN'}`);
    if (options.apply) {
        console.log(`💾 Backups: ${options.noBackup ? 'Disabled' : 'Enabled'}`);
    }
    console.log('='.repeat(70));
    console.log();
    
    // Find all Go files
    const goFiles = findGoFiles(baseDir);
    
    console.log(`📊 Found ${goFiles.length} Go file(s)`);
    console.log();
    
    if (goFiles.length === 0) {
        console.log('✅ No Go files found to process!');
        return;
    }
    
    // Process files
    const totalStats = { removed: 0, unchanged: 0, errors: 0 };
    
    for (const filepath of goFiles.sort()) {
        if (options.verbose) {
            console.log(`\nProcessing: ${filepath}`);
        }
        
        const stats = await processFile(filepath, {
            createBackup: !options.noBackup,
            dryRun: !options.apply,
            verbose: options.verbose
        });
        
        totalStats.removed += stats.removed;
        totalStats.unchanged += stats.unchanged;
        totalStats.errors += stats.errors;
    }
    
    // Print summary
    console.log();
    console.log('='.repeat(70));
    console.log('📈 Summary');
    console.log('='.repeat(70));
    console.log(`✅ Files with comments removed: ${totalStats.removed}`);
    console.log(`⏭️  Files unchanged: ${totalStats.unchanged}`);
    console.log(`❌ Errors: ${totalStats.errors}`);
    console.log('='.repeat(70));
    
    if (!options.apply) {
        console.log();
        console.log('💡 This was a DRY RUN. No files were modified.');
        console.log('   Use --apply to actually remove comments.');
    }
    
    // Return exit code
    process.exit(totalStats.errors > 0 ? 1 : 0);
}

// Run main function
main().catch(err => {
    console.error('Fatal error:', err);
    process.exit(1);
});
