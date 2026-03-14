package validator

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode"
)

var (
	// Phone number pattern: digits only, 10-15 characters
	phoneRegex = regexp.MustCompile(`^[0-9]{10,15}$`)
	
	// Alphanumeric with underscores and hyphens
	alphanumericRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	
	// URL pattern
	urlRegex = regexp.MustCompile(`^https?://[^\s]+$`)
	
	// UUID pattern
	uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// SanitizeString removes potentially harmful characters from a string
func SanitizeString(s string) string {
	// Trim whitespace
	s = strings.TrimSpace(s)
	
	// Remove null bytes
	s = strings.ReplaceAll(s, "\x00", "")
	
	// Normalize newlines
	s = strings.ReplaceAll(s, "\r\n", "\n")
	
	return s
}

// SanitizeHTML strips HTML tags from a string
func SanitizeHTML(s string) string {
	// Simple HTML tag removal (for production, use a library like bluemonday)
	tagRegex := regexp.MustCompile(`<[^>]*>`)
	return tagRegex.ReplaceAllString(s, "")
}

// ValidatePhone validates phone number format (international format without +)
func ValidatePhone(phone string) bool {
	// Remove common separators
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")
	phone = strings.TrimPrefix(phone, "+")
	
	return phoneRegex.MatchString(phone)
}

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// ValidateURL validates URL format
func ValidateURL(url string) bool {
	return urlRegex.MatchString(url)
}

// ValidateAlphanumeric validates that string contains only alphanumeric, underscore, hyphen
func ValidateAlphanumeric(s string) bool {
	return alphanumericRegex.MatchString(s)
}

// ValidateUUID validates UUID format
func ValidateUUID(uuid string) bool {
	return uuidRegex.MatchString(strings.ToLower(uuid))
}

// ValidateLength checks if string length is within bounds
func ValidateLength(s string, min, max int) bool {
	length := len(s)
	return length >= min && length <= max
}

// ContainsOnlyPrintable checks if string contains only printable characters
func ContainsOnlyPrintable(s string) bool {
	for _, r := range s {
		if !unicode.IsPrint(r) && r != '\n' && r != '\t' {
			return false
		}
	}
	return true
}

// SanitizePhoneNumber cleans phone number to contain only digits
func SanitizePhoneNumber(phone string) string {
	// Remove common separators
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")
	phone = strings.TrimPrefix(phone, "+")
	
	// Keep only digits
	var result strings.Builder
	for _, r := range phone {
		if unicode.IsDigit(r) {
			result.WriteRune(r)
		}
	}
	
	return result.String()
}

// ValidateAPIKey validates API key format
func ValidateAPIKey(key string) bool {
	if !strings.HasPrefix(key, "zendgo_") {
		return false
	}
	
	// Check length (zendgo_ + 64 hex characters = 71)
	if len(key) < 20 {
		return false
	}
	
	return ValidateAlphanumeric(strings.TrimPrefix(key, "zendgo_"))
}

// TruncateString truncates a string to max length with ellipsis
func TruncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

// EscapeSpecialChars escapes special characters for safe display
func EscapeSpecialChars(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&#x27;",
	)
	return replacer.Replace(s)
}
