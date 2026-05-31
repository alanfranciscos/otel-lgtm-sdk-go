package core

import (
	"net/url"
	"strings"
)

var sensitiveKeys = []string{
	"password",
	"token",
	"authorization",
	"secret",
	"card",
	"key",
}

// SanitizeQueryParams masks sensitive data in query parameters.
func SanitizeQueryParams(query url.Values) url.Values {
	sanitized := make(url.Values)
	for k, v := range query {
		if isSensitive(k) {
			sanitized.Set(k, "[REDACTED]")
		} else {
			sanitized[k] = v
		}
	}
	return sanitized
}

func isSensitive(key string) bool {
	key = strings.ToLower(key)
	for _, sensitive := range sensitiveKeys {
		if strings.Contains(key, sensitive) {
			return true
		}
	}
	return false
}
