package decklist

import (
	"reflect"
	"testing"

	"jvvieira-mtgdata/internal/domain"
)

func names(cards []domain.DeckCard) []string {
	out := make([]string, len(cards))
	for i, c := range cards {
		out[i] = c.NameEN
	}
	return out
}

func TestParsesMoxfieldExport(t *testing.T) {
	cards, warnings, err := Parse("1 Atraxa, Praetors' Voice (ONE) 195\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v, want none", warnings)
	}
	if len(cards) != 1 {
		t.Fatalf("len(cards) = %d, want 1", len(cards))
	}
	c := cards[0]
	if c.Quantity != 1 || c.NameEN != "Atraxa, Praetors' Voice" || c.Section != "mainboard" {
		t.Errorf("card = %+v, want qty 1 name %q section mainboard", c, "Atraxa, Praetors' Voice")
	}
	if c.NameKey != "atraxa, praetors' voice" {
		t.Errorf("NameKey = %q, want %q", c.NameKey, "atraxa, praetors' voice")
	}
}

func TestSectionHandling(t *testing.T) {
	text := "Commander\n1 Atraxa, Praetors' Voice\n\nDeck\n2 Island\n\nSideboard\n1 Negate\n\nMaybeboard\n1 Sol Ring\n\nConsidering\n1 Rhystic Study\n"
	cards, _, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []struct {
		name    string
		section string
	}{
		{"Atraxa, Praetors' Voice", "commander"},
		{"Island", "mainboard"},
		{"Negate", "sideboard"},
	}
	if len(cards) != len(want) {
		t.Fatalf("cards = %+v, want %d cards", cards, len(want))
	}
	for i, w := range want {
		if cards[i].NameEN != w.name || cards[i].Section != w.section {
			t.Errorf("cards[%d] = %+v, want name %q section %q", i, cards[i], w.name, w.section)
		}
	}
}

func TestSumsDuplicateNames(t *testing.T) {
	cards, _, err := Parse("4 Lightning Bolt\n4 Lightning Bolt\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(cards) != 1 || cards[0].Quantity != 8 {
		t.Fatalf("cards = %+v, want one Lightning Bolt qty 8", cards)
	}
}

func TestIgnoresBlankAndCommentLines(t *testing.T) {
	text := "// comment\n\nAbout\nName: Test\n\nDeck\n4 Lightning Bolt\n"
	cards, _, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !reflect.DeepEqual(names(cards), []string{"Lightning Bolt"}) {
		t.Fatalf("names = %v, want [Lightning Bolt]", names(cards))
	}
}

func TestNoQuantityLineIsWarning(t *testing.T) {
	cards, warnings, err := Parse("Lightning Bolt\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(cards) != 0 {
		t.Fatalf("cards = %+v, want none", cards)
	}
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want 1 warning", warnings)
	}
}

func TestStripsSetAndFoilMarkers(t *testing.T) {
	cards, _, err := Parse("1x Opt (DOM) 60 *F*\n2 Counterspell [MH2] 267\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []string{"Opt", "Counterspell"}
	if !reflect.DeepEqual(names(cards), want) {
		t.Fatalf("names = %v, want %v", names(cards), want)
	}
}
