package enrich

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/scryfall"
	"jvvieira-mtgdata/internal/store"
)

type fakeClient struct {
	bySetNumber map[string]scryfall.Card
	byName      map[string]scryfall.Card
	err         error
	calls       int
}

func (f *fakeClient) Autocomplete(ctx context.Context, q string) ([]string, error) { return nil, nil }
func (f *fakeClient) Search(ctx context.Context, q string) ([]scryfall.Card, error) {
	return nil, nil
}
func (f *fakeClient) CardBySetNumber(ctx context.Context, set, number string) (scryfall.Card, error) {
	f.calls++
	if f.err != nil {
		return scryfall.Card{}, f.err
	}
	k := strings.ToLower(set) + ":" + number
	c, ok := f.bySetNumber[k]
	if !ok {
		return scryfall.Card{}, &scryfall.NotFoundError{Query: k}
	}
	return c, nil
}
func (f *fakeClient) CardByName(ctx context.Context, name string) (scryfall.Card, error) {
	f.calls++
	if f.err != nil {
		return scryfall.Card{}, f.err
	}
	c, ok := f.byName[name]
	if !ok {
		return scryfall.Card{}, &scryfall.NotFoundError{Query: name}
	}
	return c, nil
}

func floatPtr(v float64) *float64 { return &v }

func TestEnrichInventoryFillsCMCColorsImages(t *testing.T) {
	dir := t.TempDir()
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	wishes := store.New[domain.WishList](filepath.Join(dir, "wishlists.json"))
	if err := items.Update(func([]domain.InventoryItem) ([]domain.InventoryItem, error) {
		return []domain.InventoryItem{{
			ID: "i1", LocationID: "l1", NameEn: "Architects of Will", NamePt: "Arquitetos da Vontade",
			SetCode: "ARB", CollectorNumber: "17", Quantity: 1, NameKey: "architectsofwill",
		}}, nil
	}); err != nil {
		t.Fatal(err)
	}
	fc := &fakeClient{bySetNumber: map[string]scryfall.Card{
		"arb:17": {Name: "Architects of Will", Set: "arb", CollectorNumber: "17", CMC: 4, Colors: []string{"U", "B", "R"}, Rarity: "common", TypeLine: "Artifact Creature — Human Wizard", ImageThumb: "https://img/s.jpg", ImageGrid: "https://img/n.jpg"},
	}}
	svc := New(items, decks, wishes, fc)
	enriched, remaining, err := svc.EnrichInventory(context.Background())
	if err != nil {
		t.Fatalf("EnrichInventory: %v", err)
	}
	if enriched != 1 || remaining != 0 {
		t.Fatalf("enriched=%d remaining=%d", enriched, remaining)
	}
	got, _ := items.Read()
	it := got[0]
	if !it.Enriched {
		t.Fatal("expected enriched")
	}
	if it.CMC == nil || *it.CMC != 4 {
		t.Fatalf("cmc=%v", it.CMC)
	}
	if len(it.Colors) != 3 || it.Colors[0] != "U" {
		t.Fatalf("colors=%v", it.Colors)
	}
	if it.ImageSmall != "https://img/s.jpg" || it.ImageNormal != "https://img/n.jpg" {
		t.Fatalf("images=%q %q", it.ImageSmall, it.ImageNormal)
	}
	if it.NameEn != "Architects of Will" || it.NameKey != "architects of will" {
		t.Fatalf("name=%q key=%q", it.NameEn, it.NameKey)
	}
	if it.Rarity != "common" || it.TypeLine == "" {
		t.Fatalf("rarity=%q type=%q", it.Rarity, it.TypeLine)
	}
}

func TestEnrichInventoryKeepsPendingOnFailure(t *testing.T) {
	dir := t.TempDir()
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	wishes := store.New[domain.WishList](filepath.Join(dir, "wishlists.json"))
	if err := items.Update(func([]domain.InventoryItem) ([]domain.InventoryItem, error) {
		return []domain.InventoryItem{
			{ID: "i1", LocationID: "l1", NameEn: "Good", SetCode: "arb", CollectorNumber: "17", Quantity: 1, NameKey: "good"},
			{ID: "i2", LocationID: "l1", NameEn: "Bad", SetCode: "xxx", CollectorNumber: "99", Quantity: 1, NameKey: "bad"},
		}, nil
	}); err != nil {
		t.Fatal(err)
	}
	fc := &fakeClient{
		bySetNumber: map[string]scryfall.Card{
			"arb:17": {Name: "Good", Set: "arb", CollectorNumber: "17", CMC: 1, Colors: []string{"G"}, ImageThumb: "s", ImageGrid: "n"},
		},
		// xxx:99 will return not found
	}
	svc := New(items, decks, wishes, fc)
	enriched, remaining, err := svc.EnrichInventory(context.Background())
	if err != nil {
		t.Fatalf("EnrichInventory: %v", err)
	}
	if enriched != 1 || remaining != 1 {
		t.Fatalf("enriched=%d remaining=%d", enriched, remaining)
	}
	got, _ := items.Read()
	var good, bad domain.InventoryItem
	for _, it := range got {
		if it.ID == "i1" {
			good = it
		}
		if it.ID == "i2" {
			bad = it
		}
	}
	if !good.Enriched {
		t.Fatal("good should be enriched")
	}
	if bad.Enriched {
		t.Fatal("bad should remain pending")
	}
	if bad.NameEn != "Bad" {
		t.Fatalf("bad name lost: %q", bad.NameEn)
	}
}

func TestResolveDeckAndWishCardsSetsImages(t *testing.T) {
	dir := t.TempDir()
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	wishes := store.New[domain.WishList](filepath.Join(dir, "wishlists.json"))
	if err := decks.Update(func([]domain.Deck) ([]domain.Deck, error) {
		return []domain.Deck{{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{{ID: "c1", NameEN: "Plains", NameKey: "plains", Quantity: 2, Section: "mainboard"}}}}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := wishes.Update(func([]domain.WishList) ([]domain.WishList, error) {
		return []domain.WishList{{ID: "w1", Name: "W", Cards: []domain.WishCard{{ID: "wc1", NameEN: "Plains", NameKey: "plains", Quantity: 1}}}}, nil
	}); err != nil {
		t.Fatal(err)
	}
	fc := &fakeClient{byName: map[string]scryfall.Card{
		"Plains": {Name: "Plains", Set: "lea", CollectorNumber: "1", CMC: 0, Colors: []string{}, TypeLine: "Basic Land — Plains", ImageThumb: "https://img/plains.jpg", ImageGrid: "https://img/plains-n.jpg"},
	}}
	svc := New(items, decks, wishes, fc)
	dr, drem, err := svc.ResolveDeckCards(context.Background())
	if err != nil {
		t.Fatalf("ResolveDeckCards: %v", err)
	}
	if dr != 1 || drem != 0 {
		t.Fatalf("deck resolved=%d remaining=%d", dr, drem)
	}
	wr, wrem, err := svc.ResolveWishCards(context.Background())
	if err != nil {
		t.Fatalf("ResolveWishCards: %v", err)
	}
	if wr != 1 || wrem != 0 {
		t.Fatalf("wish resolved=%d remaining=%d", wr, wrem)
	}
	gotDecks, _ := decks.Read()
	if gotDecks[0].Cards[0].ImageSmall != "https://img/plains.jpg" {
		t.Fatalf("deck image=%q", gotDecks[0].Cards[0].ImageSmall)
	}
	if gotDecks[0].Cards[0].NameEN != "Plains" {
		t.Fatalf("deck name=%q", gotDecks[0].Cards[0].NameEN)
	}
	gotWishes, _ := wishes.Read()
	if gotWishes[0].Cards[0].ImageSmall != "https://img/plains.jpg" {
		t.Fatalf("wish image=%q", gotWishes[0].Cards[0].ImageSmall)
	}
	_ = errors.New // keep import if unused guard changes
}

func TestEnrichInventorySavesAndBackfillsFaceImages(t *testing.T) {
	dir := t.TempDir()
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	wishes := store.New[domain.WishList](filepath.Join(dir, "wishlists.json"))
	_ = items.Update(func([]domain.InventoryItem) ([]domain.InventoryItem, error) {
		return []domain.InventoryItem{
			{ID: "i1", LocationID: "l1", NameEn: "Cecil, Dark Knight // Cecil, Redeemed Paladin", SetCode: "fin", CollectorNumber: "91", Quantity: 1, NameKey: "cecil"},
			{ID: "i2", LocationID: "l1", NameEn: "Old DFC // Back", SetCode: "fin", CollectorNumber: "92", Quantity: 1, NameKey: "old dfc",
				Enriched: true, ImageSmall: "s", ImageNormal: "n", TypeLine: "Creature // Creature", CMC: floatPtr(1), ScryfallID: "old-id", OracleID: "old-oracle"},
		}, nil
	})
	card := scryfall.Card{
		ID: "print-1", OracleID: "oracle-1", Name: "Cecil, Dark Knight // Cecil, Redeemed Paladin",
		Set: "fin", CollectorNumber: "91", CMC: 1, TypeLine: "Legendary Creature — Human Knight // Legendary Creature — Human Knight",
		ImageThumb: "s", ImageGrid: "n", FaceImages: []string{"https://img/front.jpg", "https://img/back.jpg"},
	}
	fc := &fakeClient{bySetNumber: map[string]scryfall.Card{
		"fin:91": card,
		"fin:92": {FaceImages: []string{"https://img/old-front.jpg", "https://img/old-back.jpg"}},
	}}
	svc := New(items, decks, wishes, fc)
	enriched, remaining, err := svc.EnrichInventory(context.Background())
	if err != nil {
		t.Fatalf("EnrichInventory: %v", err)
	}
	if enriched != 2 || remaining != 0 {
		t.Fatalf("enriched=%d remaining=%d", enriched, remaining)
	}
	got, _ := items.Read()
	for _, it := range got {
		if len(it.FaceImages) != 2 {
			t.Fatalf("item %s faceImages=%v", it.ID, it.FaceImages)
		}
	}
	if got[1].ScryfallID != "old-id" {
		t.Fatalf("backfill overwrote enriched item: %+v", got[1])
	}
}

func TestEnrichmentBackfillsMissingIdsOnCompleteLegacyRecords(t *testing.T) {
	dir := t.TempDir()
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	wishes := store.New[domain.WishList](filepath.Join(dir, "wishlists.json"))
	_ = items.Update(func([]domain.InventoryItem) ([]domain.InventoryItem, error) {
		return []domain.InventoryItem{{
			ID: "i1", LocationID: "l1", NameEn: "Lightning Bolt", NameKey: "lightning bolt",
			SetCode: "lea", CollectorNumber: "161", Quantity: 1,
			Enriched: true, ImageSmall: "s", TypeLine: "Instant", CMC: floatPtr(1),
		}}, nil
	})
	_ = decks.Update(func([]domain.Deck) ([]domain.Deck, error) {
		return []domain.Deck{{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{{
			ID: "c1", NameEN: "Lightning Bolt", NameKey: "lightning bolt", Quantity: 1,
			ImageSmall: "s", TypeLine: "Instant", CMC: floatPtr(1),
		}}}}, nil
	})
	_ = wishes.Update(func([]domain.WishList) ([]domain.WishList, error) {
		return []domain.WishList{{ID: "w1", Name: "W", Cards: []domain.WishCard{{
			ID: "c2", NameEN: "Lightning Bolt", NameKey: "lightning bolt", Quantity: 1,
			ImageSmall: "s", TypeLine: "Instant", CMC: floatPtr(1),
		}}}}, nil
	})
	card := scryfall.Card{
		ID: "print-1", OracleID: "oracle-1", Name: "Lightning Bolt",
		Set: "lea", CollectorNumber: "161", CMC: 1, TypeLine: "Instant", ImageThumb: "s",
	}
	fc := &fakeClient{
		bySetNumber: map[string]scryfall.Card{"lea:161": card},
		byName:      map[string]scryfall.Card{"Lightning Bolt": card},
	}
	svc := New(items, decks, wishes, fc)
	enriched, _, err := svc.EnrichInventory(context.Background())
	if err != nil || enriched != 1 {
		t.Fatalf("EnrichInventory: enriched=%d err=%v", enriched, err)
	}
	decksResolved, _, err := svc.ResolveDeckCards(context.Background())
	if err != nil || decksResolved != 1 {
		t.Fatalf("ResolveDeckCards: resolved=%d err=%v", decksResolved, err)
	}
	wishesResolved, _, err := svc.ResolveWishCards(context.Background())
	if err != nil || wishesResolved != 1 {
		t.Fatalf("ResolveWishCards: resolved=%d err=%v", wishesResolved, err)
	}
	gotItems, _ := items.Read()
	gotDecks, _ := decks.Read()
	gotWishes, _ := wishes.Read()
	if gotItems[0].ScryfallID != "print-1" || gotItems[0].OracleID != "oracle-1" {
		t.Fatalf("item = %+v", gotItems[0])
	}
	dc := gotDecks[0].Cards[0]
	wc := gotWishes[0].Cards[0]
	if dc.ScryfallID != "print-1" || dc.OracleID != "oracle-1" || dc.SetCode != "lea" || dc.CollectorNumber != "161" {
		t.Fatalf("deck card = %+v", dc)
	}
	if wc.ScryfallID != "print-1" || wc.OracleID != "oracle-1" || wc.SetCode != "lea" || wc.CollectorNumber != "161" {
		t.Fatalf("wish card = %+v", wc)
	}
}
