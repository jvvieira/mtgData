package api

import (
	"net/http"
	"path/filepath"
	"testing"

	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/store"
)

type wishTestEnv struct {
	*testEnv
	wishes *store.File[domain.WishList]
	decks  *store.File[domain.Deck]
}

func newWishTestEnv(t *testing.T) *wishTestEnv {
	t.Helper()
	dir := t.TempDir()
	locations := store.New[domain.Location](filepath.Join(dir, "locations.json"))
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	decks := store.New[domain.Deck](filepath.Join(dir, "decks.json"))
	wishes := store.New[domain.WishList](filepath.Join(dir, "wishlists.json"))
	env := &testEnv{router: NewRouter(&Handlers{Locations: locations, Items: items, Decks: decks, WishLists: wishes}), locations: locations, items: items}
	return &wishTestEnv{testEnv: env, wishes: wishes, decks: decks}
}

func (e *wishTestEnv) seedWishLists(t *testing.T, lists []domain.WishList) {
	t.Helper()
	if err := e.wishes.Update(func(existing []domain.WishList) ([]domain.WishList, error) { return append(existing, lists...), nil }); err != nil {
		t.Fatalf("seed wishlists: %v", err)
	}
}
func (e *wishTestEnv) seedDecks(t *testing.T, decks []domain.Deck) {
	t.Helper()
	if err := e.decks.Update(func(existing []domain.Deck) ([]domain.Deck, error) { return append(existing, decks...), nil }); err != nil {
		t.Fatalf("seed decks: %v", err)
	}
}

func TestCreateTwoNamedWishLists(t *testing.T) {
	env := newWishTestEnv(t)
	for _, name := range []string{"Compras", "Trade"} {
		rec := env.do(t, http.MethodPost, "/api/wishlists", map[string]any{"name": name})
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: status=%d body=%s", name, rec.Code, rec.Body.String())
		}
	}
	rec := env.do(t, http.MethodGet, "/api/wishlists", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status=%d", rec.Code)
	}
	var lists []domain.WishList
	decodeBodyInto(t, rec, &lists)
	if len(lists) != 2 || lists[0].Name != "Compras" || lists[1].Name != "Trade" {
		t.Fatalf("lists=%+v", lists)
	}
}

func TestWishCardCRUD(t *testing.T) {
	env := newWishTestEnv(t)
	env.seedWishLists(t, []domain.WishList{{ID: "w1", Name: "W", Cards: []domain.WishCard{}}})

	rec := env.do(t, http.MethodPost, "/api/wishlists/w1/cards", map[string]any{"nameEn": "Lightning Bolt", "quantity": 2})
	if rec.Code != http.StatusCreated {
		t.Fatalf("add status=%d body=%s", rec.Code, rec.Body.String())
	}
	added := decodeBody[domain.WishCard](t, rec)
	if added.ID == "" || added.NameKey != "lightning bolt" {
		t.Fatalf("added=%+v", added)
	}

	rec = env.do(t, http.MethodPatch, "/api/wishlists/w1/cards/"+added.ID, map[string]any{"quantity": 3})
	if rec.Code != http.StatusOK {
		t.Fatalf("patch status=%d body=%s", rec.Code, rec.Body.String())
	}
	patched := decodeBody[domain.WishCard](t, rec)
	if patched.Quantity != 3 {
		t.Fatalf("patched=%+v", patched)
	}

	rec = env.do(t, http.MethodDelete, "/api/wishlists/w1/cards/"+added.ID, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d", rec.Code)
	}
	rec = env.do(t, http.MethodGet, "/api/wishlists/w1", nil)
	got := decodeBody[domain.WishList](t, rec)
	if len(got.Cards) != 0 {
		t.Fatalf("cards=%+v", got.Cards)
	}
}

func TestWishWantShowsOwnedAndMissing(t *testing.T) {
	env := newWishTestEnv(t)
	env.seedWishLists(t, []domain.WishList{{ID: "w1", Name: "W", Cards: []domain.WishCard{{ID: "c1", NameEN: "Bolt", NameKey: "bolt", Quantity: 2}}}})
	env.seed(t, nil, []domain.InventoryItem{{ID: "i1", LocationID: "l1", NameEn: "Bolt", NameKey: "bolt", Quantity: 1}})

	rec := env.do(t, http.MethodGet, "/api/wishlists/w1/want", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Rows []struct {
			Needed  int `json:"needed"`
			Owned   int `json:"owned"`
			Missing int `json:"missing"`
		} `json:"rows"`
	}
	decodeBodyInto(t, rec, &body)
	if len(body.Rows) != 1 || body.Rows[0].Needed != 2 || body.Rows[0].Owned != 1 || body.Rows[0].Missing != 1 {
		t.Fatalf("rows=%+v", body.Rows)
	}
}

func TestWishListBasicsAlwaysCounted(t *testing.T) {
	env := newWishTestEnv(t)
	env.seedWishLists(t, []domain.WishList{{ID: "w1", Name: "W", Cards: []domain.WishCard{{ID: "c1", NameEN: "Plains", NameKey: "plains", Quantity: 2}}}})
	rec := env.do(t, http.MethodGet, "/api/wishlists/w1/want", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Rows []struct {
			NameKey string `json:"nameKey"`
		} `json:"rows"`
	}
	decodeBodyInto(t, rec, &body)
	if len(body.Rows) != 1 || body.Rows[0].NameKey != "plains" {
		t.Fatalf("rows=%+v", body.Rows)
	}
}

func TestWishWantDoesNotAffectGeneralWant(t *testing.T) {
	env := newWishTestEnv(t)
	env.seedWishLists(t, []domain.WishList{{ID: "w1", Name: "W", Cards: []domain.WishCard{{ID: "c1", NameEN: "Bolt", NameKey: "bolt", Quantity: 4}}}})
	rec := env.do(t, http.MethodGet, "/api/want", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Rows []any `json:"rows"`
	}
	decodeBodyInto(t, rec, &body)
	if len(body.Rows) != 0 {
		t.Fatalf("general want should ignore wishlists, got %+v", body.Rows)
	}
}

func TestAddWishCardStoresPrintingAndOracleID(t *testing.T) {
	env := newWishTestEnv(t)
	env.seedWishLists(t, []domain.WishList{{ID: "w1", Name: "W", Cards: []domain.WishCard{}}})
	rec := env.do(t, http.MethodPost, "/api/wishlists/w1/cards", map[string]any{
		"nameEn": "Lightning Bolt", "quantity": 1,
		"scryfallId": "print-msc", "oracleId": "oracle-bolt", "setCode": "msc", "collectorNumber": "806",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	card := decodeBody[domain.WishCard](t, rec)
	if card.ScryfallID != "print-msc" || card.OracleID != "oracle-bolt" || card.SetCode != "msc" || card.CollectorNumber != "806" {
		t.Fatalf("card = %+v", card)
	}
}
