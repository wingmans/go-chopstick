package appdata

import "testing"

func TestPathUsesConfiguredRoot(t *testing.T) {
	t.Parallel()

	if got := Dir("/srv/chopstick").Path("cache", "filings"); got != "/srv/chopstick/cache/filings" {
		t.Fatalf("Path returned %q", got)
	}
}

func TestPathUsesDefaultRoot(t *testing.T) {
	t.Parallel()

	if got := Dir("").Path("polling.db"); got != "data/polling.db" {
		t.Fatalf("Path returned %q", got)
	}
}
