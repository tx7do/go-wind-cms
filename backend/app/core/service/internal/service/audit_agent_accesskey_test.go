package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	accesskeyV1 "go-wind-cms/api/gen/go/access_key/service/v1"
)

func TestAgentDataHelpersAndStepError(t *testing.T) {
	if agentDataUint32(nil, "k") != 0 {
		t.Fatal("nil map should return 0")
	}
	data := map[string]any{
		"posFloat":  float64(7),
		"negFloat":  float64(-3),
		"zeroFloat": float64(0),
		"posStr":    " 42 ",
		"negStr":    "-5",
		"badStr":    "abc",
		"other":     true,
		"floatVal":  float64(0.75),
	}
	if got := agentDataUint32(data, "posFloat"); got != 7 {
		t.Fatalf("expected 7, got %d", got)
	}
	if got := agentDataUint32(data, "negFloat"); got != 0 {
		t.Fatalf("expected 0 for negFloat, got %d", got)
	}
	if got := agentDataUint32(data, "zeroFloat"); got != 0 {
		t.Fatalf("expected 0 for zeroFloat, got %d", got)
	}
	if got := agentDataUint32(data, "posStr"); got != 42 {
		t.Fatalf("expected 42 for posStr, got %d", got)
	}
	// Regression: negative numeric strings must clamp to 0 just like negative floats.
	if got := agentDataUint32(data, "negStr"); got != 0 {
		t.Fatalf("expected 0 for negStr, got %d", got)
	}
	if got := agentDataUint32(data, "badStr"); got != 0 {
		t.Fatalf("expected 0 for badStr, got %d", got)
	}
	if got := agentDataUint32(data, "other"); got != 0 {
		t.Fatalf("expected 0 for bool, got %d", got)
	}

	if got := agentDataInt(nil, "posFloat", 9); got != 9 {
		t.Fatalf("expected default 9 for nil map, got %d", got)
	}
	if got := agentDataInt(data, "posFloat", 9); got != 7 {
		t.Fatalf("expected 7, got %d", got)
	}
	if got := agentDataInt(data, "negFloat", 9); got != 9 {
		t.Fatalf("expected default 9 for non-positive float, got %d", got)
	}

	if _, ok := agentDataFloat(nil, "floatVal"); ok {
		t.Fatal("expected !ok for nil map")
	}
	if v, ok := agentDataFloat(data, "floatVal"); !ok || v != 0.75 {
		t.Fatalf("expected 0.75 ok=true, got %v %v", v, ok)
	}

	err := agentStepError(&agentGraphNode{ID: "n1", Type: "http"}, context.DeadlineExceeded)
	if !strings.Contains(err.Error(), "n1[http]") {
		t.Fatalf("unexpected step error format: %v", err)
	}
}

func TestDoHTTPForAgentSchemeValidationAndHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Custom") != "ok" {
			http.Error(w, "missing custom header", http.StatusBadRequest)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "missing json content type", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	svc := &AiAgentService{httpClient: srv.Client()}
	fn := svc.doHTTPForAgent()

	for _, bad := range []string{"file:///etc/passwd", "ftp://example.com/a", "gopher://127.0.0.1:70"} {
		if _, _, err := fn(context.Background(), &agentGraphNode{ID: "h1", Type: "http"}, "GET", bad, nil, ""); err == nil || !strings.Contains(err.Error(), "unsupported url scheme") {
			t.Fatalf("expected unsupported url scheme for %q, got %v", bad, err)
		}
	}

	status, body, err := fn(
		context.Background(),
		&agentGraphNode{ID: "h1", Type: "http"},
		"POST",
		srv.URL,
		map[string]string{
			"X-Custom":       "ok",
			"User-Agent":     "blocked",
			"Host":           "blocked.example",
			"Content-Length": "999",
		},
		`{"hello":"world"}`,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != http.StatusCreated || body != `{"ok":true}` {
		t.Fatalf("unexpected response: status=%d body=%q", status, body)
	}
}

func TestAccessKeyServiceParamGuards(t *testing.T) {
	svc := &AccessKeyService{log: testLogger()}

	if _, err := svc.IssueToken(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil IssueToken req")
	}
	if _, err := svc.IssueToken(context.Background(), &accesskeyV1.IssueTokenRequest{AccessKey: "ak"}); err == nil {
		t.Fatal("expected error for missing secret in IssueToken")
	}
	if _, err := svc.ResetSecret(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil ResetSecret req")
	}
	if _, err := svc.ResetSecret(context.Background(), &accesskeyV1.ResetAccessKeySecretRequest{Id: 0}); err == nil {
		t.Fatal("expected error for zero id in ResetSecret")
	}
}
