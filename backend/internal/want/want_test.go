package want

import (
	"testing"

	"jvvieira-mtgdata/internal/domain"
)

func TestForDeckAggregatesOwnedAcrossLocations(t *testing.T) {
	deck := domain.Deck{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{{NameEN: "Lightning Bolt", NameKey: "lightning bolt", Quantity: 4, Section: "mainboard"}}}
	items := []domain.InventoryItem{
		{ID: "i1", LocationID: "a", NameEn: "Lightning Bolt", NameKey: "lightning bolt", Quantity: 2},
		{ID: "i2", LocationID: "b", NameEn: "Lightning Bolt", NameKey: "lightning bolt", Quantity: 1},
	}
	rows := ForDeck(deck, items, false)
	if len(rows) != 1 {
		t.Fatalf("len(rows) = %d, want 1", len(rows))
	}
	r := rows[0]
	if r.Needed != 4 || r.Owned != 3 || r.Missing != 1 {
		t.Fatalf("row = %+v, want needed 4 owned 3 missing 1", r)
	}
}

func TestForDeckCountsAnyPrinting(t *testing.T) {
	deck := domain.Deck{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{{NameEN: "Opt", NameKey: "opt", Quantity: 2, Section: "mainboard"}}}
	items := []domain.InventoryItem{
		{ID: "i1", SetCode: "dom", NameEn: "Opt", NameKey: "opt", Quantity: 1},
		{ID: "i2", SetCode: "inv", NameEn: "Opt", NameKey: "opt", Quantity: 1},
	}
	rows := ForDeck(deck, items, false)
	if len(rows) != 1 || rows[0].Owned != 2 || rows[0].Missing != 0 {
		t.Fatalf("rows = %+v", rows)
	}
}

func TestBasicsExcludedByDefaultAndIncludedWhenAsked(t *testing.T) {
	deck := domain.Deck{ID: "d1", Name: "D", Pool: "shared", Cards: []domain.DeckCard{
		{NameEN: "Plains", NameKey: "plains", Quantity: 2, Section: "mainboard"},
		{NameEN: "Opt", NameKey: "opt", Quantity: 1, Section: "mainboard"},
	}}
	items := []domain.InventoryItem{{NameEn: "Opt", NameKey: "opt", Quantity: 1}}
	rows := ForDeck(deck, items, false)
	if len(rows) != 1 || rows[0].NameEN != "Opt" {
		t.Fatalf("rows (no basics) = %+v, want only Opt", rows)
	}
	rows = ForDeck(deck, items, true)
	if len(rows) != 2 {
		t.Fatalf("rows (with basics) = %+v, want 2 rows", rows)
	}
}

func TestIsBasicAndIsToken(t *testing.T) {
	if !IsBasic("Snow-Covered Island", "") {
		t.Error("snow-covered island should be basic")
	}
	if !IsBasic("Island", "Basic Land — Island") {
		t.Error("basic land type line should be basic")
	}
	if IsBasic("Opt", "Instant") {
		t.Error("opt is not basic")
	}
	if !IsToken("Token Creature — Soldier", "") {
		t.Error("token type line should be token")
	}
	if !IsToken("", "Innistrad (Tokens)") {
		t.Error("token set name should be token")
	}
	if IsToken("Creature — Human", "Innistrad") {
		t.Error("normal card should not be token")
	}
}
