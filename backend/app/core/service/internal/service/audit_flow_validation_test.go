package service

import (
	"testing"
)

func TestFlowValidateActionsURLAndConstraints(t *testing.T) {
	svc := &FlowService{}

	// Valid webhook & http actions
	valid := `[
		{"type":"webhook","url":"https://hooks.example.com/cms"},
		{"type":"http","url":"https://api.example.com/cb","method":"POST","headers":{"X-Test":"1"},"body":"{\"ok\":true}"},
		{"type":"notification","title":"Hi","content":"Body","target_user_ids":[1]},
		{"type":"delay","seconds":60}
	]`
	if err := svc.validateActions(valid); err != nil {
		t.Fatalf("expected valid actions to pass, got %v", err)
	}

	// Reject non-http(s) schemes and userinfo in webhook/http URLs
	badCases := []struct {
		name string
		json string
	}{
		{"webhook file scheme", `[{"type":"webhook","url":"file:///etc/passwd"}]`},
		{"webhook userinfo", `[{"type":"webhook","url":"https://user:pass@example.com/hook"}]`},
		{"http gopher scheme", `[{"type":"http","url":"gopher://127.0.0.1:6379/_INFO"}]`},
		{"http invalid method", `[{"type":"http","url":"https://example.com","method":"DELETE"}]`},
		{"delay out of range", `[{"type":"delay","seconds":0}]`},
		{"unsupported action", `[{"type":"exec","url":"https://example.com"}]`},
		{"empty actions", `   `},
	}
	for _, tc := range badCases {
		if err := svc.validateActions(tc.json); err == nil {
			t.Fatalf("%s: expected validation error, got nil", tc.name)
		}
	}
}
