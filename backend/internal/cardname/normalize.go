package cardname

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Key returns the canonical matching key for a card name: lowercase, Æ/æ
// expanded, accents removed, whitespace collapsed and trimmed.
func Key(name string) string {
	expanded := strings.NewReplacer("Æ", "Ae", "æ", "ae").Replace(name)
	decomposed := norm.NFD.String(strings.ToLower(expanded))

	var b strings.Builder
	b.Grow(len(decomposed))
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// FrontFace returns the name before the " // " separator, if present.
func FrontFace(name string) string {
	if i := strings.Index(name, " // "); i >= 0 {
		return strings.TrimSpace(name[:i])
	}
	return name
}

// LookupKeys returns the canonical key for the full name and, for split cards,
// the key for the front face too. Duplicate keys are dropped.
func LookupKeys(name string) []string {
	full := Key(name)
	front := Key(FrontFace(name))
	if front == full {
		return []string{full}
	}
	return []string{full, front}
}
