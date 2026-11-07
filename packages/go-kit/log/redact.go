package log

import (
	"log/slog"
	"strings"
)

// Redacted replaces the value of a sensitive attribute.
const Redacted = "[REDACTED]"

// secretKeyParts mark an attribute key whose value must never be logged.
var secretKeyParts = []string{
	"password", "passwd", "secret", "token", "authorization", "cookie",
	"api_key", "apikey", "private_key", "credential", "session",
}

// IsSensitiveKey reports whether an attribute key names a secret.
func IsSensitiveKey(key string) bool {
	k := strings.ToLower(key)
	for _, p := range secretKeyParts {
		if strings.Contains(k, p) {
			return true
		}
	}
	return false
}

// ReplaceAttr is a slog.HandlerOptions.ReplaceAttr that hides secrets and
// masks emails and phone numbers by attribute key.
func ReplaceAttr(_ []string, a slog.Attr) slog.Attr {
	if a.Value.Kind() == slog.KindGroup {
		return a
	}
	key := strings.ToLower(a.Key)
	switch {
	case IsSensitiveKey(key):
		return slog.String(a.Key, Redacted)
	case strings.Contains(key, "email"):
		return slog.String(a.Key, MaskEmail(a.Value.String()))
	case strings.Contains(key, "phone"):
		return slog.String(a.Key, MaskPhone(a.Value.String()))
	}
	return a
}

// MaskEmail keeps the first character of the local part and the domain:
// "budi@example.com" becomes "b***@example.com".
func MaskEmail(s string) string {
	at := strings.LastIndexByte(s, '@')
	if at <= 0 {
		return Redacted
	}
	return s[:1] + "***" + s[at:]
}

// MaskPhone keeps only the last two digits: "+6281234567890" becomes "***90".
func MaskPhone(s string) string {
	digits := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			digits = append(digits, s[i])
		}
	}
	if len(digits) < 4 {
		return Redacted
	}
	return "***" + string(digits[len(digits)-2:])
}
