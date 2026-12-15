package cardname

import (
	"reflect"
	"testing"
)

func TestKeyNormalizesTable(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Æther Vial", "aether vial"},
		{"  Fire // Ice ", "fire // ice"},
		{"Lim-Dûl's Vault", "lim-dul's vault"},
		{"Éowyn", "eowyn"},
	}
	for _, tc := range cases {
		if got := Key(tc.in); got != tc.want {
			t.Errorf("Key(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFrontFace(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Delver of Secrets // Insectile Aberration", "Delver of Secrets"},
		{"Lightning Bolt", "Lightning Bolt"},
	}
	for _, tc := range cases {
		if got := FrontFace(tc.in); got != tc.want {
			t.Errorf("FrontFace(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLookupKeysFallsBackToFrontFace(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{
			"Delver of Secrets // Insectile Aberration",
			[]string{"delver of secrets // insectile aberration", "delver of secrets"},
		},
		{"Lightning Bolt", []string{"lightning bolt"}},
	}
	for _, tc := range cases {
		if got := LookupKeys(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("LookupKeys(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
