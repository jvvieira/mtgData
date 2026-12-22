package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/scryfall"
	"jvvieira-mtgdata/internal/store"
)

func newItemsTestRouter(t *testing.T, srvURL string) (*Handlers, *store.File[domain.InventoryItem], *store.File[domain.Location], http.Handler) {
	t.Helper()
	dir := t.TempDir()
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	locs := store.New[domain.Location](filepath.Join(dir, "locations.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	wishes := store.New[domain.WishList](filepath.Join(dir, "wishlists.json"))
	_ = locs.Update(func([]domain.Location) ([]domain.Location, error) {
		return []domain.Location{{ID: "loc1", Name: "Box A"}, {ID: "loc2", Name: "Box B"}}, nil
	})
	h := &Handlers{Locations: locs, Items: items, Decks: decks, WishLists: wishes, Scryfall: scryfall.NewHTTP(srvURL)}
	return h, items, locs, NewRouter(h)
}

func TestCardSearchReturnsCards(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cards/search" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if r.URL.Query().Get("q") != "atra" {
			t.Fatalf("q=%q", r.URL.Query().Get("q"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{
				"id": "c1", "name": "Atraxa, Praetors' Voice", "set": "c16", "collector_number": "28",
				"cmc": 4.0, "colors": []string{"W", "U", "B", "G"}, "rarity": "mythic",
				"type_line":  "Legendary Creature — Phyrexian Angel Horror",
				"image_uris": map[string]any{"small": "s", "normal": "n"},
			}},
		})
	}))
	defer srv.Close()
	_, _, _, r := newItemsTestRouter(t, srv.URL)

	req := httptest.NewRequest(http.MethodGet, "/api/cards/search?q=atra", nil)
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	var body struct {
		Cards []scryfall.Card `json:"cards"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(body.Cards) != 1 || body.Cards[0].Name != "Atraxa, Praetors' Voice" || body.Cards[0].ImageThumb != "s" {
		t.Fatalf("cards=%+v", body.Cards)
	}
}

func TestAddManualItemIsEnriched(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cards/arb/17" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "abc", "name": "Architects of Will", "set": "arb", "collector_number": "17",
			"cmc": 4.0, "colors": []string{"U", "B", "R"}, "rarity": "common",
			"type_line":  "Artifact Creature — Human Wizard",
			"image_uris": map[string]any{"small": "thumb", "normal": "grid"},
		})
	}))
	defer srv.Close()
	_, items, _, r := newItemsTestRouter(t, srv.URL)

	payload := map[string]any{"setCode": "arb", "collectorNumber": "17", "quantity": 2, "condition": "NM", "language": "EN"}
	b, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/locations/loc1/items", bytes.NewReader(b))
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	var got domain.InventoryItem
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
		t.Fatalf("json: %v", err)
	}
	if !got.Manual || !got.Enriched {
		t.Fatalf("manual=%v enriched=%v", got.Manual, got.Enriched)
	}
	if got.LocationID != "loc1" || got.Quantity != 2 || got.NameEn != "Architects of Will" {
		t.Fatalf("item=%+v", got)
	}
	if got.CMC == nil || *got.CMC != 4 || got.ImageSmall != "thumb" || got.ImageNormal != "grid" {
		t.Fatalf("item=%+v", got)
	}
	if got.NameKey != "architects of will" {
		t.Fatalf("nameKey=%q", got.NameKey)
	}
	stored, _ := items.Read()
	if len(stored) != 1 || stored[0].ID != got.ID {
		t.Fatalf("stored=%+v", stored)
	}
}

func TestAddManualItemStoresPrintingAndOracleID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "print-1", "oracle_id": "oracle-1", "name": "Lightning Bolt",
			"set": "lea", "collector_number": "161", "cmc": 1.0,
			"colors": []string{"R"}, "rarity": "common", "type_line": "Instant",
		})
	}))
	defer srv.Close()
	_, items, _, r := newItemsTestRouter(t, srv.URL)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/locations/loc1/items",
		bytes.NewBufferString(`{"setCode":"lea","collectorNumber":"161","quantity":1}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var item domain.InventoryItem
	_ = json.Unmarshal(rec.Body.Bytes(), &item)
	if item.ScryfallID != "print-1" || item.OracleID != "oracle-1" {
		t.Fatalf("item = %+v", item)
	}
	stored, _ := items.Read()
	if len(stored) != 1 || stored[0].OracleID != "oracle-1" {
		t.Fatalf("stored = %+v", stored)
	}
}

func TestPatchManualItemQuantityAndLocation(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	_, items, _, r := newItemsTestRouter(t, srv.URL)
	_ = items.Update(func([]domain.InventoryItem) ([]domain.InventoryItem, error) {
		return []domain.InventoryItem{{ID: "i1", LocationID: "loc1", NameEn: "X", Quantity: 1, Manual: true, Enriched: true, NameKey: "x"}}, nil
	})

	b, _ := json.Marshal(map[string]any{"quantity": 3, "locationId": "loc2", "condition": "LP"})
	req := httptest.NewRequest(http.MethodPatch, "/api/items/i1", bytes.NewReader(b))
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	var got domain.InventoryItem
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.Quantity != 3 || got.LocationID != "loc2" || got.Condition != "LP" {
		t.Fatalf("item=%+v", got)
	}
}

func TestDeleteManualItem(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	_, items, _, r := newItemsTestRouter(t, srv.URL)
	_ = items.Update(func([]domain.InventoryItem) ([]domain.InventoryItem, error) {
		return []domain.InventoryItem{{ID: "i1", LocationID: "loc1", NameEn: "X", Quantity: 1, Manual: true, NameKey: "x"}}, nil
	})
	req := httptest.NewRequest(http.MethodDelete, "/api/items/i1", nil)
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	stored, _ := items.Read()
	if len(stored) != 0 {
		t.Fatalf("stored=%+v", stored)
	}
}

func TestImportedItemCannotBeEdited(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	_, items, _, r := newItemsTestRouter(t, srv.URL)
	_ = items.Update(func([]domain.InventoryItem) ([]domain.InventoryItem, error) {
		return []domain.InventoryItem{{ID: "i1", LocationID: "loc1", NameEn: "X", Quantity: 1, Manual: false, NameKey: "x"}}, nil
	})

	b, _ := json.Marshal(map[string]any{"quantity": 2})
	req := httptest.NewRequest(http.MethodPatch, "/api/items/i1", bytes.NewReader(b))
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusConflict {
		t.Fatalf("patch status=%d body=%s", res.Code, res.Body.String())
	}

	req2 := httptest.NewRequest(http.MethodDelete, "/api/items/i1", nil)
	res2 := httptest.NewRecorder()
	r.ServeHTTP(res2, req2)
	if res2.Code != http.StatusConflict {
		t.Fatalf("delete status=%d body=%s", res2.Code, res2.Body.String())
	}
}
