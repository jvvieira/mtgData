package api

import (
	"net/http"
	"testing"

	"jvvieira-mtgdata/internal/domain"
)

func TestGetGeneralWant(t *testing.T) {
	env := newDeckTestEnv(t)
	env.seedDecks(t, []domain.Deck{
		{ID: "d1", Name: "A", Pool: "exclusive", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 1, Section: "mainboard"}}},
		{ID: "d2", Name: "B", Pool: "exclusive", Cards: []domain.DeckCard{{NameEN: "Bolt", NameKey: "bolt", Quantity: 1, Section: "mainboard"}}},
	})
	env.seed(t, nil, []domain.InventoryItem{{ID: "i1", LocationID: "l1", NameEn: "Bolt", NameKey: "bolt", Quantity: 1}})

	rec := env.do(t, http.MethodGet, "/api/want?includeBasics=false", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Rows []struct {
			NameKey string `json:"nameKey"`
			Needed  int    `json:"needed"`
			Owned   int    `json:"owned"`
			Missing int    `json:"missing"`
		} `json:"rows"`
	}
	decodeBodyInto(t, rec, &body)
	if len(body.Rows) != 1 || body.Rows[0].Needed != 2 || body.Rows[0].Missing != 1 {
		t.Fatalf("rows=%+v", body.Rows)
	}
}

func TestGetGeneralWantIncludeBasics(t *testing.T) {
	env := newDeckTestEnv(t)
	env.seedDecks(t, []domain.Deck{{ID: "d1", Name: "A", Pool: "shared", Cards: []domain.DeckCard{{NameEN: "Plains", NameKey: "plains", Quantity: 1, Section: "mainboard"}}}})
	rec := env.do(t, http.MethodGet, "/api/want?includeBasics=true", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Rows []any `json:"rows"`
	}
	decodeBodyInto(t, rec, &body)
	if len(body.Rows) != 1 {
		t.Fatalf("rows=%+v", body.Rows)
	}
}
