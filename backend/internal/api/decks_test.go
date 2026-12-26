package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/scryfall"
	"jvvieira-mtgdata/internal/store"
)

type deckTestEnv struct {
	*testEnv
	decks *store.File[domain.Deck]
}

func newDeckTestEnv(t *testing.T) *deckTestEnv {
	t.Helper()
	dir := t.TempDir()
	locations := store.New[domain.Location](filepath.Join(dir, "locations.json"))
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	env := &testEnv{
		router:    NewRouter(&Handlers{Locations: locations, Items: items, Decks: decks}),
		locations: locations,
		items:     items,
	}
	return &deckTestEnv{testEnv: env, decks: decks}
}

func (e *deckTestEnv) seedDecks(t *testing.T, decks []domain.Deck) {
	t.Helper()
	if err := e.decks.Update(func(existing []domain.Deck) ([]domain.Deck, error) {
		return append(existing, decks...), nil
	}); err != nil {
		t.Fatalf("seed decks: %v", err)
	}
}

func TestCreateDeckFromPastedText(t *testing.T) {
	env := newDeckTestEnv(t)

	body := map[string]any{
		"name": "Atraxa",
		"pool": "exclusive",
		"text": "Commander\n1 Atraxa, Praetors' Voice (ONE) 195\n\nDeck\n4 Lightning Bolt\n",
	}
	rec := env.do(t, http.MethodPost, "/api/decks", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	created := decodeBody[domain.Deck](t, rec)
	if created.ID == "" {
		t.Error("created ID is empty")
	}
	if created.Name != "Atraxa" || created.Pool != "exclusive" {
		t.Errorf("created deck = %+v, want name Atraxa pool exclusive", created)
	}
	if created.CreatedAt == "" {
		t.Error("CreatedAt is empty")
	}
	if len(created.Cards) != 2 {
		t.Fatalf("len(Cards) = %d, want 2 (%+v)", len(created.Cards), created.Cards)
	}
	if created.Cards[0].NameEN != "Atraxa, Praetors' Voice" || created.Cards[0].Section != "commander" {
		t.Errorf("card[0] = %+v", created.Cards[0])
	}
	if created.Cards[1].NameEN != "Lightning Bolt" || created.Cards[1].Quantity != 4 || created.Cards[1].Section != "mainboard" {
		t.Errorf("card[1] = %+v", created.Cards[1])
	}

	rec = env.do(t, http.MethodGet, "/api/decks/"+created.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", rec.Code, http.StatusOK)
	}
	got := decodeBody[domain.Deck](t, rec)
	if got.ID != created.ID || len(got.Cards) != 2 {
		t.Errorf("GET deck = %+v", got)
	}
}

func TestCreateDeckRejectsInvalidPool(t *testing.T) {
	env := newDeckTestEnv(t)
	rec := env.do(t, http.MethodPost, "/api/decks", map[string]any{"name": "X", "pool": "nope"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestAddEditRemoveDeckCard(t *testing.T) {
	env := newDeckTestEnv(t)
	env.seedDecks(t, []domain.Deck{{ID: "d1", Name: "D", Pool: "shared", Cards: []domain.DeckCard{}}})

	rec := env.do(t, http.MethodPost, "/api/decks/d1/cards", map[string]any{"nameEn": "Lightning Bolt", "quantity": 2, "section": "mainboard"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST card status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	added := decodeBody[domain.DeckCard](t, rec)
	if added.ID == "" || added.NameEN != "Lightning Bolt" || added.Quantity != 2 {
		t.Fatalf("added = %+v", added)
	}

	rec = env.do(t, http.MethodPatch, "/api/decks/d1/cards/"+added.ID, map[string]any{"quantity": 3})
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH card status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	patched := decodeBody[domain.DeckCard](t, rec)
	if patched.Quantity != 3 {
		t.Errorf("patched qty = %d, want 3", patched.Quantity)
	}

	rec = env.do(t, http.MethodDelete, "/api/decks/d1/cards/"+added.ID, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE card status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	rec = env.do(t, http.MethodGet, "/api/decks/d1", nil)
	got := decodeBody[domain.Deck](t, rec)
	if len(got.Cards) != 0 {
		t.Errorf("cards after delete = %+v, want empty", got.Cards)
	}
}

func TestDeckNotFound(t *testing.T) {
	env := newDeckTestEnv(t)

	rec := env.do(t, http.MethodGet, "/api/decks/missing", nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET missing deck status = %d, want 404", rec.Code)
	}
	rec = env.do(t, http.MethodPost, "/api/decks/missing/cards", map[string]any{"nameEn": "Bolt", "quantity": 1, "section": "mainboard"})
	if rec.Code != http.StatusNotFound {
		t.Errorf("POST card missing deck status = %d, want 404", rec.Code)
	}
	_ = httptest.NewRecorder()
}

func decodeBodyInto[T any](t *testing.T, rec *httptest.ResponseRecorder, dst *T) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(dst); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
}

func TestDeckWantReturnsRowsAnd404(t *testing.T) {
	env := newDeckTestEnv(t)
	env.seedDecks(t, []domain.Deck{{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{
		{NameEN: "Lightning Bolt", NameKey: "lightning bolt", Quantity: 2, Section: "mainboard"},
	}}})
	env.seed(t, nil, []domain.InventoryItem{{ID: "i1", LocationID: "l1", NameEn: "Lightning Bolt", NameKey: "lightning bolt", Quantity: 1}})

	rec := env.do(t, http.MethodGet, "/api/decks/d1/want?includeBasics=false", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var body struct {
		Rows []struct {
			NameEN  string `json:"nameEn"`
			Needed  int    `json:"needed"`
			Owned   int    `json:"owned"`
			Missing int    `json:"missing"`
		} `json:"rows"`
	}
	decodeBodyInto(t, rec, &body)
	if len(body.Rows) != 1 {
		t.Fatalf("rows = %+v", body.Rows)
	}
	r := body.Rows[0]
	if r.NameEN != "Lightning Bolt" || r.Needed != 2 || r.Owned != 1 || r.Missing != 1 {
		t.Fatalf("row = %+v, want tenho 1 de 2 (missing 1)", r)
	}

	rec = env.do(t, http.MethodGet, "/api/decks/missing/want", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing deck status = %d, want 404", rec.Code)
	}
}

func TestAddDeckCardStoresPrintingAndOracleID(t *testing.T) {
	env := newDeckTestEnv(t)
	env.seedDecks(t, []domain.Deck{{ID: "d1", Name: "D", Pool: "exclusive"}})
	rec := env.do(t, http.MethodPost, "/api/decks/d1/cards", map[string]any{
		"nameEn": "Lightning Bolt", "quantity": 1, "section": "mainboard",
		"scryfallId": "print-msc", "oracleId": "oracle-bolt", "setCode": "msc", "collectorNumber": "806",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var card domain.DeckCard
	_ = json.Unmarshal(rec.Body.Bytes(), &card)
	if card.ScryfallID != "print-msc" || card.OracleID != "oracle-bolt" || card.SetCode != "msc" || card.CollectorNumber != "806" {
		t.Fatalf("card = %+v", card)
	}
}

func TestResolveDeckCardStoresPrintingAndOracleID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "print-2xm", "oracle_id": "oracle-bolt", "name": "Lightning Bolt",
			"set": "2xm", "collector_number": "136", "cmc": 1.0,
			"colors": []string{"R"}, "rarity": "common", "type_line": "Instant",
		})
	}))
	defer srv.Close()
	dir := t.TempDir()
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	_ = decks.Update(func([]domain.Deck) ([]domain.Deck, error) {
		return []domain.Deck{{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{{ID: "c1", NameEN: "Lightning Bolt", NameKey: "lightning bolt", Quantity: 1, Section: "mainboard"}}}}, nil
	})
	r := NewRouter(&Handlers{Decks: decks, Scryfall: scryfall.NewHTTP(srv.URL)})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/decks/d1/cards/c1/resolve", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var card domain.DeckCard
	_ = json.Unmarshal(rec.Body.Bytes(), &card)
	if card.ScryfallID != "print-2xm" || card.OracleID != "oracle-bolt" || card.SetCode != "2xm" || card.CollectorNumber != "136" {
		t.Fatalf("card = %+v", card)
	}
}
