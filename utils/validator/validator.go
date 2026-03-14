package validator

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode"
)

var (
	
	phoneRegex = regexp.MustCompile(`^[0-9]{10,15}$`)
	
	
	alphanumericRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	
	
	urlRegex = regexp.MustCompile(`^https?://[^\s]+$`)
	
	
	uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)


func SanitizeString(s string) string {
	
	s = strings.TrimSpace(s)
	
	
	s = strings.ReplaceAll(s, "\x00", "")
	
	
	s = strings.ReplaceAll(s, "\r\n", "\n")
	
	return s
}


func SanitizeHTML(s string) string {
	
	tagRegex := regexp.MustCompile(`<[^>]*>`)
	return tagRegex.ReplaceAllString(s, "")
}


func ValidatePhone(phone string) bool {
	
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")
	phone = strings.TrimPrefix(phone, "+")
	
	return phoneRegex.MatchString(phone)
}


func ValidateEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}


func ValidateURL(url string) bool {
	return urlRegex.MatchString(url)
}


func ValidateAlphanumeric(s string) bool {
	return alphanumericRegex.MatchString(s)
}


func ValidateUUID(uuid string) bool {
	return uuidRegex.MatchString(strings.ToLower(uuid))
}


func ValidateLength(s string, min, max int) bool {
	length := len(s)
	return length >= min && length <= max
}


func ContainsOnlyPrintable(s string) bool {
	for _, r := range s {
		if !unicode.IsPrint(r) && r != '\n' && r != '\t' {
			return false
		}
	}
	return true
}


func SanitizePhoneNumber(phone string) string {
	
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")
	phone = strings.TrimPrefix(phone, "+")
	
	
	var result strings.Builder
	for _, r := range phone {
		if unicode.IsDigit(r) {
			result.WriteRune(r)
		}
	}
	
	return result.String()
}


func ValidateAPIKey(key string) bool {
	if !strings.HasPrefix(key, "zendgo_") {
		return false
	}
	
	
	if len(key) < 20 {
		return false
	}
	
	return ValidateAlphanumeric(strings.TrimPrefix(key, "zendgo_"))
}


func TruncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}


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
