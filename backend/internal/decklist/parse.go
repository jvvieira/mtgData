package decklist

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"

	"jvvieira-mtgdata/internal/cardname"
	"jvvieira-mtgdata/internal/domain"
)

var (
	lineRE  = regexp.MustCompile(`^\s*(\d+)[xX]?\s+(.+?)\s*$`)
	trailRE = regexp.MustCompile(`\s+(?:\([A-Za-z0-9]+\)\s+\S+|\[[A-Za-z0-9]+\](?:\s+\S+)?|\*[A-Za-z]+\*)\s*$`)
)

// Parse reads a deck list in plain text (Moxfield/MTGGoldfish/MTGTop8 styles).
// It returns the counted cards, warnings for lines it could not interpret, and
// a hard error only for internal failures.
func Parse(text string) ([]domain.DeckCard, []string, error) {
	var (
		cards    []domain.DeckCard
		warnings []string
		index    = map[string]int{} // nameKey+"|"+section -> position
		section  = "mainboard"
		ignore   bool
	)

	scanner := bufio.NewScanner(strings.NewReader(text))
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		raw := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\uFEFF"))
		if raw == "" || strings.HasPrefix(raw, "//") || strings.HasPrefix(raw, "#") {
			continue
		}

		if sec, ok := headerSection(raw); ok {
			section = sec
			ignore = sec == "maybeboard" || sec == "considering" || sec == "about"
			continue
		}
		if ignore {
			continue
		}

		m := lineRE.FindStringSubmatch(raw)
		if m == nil {
			// Plain name with no quantity: warn and skip (can't guess quantity).
			// Also skip obvious metadata lines like "Name: X".
			if strings.Contains(raw, ":") {
				continue
			}
			warnings = append(warnings, fmt.Sprintf("line %d: missing quantity: %q", lineNo, raw))
			continue
		}

		qty := atoi(m[1])
		if qty < 1 {
			warnings = append(warnings, fmt.Sprintf("line %d: invalid quantity %q", lineNo, m[1]))
			continue
		}

		name := cleanName(m[2])
		if name == "" {
			warnings = append(warnings, fmt.Sprintf("line %d: empty card name", lineNo))
			continue
		}
		nameKey := cardname.Key(name)
		k := nameKey + "|" + section
		if pos, ok := index[k]; ok {
			cards[pos].Quantity += qty
			continue
		}
		index[k] = len(cards)
		cards = append(cards, domain.DeckCard{
			NameEN:   name,
			NameKey:  nameKey,
			Quantity: qty,
			Section:  section,
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, err
	}
	if warnings == nil {
		warnings = []string{}
	}
	return cards, warnings, nil
}

func headerSection(line string) (string, bool) {
	lower := strings.ToLower(strings.TrimSpace(line))
	// accept "Commander:", "Deck (60)", etc.
	lower = strings.TrimSuffix(lower, ":")
	if i := strings.IndexAny(lower, " ("); i >= 0 {
		// keep single-word headers like "Deck (60)"
		head := lower[:i]
		rest := strings.TrimSpace(lower[i:])
		if rest == "" || strings.HasPrefix(rest, "(") {
			lower = head
		}
	}
	switch lower {
	case "commander":
		return "commander", true
	case "deck", "mainboard", "main", "maindeck":
		return "mainboard", true
	case "sideboard":
		return "sideboard", true
	case "maybeboard":
		return "maybeboard", true
	case "considering":
		return "considering", true
	case "about":
		return "about", true
	default:
		return "", false
	}
}

func cleanName(name string) string {
	name = strings.TrimSpace(name)
	// Repeatedly strip known export suffixes from the end.
	for {
		stripped := trailRE.ReplaceAllString(name, "")
		if stripped == name {
			break
		}
		name = strings.TrimSpace(stripped)
	}
	return name
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return -1
		}
		n = n*10 + int(r-'0')
	}
	return n
}
