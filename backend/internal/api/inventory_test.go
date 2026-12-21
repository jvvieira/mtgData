package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/store"
)

func TestGetInventoryParsesQueryAndReturnsSummary(t *testing.T) {
	dir := t.TempDir()
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	locs := store.New[domain.Location](filepath.Join(dir, "locations.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	wishes := store.New[domain.WishList](filepath.Join(dir, "wishlists.json"))
	_ = locs.Update(func([]domain.Location) ([]domain.Location, error) {
		return []domain.Location{{ID: "l1", Name: "Box"}}, nil
	})
	_ = items.Update(func([]domain.InventoryItem) ([]domain.InventoryItem, error) {
		return []domain.InventoryItem{
			{ID: "1", LocationID: "l1", NameEn: "Plains", NameKey: "plains", SetCode: "lea", Quantity: 4, Color: "W", Colors: []string{"W"}},
			{ID: "2", LocationID: "l1", NameEn: "Island", NameKey: "island", SetCode: "lea", Quantity: 2, Color: "U", Colors: []string{"U"}},
			{ID: "3", LocationID: "l1", NameEn: "Sol Ring", NameKey: "sol ring", SetCode: "cmr", Quantity: 3, Color: "A", Colors: []string{}},
		}, nil
	})
	r := NewRouter(&Handlers{Locations: locs, Items: items, Decks: decks, WishLists: wishes})

	req := httptest.NewRequest(http.MethodGet, "/api/inventory?q=sol&color=C&set=cmr&minQty=1&maxQty=5&sort=name&dir=asc&page=1&pageSize=50", nil)
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	var body struct {
		Items         []domain.InventoryItem `json:"items"`
		Total         int                    `json:"total"`
		TotalCards    int                    `json:"totalCards"`
		DistinctNames int                    `json:"distinctNames"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v", err)
	}
	if body.Total != 1 || len(body.Items) != 1 || body.Items[0].NameEn != "Sol Ring" {
		t.Fatalf("body=%+v", body)
	}
	// summary is for whole inventory
	if body.TotalCards != 9 || body.DistinctNames != 3 {
		t.Fatalf("summary totalCards=%d distinct=%d", body.TotalCards, body.DistinctNames)
	}
}

func TestGetInventoryInvalidSortReturns400(t *testing.T) {
	dir := t.TempDir()
	r := NewRouter(&Handlers{
		Locations: store.New[domain.Location](filepath.Join(dir, "locations.json")),
		Items:     store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json")),
		Decks:     store.New[domain.Deck](filepath.Join(dir, "decks.json")),
		WishLists: store.New[domain.WishList](filepath.Join(dir, "wishlists.json")),
	})
	req := httptest.NewRequest(http.MethodGet, "/api/inventory?sort=bogus", nil)
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestGetInventoryFiltersByLocationID(t *testing.T) {
	dir := t.TempDir()
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	locs := store.New[domain.Location](filepath.Join(dir, "locations.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	wishes := store.New[domain.WishList](filepath.Join(dir, "wishlists.json"))
	_ = locs.Update(func([]domain.Location) ([]domain.Location, error) {
		return []domain.Location{{ID: "l1", Name: "A"}, {ID: "l2", Name: "B"}}, nil
	})
	_ = items.Update(func([]domain.InventoryItem) ([]domain.InventoryItem, error) {
		return []domain.InventoryItem{
			{ID: "1", LocationID: "l1", NameEn: "Plains", NameKey: "plains", SetCode: "lea", Quantity: 1},
			{ID: "2", LocationID: "l2", NameEn: "Island", NameKey: "island", SetCode: "lea", Quantity: 1},
		}, nil
	})
	r := NewRouter(&Handlers{Locations: locs, Items: items, Decks: decks, WishLists: wishes})

	req := httptest.NewRequest(http.MethodGet, "/api/inventory?locationId=l1", nil)
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	var body struct {
		Items []domain.InventoryItem `json:"items"`
		Total int                    `json:"total"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v", err)
	}
	if body.Total != 1 || len(body.Items) != 1 || body.Items[0].LocationID != "l1" {
		t.Fatalf("body=%+v", body)
	}
}
