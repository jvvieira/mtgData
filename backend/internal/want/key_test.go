package want

import "testing"

func TestCardKey(t *testing.T) {
	if got := CardKey("oracle-1", "lightning bolt", "Lightning Bolt"); got != "o:oracle-1" {
		t.Fatalf("got %q, want o:oracle-1", got)
	}
	if got := CardKey("", "lightning bolt", "Lightning Bolt"); got != "n:lightning bolt" {
		t.Fatalf("got %q, want n:lightning bolt", got)
	}
	if got := CardKey("", "", "Lightning Bolt"); got != "n:lightning bolt" {
		t.Fatalf("got %q, want n:lightning bolt", got)
	}
}
