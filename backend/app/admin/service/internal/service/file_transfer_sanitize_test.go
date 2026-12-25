package service

import "testing"

func TestSanitizeUploadDir(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"/2026/01/", "2026/01"},
		{"../../backups/gowind-cms", "backups/gowind-cms"},
		{`a\..\b\.\c`, "a/b/c"},
		{"./../.", ""},
	}
	for _, tc := range cases {
		if got := sanitizeUploadDir(tc.in); got != tc.want {
			t.Fatalf("sanitizeUploadDir(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
