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

func TestExclusiveDecksSumDemand(t *testing.T) {
	decks := []domain.Deck{
		{ID: "d1", Name: "A", Pool: "exclusive", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 1, Section: "mainboard"}}},
		{ID: "d2", Name: "B", Pool: "exclusive", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 1, Section: "mainboard"}}},
	}
	items := []domain.InventoryItem{{NameEn: "Bolt", NameKey: "bolt", Quantity: 1}}
	rows := General(decks, items, false)
	if len(rows) != 1 {
		t.Fatalf("rows=%+v", rows)
	}
	if rows[0].Needed != 2 || rows[0].Owned != 1 || rows[0].Missing != 1 {
		t.Fatalf("row=%+v", rows[0])
	}
}

func TestSharedDecksCountMaxOnce(t *testing.T) {
	decks := []domain.Deck{
		{ID: "d1", Name: "A", Pool: "shared", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 1, Section: "mainboard"}}},
		{ID: "d2", Name: "B", Pool: "shared", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 2, Section: "mainboard"}}},
	}
	items := []domain.InventoryItem{{NameEn: "Bolt", NameKey: "bolt", Quantity: 1}}
	rows := General(decks, items, false)
	if len(rows) != 1 || rows[0].Needed != 2 || rows[0].Missing != 1 {
		t.Fatalf("rows=%+v", rows)
	}
}

func TestMixedPoolSumsExclusivePlusSharedMax(t *testing.T) {
	decks := []domain.Deck{
		{ID: "d1", Name: "Ex", Pool: "exclusive", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 1, Section: "mainboard"}}},
		{ID: "d2", Name: "Sh1", Pool: "shared", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 2, Section: "mainboard"}}},
		{ID: "d3", Name: "Sh2", Pool: "shared", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 1, Section: "mainboard"}}},
	}
	rows := General(decks, nil, false)
	if len(rows) != 1 || rows[0].Needed != 3 || rows[0].Missing != 3 {
		t.Fatalf("rows=%+v", rows)
	}
}

func TestRowsListUsingDecks(t *testing.T) {
	decks := []domain.Deck{
		{ID: "d1", Name: "Ex", Pool: "exclusive", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 1, Section: "mainboard"}}},
		{ID: "d2", Name: "Sh", Pool: "shared", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 1, Section: "mainboard"}}},
	}
	rows := General(decks, nil, false)
	if len(rows) != 1 || len(rows[0].Decks) != 2 {
		t.Fatalf("rows=%+v", rows)
	}
	if rows[0].Decks[0].ID != "d1" || rows[0].Decks[0].Pool != "exclusive" {
		t.Fatalf("deck0=%+v", rows[0].Decks[0])
	}
	if rows[0].Decks[1].ID != "d2" || rows[0].Decks[1].Pool != "shared" {
		t.Fatalf("deck1=%+v", rows[0].Decks[1])
	}
}

func TestForDeckSeparatesDifferentOracleIdsWithSameName(t *testing.T) {
	deck := domain.Deck{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{
		{NameEN: "Fire // Ice", NameKey: "fire // ice", OracleID: "oracle-fire-ice", Quantity: 1},
		{NameEN: "Fire // Ice", NameKey: "fire // ice", OracleID: "oracle-other", Quantity: 1},
	}}
	items := []domain.InventoryItem{
		{NameEn: "Fire // Ice", NameKey: "fire // ice", OracleID: "oracle-fire-ice", Quantity: 1},
	}
	rows := ForDeck(deck, items, false)
	if len(rows) != 2 {
		t.Fatalf("len(rows) = %d, want 2 (%+v)", len(rows), rows)
	}
}

func TestForDeckCountsAnyEditionByOracleID(t *testing.T) {
	deck := domain.Deck{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{
		{NameEN: "Lightning Bolt", NameKey: "lightning bolt", OracleID: "oracle-bolt", ScryfallID: "print-msc", SetCode: "msc", Quantity: 2},
	}}
	items := []domain.InventoryItem{
		{NameEn: "Lightning Bolt", NameKey: "lightning bolt", OracleID: "oracle-bolt", ScryfallID: "print-lea", SetCode: "lea", Quantity: 1},
		{NameEn: "Lightning Bolt", NameKey: "lightning bolt", OracleID: "oracle-bolt", ScryfallID: "print-m10", SetCode: "m10", Quantity: 1},
	}
	rows := ForDeck(deck, items, false)
	if len(rows) != 1 || rows[0].Owned != 2 || rows[0].Missing != 0 {
		t.Fatalf("rows = %+v, want owned 2 missing 0", rows)
	}
}

func TestForDeckLegacyNameKeyFallback(t *testing.T) {
	deck := domain.Deck{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{
		{NameEN: "Opt", NameKey: "opt", Quantity: 2},
	}}
	items := []domain.InventoryItem{{NameEn: "Opt", NameKey: "opt", Quantity: 1}}
	rows := ForDeck(deck, items, false)
	if len(rows) != 1 || rows[0].Owned != 1 || rows[0].Missing != 1 {
		t.Fatalf("rows = %+v, want owned 1 missing 1", rows)
	}
}

func TestForDeckMatchesMixedOracleAndLegacyRecords(t *testing.T) {
	// Deck card has oracleId (resolved), inventory is legacy (no oracleId) -> should count.
	deck := domain.Deck{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{
		{NameEN: "Lightning Bolt", NameKey: "lightning bolt", OracleID: "oracle-bolt", Quantity: 2},
	}}
	items := []domain.InventoryItem{
		{NameEn: "Lightning Bolt", NameKey: "lightning bolt", Quantity: 1},
	}
	rows := ForDeck(deck, items, false)
	if len(rows) != 1 || rows[0].Owned != 1 || rows[0].Missing != 1 {
		t.Fatalf("rows = %+v, want owned 1 missing 1", rows)
	}

	// Inventory has oracleId (newly added), deck card is legacy (no oracleId) -> should count.
	deck2 := domain.Deck{ID: "d2", Name: "D2", Pool: "exclusive", Cards: []domain.DeckCard{
		{NameEN: "Lightning Bolt", NameKey: "lightning bolt", Quantity: 2},
	}}
	items2 := []domain.InventoryItem{
		{NameEn: "Lightning Bolt", NameKey: "lightning bolt", OracleID: "oracle-bolt", Quantity: 1},
	}
	rows2 := ForDeck(deck2, items2, false)
	if len(rows2) != 1 || rows2[0].Owned != 1 || rows2[0].Missing != 1 {
		t.Fatalf("rows2 = %+v, want owned 1 missing 1", rows2)
	}
}

func TestForDeckIncludesTypeLineAndSetCode(t *testing.T) {
	deck := domain.Deck{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{
		{NameEN: "Gingerbread Cabin", NameKey: "gingerbread cabin", TypeLine: "Artifact Land", SetCode: "eld", Quantity: 1},
	}}
	rows := ForDeck(deck, nil, false)
	if len(rows) != 1 {
		t.Fatalf("len(rows) = %d, want 1", len(rows))
	}
	if rows[0].TypeLine != "Artifact Land" || rows[0].SetCode != "eld" {
		t.Fatalf("row = %+v, want typeLine 'Artifact Land' and setCode 'eld'", rows[0])
	}
}

func TestGeneralIncludesTypeLineAndSetCode(t *testing.T) {
	decks := []domain.Deck{
		{ID: "d1", Name: "A", Pool: "exclusive", Cards: []domain.DeckCard{{NameEN: "Opt", NameKey: "opt", TypeLine: "Instant", SetCode: "dom", Quantity: 1}}},
	}
	rows := General(decks, nil, false)
	if len(rows) != 1 {
		t.Fatalf("len(rows) = %d, want 1", len(rows))
	}
	if rows[0].TypeLine != "Instant" || rows[0].SetCode != "dom" {
		t.Fatalf("row = %+v, want typeLine 'Instant' and setCode 'dom'", rows[0])
	}
}
