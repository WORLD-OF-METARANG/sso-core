package mysql

import "testing"

func TestQuoteIdentifier(t *testing.T) {
	got, err := QuoteIdentifier("2026_oauth_clients")
	if err != nil || got != "`2026_oauth_clients`" {
		t.Fatalf("quoted identifier = %q, error = %v", got, err)
	}
	for _, name := range []string{"", "oauth-clients", "schema.oauth_clients", "oauth`clients", "oauth clients"} {
		if _, err := QuoteIdentifier(name); err == nil {
			t.Errorf("accepted invalid identifier %q", name)
		}
	}
}
