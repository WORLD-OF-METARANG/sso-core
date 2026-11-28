package httpapi

import "testing"

func TestCanonicalBrowserOrigin(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"https://DEV.example.com:443", "https://dev.example.com:443"},
		{"https://dev.example.com", "https://dev.example.com:443"},
		{"http://dev.example.com", "http://dev.example.com:80"},
		{"https://dev.example.com:444", "https://dev.example.com:444"},
		{"https://[::1]", "https://[::1]:443"},
		{"https://::1:443", ""},
		{"https://dev.example.com:", ""},
		{"https://dev.example.com:65536", ""},
		{"https://dev.example.com/", ""},
		{"https://dev.example.com/?", ""},
		{"https://dev.example.com#", ""},
		{"https://user@dev.example.com", ""},
		{"https://dev.example.com https://other.example", ""},
		{"null", ""},
		{"", ""},
	} {
		if got := canonicalOrigin(tc.raw); got != tc.want {
			t.Errorf("canonicalOrigin(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
