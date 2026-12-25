package service

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestSanitizeSQLForGuardrails(t *testing.T) {
	whitelist := map[string]string{
		"posts":             "posts",
		"post_translations": "post_translations",
	}
	tenantPattern := regexp.MustCompile(`(?i)\btenant_id\s*=\s*7\b`)

	// Empty / no SQL
	if _, err := sanitizeSQLFor("no sql here", whitelist, tenantPattern); err == nil {
		t.Fatal("expected error when no SQL is found")
	}

	// Non-SELECT rejected
	if _, err := sanitizeSQLFor("DELETE FROM posts WHERE tenant_id = 7", whitelist, tenantPattern); err == nil {
		t.Fatal("expected error for DELETE statement")
	}

	// Non-whitelisted table rejected
	if _, err := sanitizeSQLFor("SELECT * FROM sys_users WHERE tenant_id = 7", whitelist, tenantPattern); err == nil {
		t.Fatal("expected error for non-whitelisted table")
	}

	// Missing mandatory tenant_id rejected
	if _, err := sanitizeSQLFor("SELECT id FROM posts LIMIT 10", whitelist, tenantPattern); err == nil {
		t.Fatal("expected error when tenant_id filter is missing")
	}

	// Missing LIMIT gets wrapped with aiQueryRowLimit
	got, err := sanitizeSQLFor("SELECT id FROM posts WHERE tenant_id = 7", whitelist, tenantPattern)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(got, fmt.Sprintf("LIMIT %d", aiQueryRowLimit)) {
		t.Fatalf("expected wrapped LIMIT %d, got %q", aiQueryRowLimit, got)
	}

	// Oversized LIMIT gets clamped
	got, err = sanitizeSQLFor("SELECT id FROM posts WHERE tenant_id = 7 LIMIT 999999", whitelist, tenantPattern)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(got, fmt.Sprintf("LIMIT %d", aiQueryRowLimit)) {
		t.Fatalf("expected clamped LIMIT %d, got %q", aiQueryRowLimit, got)
	}

	// Valid query within LIMIT preserved
	got, err = sanitizeSQLFor("SELECT id FROM posts WHERE tenant_id = 7 LIMIT 10", whitelist, tenantPattern)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(got, "LIMIT 10") {
		t.Fatalf("expected LIMIT 10 preserved, got %q", got)
	}
}
