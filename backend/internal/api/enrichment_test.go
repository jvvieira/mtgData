package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/enrich"
	"jvvieira-mtgdata/internal/scryfall"
	"jvvieira-mtgdata/internal/store"
)

func TestEnrichmentEndpointReturnsCountsAndEnrichesItems(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cards/arb/17":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "abc", "name": "Architects of Will", "set": "arb", "collector_number": "17",
				"cmc": 4.0, "colors": []string{"U", "B", "R"}, "rarity": "common",
				"type_line":  "Artifact Creature — Human Wizard",
				"image_uris": map[string]any{"small": "https://img/s.jpg", "normal": "https://img/n.jpg"},
			})
		case "/cards/named":
			name := r.URL.Query().Get("exact")
			if name == "Plains" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id": "p1", "name": "Plains", "set": "lea", "collector_number": "1",
					"cmc": 0.0, "colors": []string{}, "rarity": "common", "type_line": "Basic Land — Plains",
					"image_uris": map[string]any{"small": "https://img/plains.jpg", "normal": "https://img/plains-n.jpg"},
				})
				return
			}
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"object": "error"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	wishes := store.New[domain.WishList](filepath.Join(dir, "wishlists.json"))
	_ = items.Update(func([]domain.InventoryItem) ([]domain.InventoryItem, error) {
		return []domain.InventoryItem{{ID: "i1", LocationID: "l1", NameEn: "Architects of Will", SetCode: "arb", CollectorNumber: "17", Quantity: 1, NameKey: "architectsofwill"}}, nil
	})
	_ = decks.Update(func([]domain.Deck) ([]domain.Deck, error) {
		return []domain.Deck{{ID: "d1", Name: "D", Pool: "exclusive", Cards: []domain.DeckCard{{ID: "c1", NameEN: "Plains", NameKey: "plains", Quantity: 1, Section: "mainboard"}}}}, nil
	})
	_ = wishes.Update(func([]domain.WishList) ([]domain.WishList, error) {
		return []domain.WishList{{ID: "w1", Name: "W", Cards: []domain.WishCard{{ID: "wc1", NameEN: "Plains", NameKey: "plains", Quantity: 1}}}}, nil
	})

	client := scryfall.NewHTTP(srv.URL)
	h := &Handlers{Items: items, Decks: decks, WishLists: wishes, Scryfall: client, Enrich: enrich.New(items, decks, wishes, client)}
	r := NewRouter(h)

	req := httptest.NewRequest(http.MethodPost, "/api/enrichment", bytes.NewReader(nil))
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v", err)
	}
	inv := body["inventory"].(map[string]any)
	if inv["enriched"].(float64) != 1 || inv["remaining"].(float64) != 0 {
		t.Fatalf("inventory=%v", inv)
	}
	if body["decks"].(float64) != 1 || body["wishLists"].(float64) != 1 {
		t.Fatalf("body=%v", body)
	}

	gotItems, _ := items.Read()
	if !gotItems[0].Enriched || gotItems[0].ImageSmall != "https://img/s.jpg" {
		t.Fatalf("item=%+v", gotItems[0])
	}
}
