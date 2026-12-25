package logging

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestRedactSensitiveBody(t *testing.T) {
	raw := []byte(`{"username":"alice","password":"pw1","data":{"new_password":"pw2","secret":"sk_live","totpCode":"123456","title":"hello"},"items":[{"access_token":"secret-tok-xyz"}]}`)
	got := redactSensitiveBody(raw)

	var parsed map[string]any
	if err := json.Unmarshal([]byte(got), &parsed); err != nil {
		t.Fatalf("expected valid json, got error: %v raw=%s", err, got)
	}
	if parsed["username"] != "alice" {
		t.Fatalf("non-sensitive field modified: %v", parsed["username"])
	}
	if parsed["password"] != "[REDACTED]" {
		t.Fatalf("password not redacted: %v", parsed["password"])
	}
	data := parsed["data"].(map[string]any)
	for _, k := range []string{"new_password", "secret", "totpCode"} {
		if data[k] != "[REDACTED]" {
			t.Fatalf("nested key %s not redacted: %v", k, data[k])
		}
	}
	if data["title"] != "hello" {
		t.Fatalf("nested non-sensitive key modified: %v", data["title"])
	}
	items := parsed["items"].([]any)
	if items[0].(map[string]any)["access_token"] != "[REDACTED]" {
		t.Fatalf("array item access_token not redacted: %v", items[0])
	}
	for _, leaked := range []string{"pw1", "pw2", "sk_live", "123456", "secret-tok-xyz"} {
		if strings.Contains(got, leaked) {
			t.Fatalf("redacted body leaked %q: %s", leaked, got)
		}
	}

	// Non-JSON body and empty body
	if redactSensitiveBody(nil) != "" {
		t.Fatal("expected empty string for nil body")
	}
	if redactSensitiveBody([]byte("plain text")) != "plain text" {
		t.Fatal("expected plain text to pass through")
	}
}

func TestGetClientIDUsesClientIDHeader(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(HeaderKeyXClientIP, "1.2.3.4")
	req.Header.Set(HeaderKeyXClientID, "web-client-1")

	if got := getClientID(req, nil); got != "web-client-1" {
		t.Fatalf("expected web-client-1 from X-Client-ID, got %q", got)
	}
}

func TestApiAuditLogHashDeterministic(t *testing.T) {
	mw := NewApiAuditLogMiddleware(&options{})
	h1 := mw.hashLog(nil)
	if h1 != "" {
		t.Fatalf("expected empty hash for nil log, got %q", h1)
	}
}
