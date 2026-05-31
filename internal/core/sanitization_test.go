package core

import (
	"net/url"
	"testing"
)

func TestSanitizeQueryParams(t *testing.T) {
	query := url.Values{}
	query.Set("username", "alan")
	query.Set("password", "123456")
	query.Set("api_token", "secret-token")
	query.Set("normal_param", "value")

	sanitized := SanitizeQueryParams(query)

	if sanitized.Get("username") != "alan" {
		t.Errorf("expected alan, got %s", sanitized.Get("username"))
	}
	if sanitized.Get("password") != "[REDACTED]" {
		t.Errorf("expected [REDACTED], got %s", sanitized.Get("password"))
	}
	if sanitized.Get("api_token") != "[REDACTED]" {
		t.Errorf("expected [REDACTED], got %s", sanitized.Get("api_token"))
	}
	if sanitized.Get("normal_param") != "value" {
		t.Errorf("expected value, got %s", sanitized.Get("normal_param"))
	}
}
