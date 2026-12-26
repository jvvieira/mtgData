# Printing ID + Oracle ID for Want Matching Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Persist Scryfall's printing `id` on inventory, deck, and wish list entries to preserve the exact edition, and use `oracle_id` solely as the want-list join key so any owned edition satisfies demand.

**Architecture:** Extend the Scryfall `Card` mapping and the three domain record types with `scryfallId` and `oracleId`; enrichers and write handlers populate both; the `want` package derives a match key from `oracleId` with `nameKey` fallback for legacy records; the frontend forwards the IDs returned by Scryfall search and shows the deck card's set code.

**Tech Stack:** Go 1.25 (stdlib `net/http`), Vue 3 + TypeScript + Vitest, JSON file store, Scryfall API.

**Spec:** `docs/superpowers/specs/2026-12-22-oracle-id-card-identity-design.md`

**Issue:** https://github.com/jvvieira/mtgData/issues/47

## Global Constraints

- `scryfallId` is the Scryfall card `id` (UUID of one printing); `oracleId` is the Scryfall `oracle_id` (game card identity across printings).
- `oracleId` is used exclusively for want matching; it never replaces printing-specific fields or user-facing edition display.
- Existing normalized name matching (`nameKey`) stays as fallback only for records lacking `oracleId`.
- JSON field names on persisted records are `scryfallId` and `oracleId` (omitempty); deck/wish records also gain `setCode` and `collectorNumber` (omitempty).
- Backend verification: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./... -count=1`; frontend: `npm --prefix frontend run test -- --run`.

## Review Focus

- Legacy records with complete images/metadata but no `oracleId` are skipped by enrichment unless the skip predicate is updated — pinned by Task 5 (`TestEnrichmentBackfillsMissingIdsOnCompleteLegacyRecords`).
- Mixed legacy/new records (one side has `oracleId`, the other only `nameKey`) must not silently merge or lose existing want rows — pinned by Task 3 (`TestCardKey` and `TestForDeckLegacyNameKeyFallback`).
- Two cards with the same normalized name but different `oracleId` must stay separate want rows — pinned by Task 3 (`TestForDeckSeparatesDifferentOracleIdsWithSameName`).
- Deck cards pasted as plain text have no printing fields until resolved; resolution must fill `scryfallId` and `oracleId` — pinned by Task 4 (`TestResolveDeckCardStoresPrintingAndOracleId`) and Task 5.
- Frontend add-card flows must forward the exact printing returned by search (not just name/set) — pinned by Task 6 (`DeckView.spec.ts` and `WishListView.spec.ts`).

---

### Task 1: Expose `oracleId` in the Scryfall client

**Files:**
- Modify: `backend/internal/scryfall/client.go`
- Test: `backend/internal/scryfall/client_test.go`

**Interfaces:**
- Produces: `scryfall.Card.OracleID string` populated from the Scryfall `oracle_id` field by `CardBySetNumber`, `CardByName`, and `Search`.

- [ ] **Step 1: Write the failing test**

Add to `backend/internal/scryfall/client_test.go`:

```go
func TestCardBySetNumberMapsOracleID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "print-1", "oracle_id": "oracle-1", "name": "Lightning Bolt",
			"set": "lea", "collector_number": "161", "cmc": 1.0,
			"colors": []string{"R"}, "rarity": "common", "type_line": "Instant",
		})
	}))
	defer srv.Close()

	c := NewHTTP(srv.URL)
	card, err := c.CardBySetNumber(context.Background(), "lea", "161")
	if err != nil {
		t.Fatalf("CardBySetNumber: %v", err)
	}
	if card.ID != "print-1" || card.OracleID != "oracle-1" {
		t.Fatalf("card = %+v, want ID print-1 OracleID oracle-1", card)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./internal/scryfall -run TestCardBySetNumberMapsOracleID -count=1`
Expected: FAIL (compile error: `card.OracleID undefined`).

- [ ] **Step 3: Implement `OracleID` mapping**

Add `OracleID string \`json:"oracleId"\`` to `scryfall.Card` and `OracleID string \`json:"oracle_id"\`` to `cardPayload`; map `OracleID: p.OracleID` in `cardPayload.toCard()`.

- [ ] **Step 4: Run test to verify it passes**

Run: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./internal/scryfall -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/scryfall/client.go backend/internal/scryfall/client_test.go
git commit -m "feat: expose scryfall oracle_id on Card"
```

---

### Task 2: Persist printing and Oracle IDs in domain records

**Files:**
- Modify: `backend/internal/domain/models.go`
- Create: `backend/internal/domain/models_test.go`

**Interfaces:**
- Produces: `ScryfallID`, `OracleID` on `InventoryItem`, `DeckCard`, `WishCard`; `SetCode`, `CollectorNumber` on `DeckCard`, `WishCard`. JSON keys `scryfallId`, `oracleId`, `setCode`, `collectorNumber` (omitempty).

- [ ] **Step 1: Write the failing test**

Create `backend/internal/domain/models_test.go`:

```go
package domain

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCardIdentityFieldsRoundTrip(t *testing.T) {
	in := []any{
		InventoryItem{ID: "i1", ScryfallID: "print-1", OracleID: "oracle-1", SetCode: "lea", CollectorNumber: "161"},
		DeckCard{ID: "c1", ScryfallID: "print-1", OracleID: "oracle-1", SetCode: "lea", CollectorNumber: "161"},
		WishCard{ID: "w1", ScryfallID: "print-1", OracleID: "oracle-1", SetCode: "lea", CollectorNumber: "161"},
	}
	for _, rec := range in {
		b, err := json.Marshal(rec)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		s := string(b)
		for _, key := range []string{`"scryfallId":"print-1"`, `"oracleId":"oracle-1"`} {
			if !strings.Contains(s, key) {
				t.Fatalf("missing %s in %s", key, s)
			}
		}
	}
	var deckCard DeckCard
	if err := json.Unmarshal([]byte(`{"id":"c1","scryfallId":"print-1","oracleId":"oracle-1","setCode":"lea","collectorNumber":"161"}`), &deckCard); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if deckCard.ScryfallID != "print-1" || deckCard.OracleID != "oracle-1" || deckCard.SetCode != "lea" || deckCard.CollectorNumber != "161" {
		t.Fatalf("deckCard = %+v", deckCard)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./internal/domain -count=1`
Expected: FAIL (compile error: unknown fields).

- [ ] **Step 3: Add fields to the three models**

Add `ScryfallID string \`json:"scryfallId,omitempty"\`` and `OracleID string \`json:"oracleId,omitempty"\`` to `InventoryItem`, `DeckCard`, `WishCard`; add `SetCode string \`json:"setCode,omitempty"\`` and `CollectorNumber string \`json:"collectorNumber,omitempty"\`` to `DeckCard` and `WishCard`.

- [ ] **Step 4: Run test to verify it passes**

Run: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./internal/domain -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/domain/models.go backend/internal/domain/models_test.go
git commit -m "feat: persist printing and oracle IDs on inventory, decks and wish lists"
```

---

### Task 3: Match want rows by `oracleId` with `nameKey` fallback

**Files:**
- Create: `backend/internal/want/key.go`
- Create: `backend/internal/want/key_test.go`
- Modify: `backend/internal/want/want.go`
- Test: `backend/internal/want/want_test.go`

**Interfaces:**
- Produces: `want.CardKey(oracleID, nameKey, name string) string` returning `"o:" + oracleID` when `oracleID` is non-empty, otherwise `"n:" + normalized(nameKey or name)`.
- Consumes: `InventoryItem.OracleID`, `DeckCard.OracleID`, `WishCard.OracleID` from Task 2.

- [ ] **Step 1: Write the failing tests**

Create `backend/internal/want/key_test.go`:

```go
package want

import "testing"

func TestCardKey(t *testing.T) {
	if got := CardKey("oracle-1", "lightning bolt", "Lightning Bolt"); got != "o:oracle-1" {
		t.Fatalf("got %q, want o:oracle-1", got)
	}
	if got := CardKey("", "lightning bolt", "Lightning Bolt"); got != "n:lightning bolt" {
		t.Fatalf("got %q, want n:lightning bolt", got)
	}
	if got := CardKey("", "", "Lightning Bolt"); got != "n:lightning bolt" {
		t.Fatalf("got %q, want n:lightning bolt", got)
	}
}
```

Append to `backend/internal/want/want_test.go`:

```go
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./internal/want -count=1`
Expected: FAIL (compile error: `CardKey undefined`; separation and cross-edition assertions fail).

- [ ] **Step 3: Implement `CardKey` and use it in all want indexes**

In `backend/internal/want/key.go` implement `CardKey(oracleID, nameKey, name string) string` as specified; `nameKey` is normalized via `cardname.Key` when empty, and `name` is used when both are empty. In `backend/internal/want/want.go`, replace every map key derivation (`c.NameKey`/`it.NameKey` with `cardname.Key(...)` fallback) in `ForDeck`, `General`, `ForWishList`, and `inventoryIndex` with `CardKey(<record>.OracleID, <record>.NameKey, <record>.NameEN/NameEn)`. Keep `Row.NameKey` populated with the legacy name key so frontend selection keys do not change.

- [ ] **Step 4: Run tests to verify they pass**

Run: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./internal/want -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/want/key.go backend/internal/want/key_test.go backend/internal/want/want.go backend/internal/want/want_test.go
git commit -m "feat: match want rows by oracleId with legacy name fallback"
```

---

### Task 4: Persist IDs on all write paths

**Files:**
- Modify: `backend/internal/api/items.go`, `backend/internal/api/decks.go`, `backend/internal/api/wishlists.go`
- Test: `backend/internal/api/items_test.go`, `backend/internal/api/decks_test.go`, `backend/internal/api/wishlists_test.go`

**Interfaces:**
- Consumes: `scryfall.Card.ID`, `scryfall.Card.OracleID` (Task 1); domain fields (Task 2).
- Produces: `addItemInput`, `deckCardInput`, `wishCardInput` accept optional `scryfallId`, `oracleId`, `setCode`, `collectorNumber`; `addLocationItem`, `addDeckCard`, `addWishCard`, `resolveDeckCard` store them.

- [ ] **Step 1: Write the failing tests**

Append to `backend/internal/api/items_test.go` (reuse `newItemsTestRouter` helper, extend its fake Scryfall payload with `"oracle_id": "oracle-1"`):

```go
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
```

Append to `backend/internal/api/decks_test.go` (seed deck `d1` via `env.seedDecks`):

```go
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
```

Append to `backend/internal/api/wishlists_test.go`:

```go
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./internal/api -count=1`
Expected: FAIL (`item.ScryfallID`, `card.OracleID`, etc. empty).

- [ ] **Step 3: Implement ID persistence in write handlers**

- `items.go`: extend `addItemInput` with `ScryfallID`, `OracleID`; set `ScryfallID: card.ID`, `OracleID: card.OracleID` on the created `InventoryItem`.
- `decks.go`: extend `deckCardInput` with `ScryfallID`, `OracleID`, `SetCode`, `CollectorNumber`; assign trimmed values to `domain.DeckCard`; in `resolveDeckCard` set `ScryfallID: card.ID`, `OracleID: card.OracleID`, `SetCode: card.Set`, `CollectorNumber: card.CollectorNumber`.
- `wishlists.go`: extend `wishCardInput` with the same 4 optional fields and assign them to `domain.WishCard`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./internal/api -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/api/items.go backend/internal/api/decks.go backend/internal/api/wishlists.go backend/internal/api/items_test.go backend/internal/api/decks_test.go backend/internal/api/wishlists_test.go
git commit -m "feat: store printing and oracle IDs when adding or resolving cards"
```

---

### Task 5: Backfill IDs during enrichment

**Files:**
- Modify: `backend/internal/enrich/service.go`
- Test: `backend/internal/enrich/service_test.go`

**Interfaces:**
- Consumes: `scryfall.Card.ID`, `scryfall.Card.OracleID`, `scryfall.Card.Set`, `scryfall.Card.CollectorNumber`; domain fields (Task 2).
- Produces: `EnrichInventory`, `ResolveDeckCards`, `ResolveWishCards` backfill `ScryfallID` and `OracleID` even when image/type/CMC are already present.

- [ ] **Step 1: Write the failing test**

Append to `backend/internal/enrich/service_test.go` (using the existing `fakeClient` and `floatPtr` helpers):

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./internal/enrich -count=1`
Expected: FAIL (skip predicates ignore records with complete images/metadata).

- [ ] **Step 3: Update skip predicates and apply both IDs**

In `backend/internal/enrich/service.go`:
- `EnrichInventory` skip predicate: also require `ScryfallID != "" && OracleID != ""`.
- `applyCardToItem`: set `it.ScryfallID = c.ID`, `it.OracleID = c.OracleID`.
- `ResolveDeckCards` and `ResolveWishCards` skip predicate: also require `ScryfallID != "" && OracleID != ""`; set `ScryfallID`, `OracleID`, `SetCode`, `CollectorNumber` from the resolved card.

- [ ] **Step 4: Run test to verify it passes**

Run: `docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./... -count=1`
Expected: PASS (all backend packages).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/enrich/service.go backend/internal/enrich/service_test.go
git commit -m "feat: backfill printing and oracle IDs during enrichment"
```

---

### Task 6: Frontend forwards IDs, shows deck edition, and updates README

**Files:**
- Modify: `frontend/src/api/client.ts`, `frontend/src/views/DeckView.vue`, `frontend/src/views/WishListView.vue`, `frontend/src/views/InventoryView.vue`, `frontend/src/views/DeckWantPanel.vue`
- Test: `frontend/src/views/DeckView.spec.ts`, `frontend/src/views/WishListView.spec.ts`
- Modify: `README.md`

**Interfaces:**
- Consumes: `ScryfallCard.oracleId` from `/api/cards/search`.
- Produces: `addDeckCard`, `addWishCard`, `addItem` payloads include optional `scryfallId`, `oracleId`, `setCode`, `collectorNumber`; `InventoryItem`, `DeckCard`, `WishCard`, `ScryfallCard` types include the new optional fields.

- [ ] **Step 1: Write the failing tests**

In `frontend/src/views/DeckView.spec.ts`, extend the search result fixture with `id: "print-msc", oracleId: "oracle-bolt", set: "msc", collectorNumber: "806"` and change the add assertion to:

```ts
expect(addDeckCard.mock.calls[0][1]).toMatchObject({ nameEn: "Forest", scryfallId: "print-msc", oracleId: "oracle-bolt", setCode: "msc", collectorNumber: "806" });
```

In `frontend/src/views/WishListView.spec.ts`, extend the search result fixture with `id: "print-1", oracleId: "oracle-1", set: "dom", collectorNumber: "160"` and change the add assertion to:

```ts
expect(addWishCard).toHaveBeenCalledWith("w1", { nameEn: "Brainstorm", quantity: 1, imageSmall: "", cmc: 1, colors: ["U"], typeLine: "Instant", scryfallId: "print-1", oracleId: "oracle-1", setCode: "dom", collectorNumber: "160" });
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `npm --prefix frontend run test -- --run src/views/DeckView.spec.ts src/views/WishListView.spec.ts`
Expected: FAIL (payloads do not contain the new fields).

- [ ] **Step 3: Implement frontend types, payloads, and deck edition display**

- `client.ts`: add `oracleId: string` to `ScryfallCard`; add optional `scryfallId`, `oracleId` to `InventoryItem`/`DeckCard`/`WishCard`; add optional `setCode`, `collectorNumber` to `DeckCard`/`WishCard`; extend `addDeckCard`, `addWishCard`, `addItem` body types with optional `scryfallId`, `oracleId`, `setCode`, `collectorNumber`.
- `DeckView.vue:addCard`: pass `scryfallId: card.id`, `oracleId: card.oracleId`, `setCode: card.set`, `collectorNumber: card.collectorNumber`; show the set code (uppercase) next to the card name in grid and list when `c.setCode` is present.
- `WishListView.vue`: pass the same four fields from the selected search card.
- `InventoryView.vue:addManual` and `DeckWantPanel.vue:addToFolder`: pass `scryfallId: card.id` and `oracleId: card.oracleId` alongside `setCode`/`collectorNumber`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `npm --prefix frontend run test -- --run`
Expected: PASS (all frontend specs).

- [ ] **Step 5: Update README**

In `README.md`, update the intro ("O app cruza os dois por nome de carta" → by Oracle card identity with legacy name fallback), add to "Regras de negócio":
- **Identidade da carta**: itens de inventário e cartas de deck/wish list guardam o `id` da impressão no Scryfall (`scryfallId`, com set/número) e o `oracle_id` (`oracleId`); a want usa `oracleId`, então qualquer edição possuída abate a necessidade. Registros antigos sem `oracleId` usam a comparação normalizada por nome até o enriquecimento preencher os IDs (`POST /api/enrichment`).

- [ ] **Step 6: Verify docs and commit**

Run: `./scripts/check-docs.sh`
Expected: `docs ok`.

```bash
git add README.md frontend/src/api/client.ts frontend/src/views/DeckView.vue frontend/src/views/WishListView.vue frontend/src/views/InventoryView.vue frontend/src/views/DeckWantPanel.vue frontend/src/views/DeckView.spec.ts frontend/src/views/WishListView.spec.ts
git commit -m "feat: send printing and oracle IDs from frontend and document card identity"
```

---

## Final verification (after all tasks)

Run all suites and rebuild the running app so existing JSON records receive the backfill:

```bash
docker run --rm -v "$(pwd)/backend":/src -w /src golang:1.25-alpine go test ./... -count=1
npm --prefix frontend run test -- --run
./scripts/check-docs.sh
docker compose up -d --build backend frontend
curl -s -X POST http://localhost:8081/api/enrichment
```
