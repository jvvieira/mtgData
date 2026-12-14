package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/jvvieira/mtgdata/internal/domain"
	"github.com/jvvieira/mtgdata/internal/store"
)

type locationWithCounts struct {
	domain.Location
	DirectCount int `json:"directCount"`
	TotalCount  int `json:"totalCount"`
}

type testEnv struct {
	router    http.Handler
	locations *store.File[domain.Location]
	items     *store.File[domain.InventoryItem]
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	dir := t.TempDir()
	locations := store.New[domain.Location](filepath.Join(dir, "locations.json"))
	items := store.New[domain.InventoryItem](filepath.Join(dir, "inventory.json"))
	return &testEnv{
		router:    NewRouter(&Handlers{Locations: locations, Items: items}),
		locations: locations,
		items:     items,
	}
}

func (e *testEnv) do(t *testing.T, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(data)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var got T
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	return got
}

func (e *testEnv) seed(t *testing.T, locations []domain.Location, items []domain.InventoryItem) {
	t.Helper()
	if err := e.locations.Update(func(existing []domain.Location) ([]domain.Location, error) {
		return append(existing, locations...), nil
	}); err != nil {
		t.Fatalf("seed locations: %v", err)
	}
	if err := e.items.Update(func(existing []domain.InventoryItem) ([]domain.InventoryItem, error) {
		return append(existing, items...), nil
	}); err != nil {
		t.Fatalf("seed items: %v", err)
	}
}

func TestCreateAndListLocation(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(t, http.MethodPost, "/api/locations", map[string]string{"name": "Caixa 1", "type": "caixa"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want %d (body %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	created := decodeBody[domain.Location](t, rec)
	if created.ID == "" {
		t.Error("created ID is empty")
	}
	if created.Name != "Caixa 1" {
		t.Errorf("created Name = %q, want %q", created.Name, "Caixa 1")
	}
	if created.Type != "caixa" {
		t.Errorf("created Type = %q, want %q", created.Type, "caixa")
	}

	rec = env.do(t, http.MethodGet, "/api/locations", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", rec.Code, http.StatusOK)
	}
	list := decodeBody[[]locationWithCounts](t, rec)
	if len(list) != 1 {
		t.Fatalf("GET returned %d locations, want 1", len(list))
	}
	if list[0].ID != created.ID || list[0].Name != "Caixa 1" {
		t.Errorf("GET location = %+v, want id %q name %q", list[0].Location, created.ID, "Caixa 1")
	}
	if list[0].DirectCount != 0 || list[0].TotalCount != 0 {
		t.Errorf("counts = %d/%d, want 0/0", list[0].DirectCount, list[0].TotalCount)
	}

	rec = env.do(t, http.MethodPost, "/api/locations", map[string]string{"name": "   "})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("POST empty name status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestPatchRenamesLocation(t *testing.T) {
	env := newTestEnv(t)
	env.seed(t, []domain.Location{{ID: "loc-1", Name: "Caixa 1", Type: "caixa"}}, nil)

	rec := env.do(t, http.MethodPatch, "/api/locations/loc-1", map[string]string{"name": "Caixa Nova"})
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	patched := decodeBody[domain.Location](t, rec)
	if patched.Name != "Caixa Nova" {
		t.Errorf("PATCH Name = %q, want %q", patched.Name, "Caixa Nova")
	}
	if patched.Type != "caixa" {
		t.Errorf("PATCH Type = %q, want unchanged %q", patched.Type, "caixa")
	}

	rec = env.do(t, http.MethodGet, "/api/locations", nil)
	list := decodeBody[[]locationWithCounts](t, rec)
	if len(list) != 1 || list[0].Name != "Caixa Nova" {
		t.Errorf("GET after PATCH = %+v, want one location named %q", list, "Caixa Nova")
	}

	rec = env.do(t, http.MethodPatch, "/api/locations/unknown", map[string]string{"name": "X"})
	if rec.Code != http.StatusNotFound {
		t.Errorf("PATCH unknown status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestListCountsIncludeDescendants(t *testing.T) {
	env := newTestEnv(t)
	env.seed(t,
		[]domain.Location{
			{ID: "parent", Name: "Pai", Type: "caixa"},
			{ID: "child", Name: "Filho", Type: "pasta", ParentID: "parent"},
			{ID: "other", Name: "Outro", Type: "outro"},
		},
		[]domain.InventoryItem{
			{ID: "i1", LocationID: "parent", Quantity: 1},
			{ID: "i2", LocationID: "child", Quantity: 2},
		},
	)

	rec := env.do(t, http.MethodGet, "/api/locations", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", rec.Code, http.StatusOK)
	}
	list := decodeBody[[]locationWithCounts](t, rec)

	byID := make(map[string]locationWithCounts, len(list))
	for _, loc := range list {
		byID[loc.ID] = loc
	}
	cases := []struct {
		id     string
		direct int
		total  int
	}{
		{"parent", 1, 3},
		{"child", 2, 2},
		{"other", 0, 0},
	}
	for _, tc := range cases {
		got, ok := byID[tc.id]
		if !ok {
			t.Fatalf("location %q missing from GET", tc.id)
		}
		if got.DirectCount != tc.direct || got.TotalCount != tc.total {
			t.Errorf("%s counts = direct %d total %d, want direct %d total %d",
				tc.id, got.DirectCount, got.TotalCount, tc.direct, tc.total)
		}
	}
}

func TestDeleteNonEmptyWithoutCascadeConflicts(t *testing.T) {
	t.Run("direct items", func(t *testing.T) {
		env := newTestEnv(t)
		env.seed(t,
			[]domain.Location{{ID: "loc-1", Name: "Caixa 1", Type: "caixa"}},
			[]domain.InventoryItem{{ID: "i1", LocationID: "loc-1", Quantity: 1}},
		)

		rec := env.do(t, http.MethodDelete, "/api/locations/loc-1", nil)
		if rec.Code != http.StatusConflict {
			t.Fatalf("DELETE status = %d, want %d", rec.Code, http.StatusConflict)
		}
		locs, err := env.locations.Read()
		if err != nil {
			t.Fatalf("read locations: %v", err)
		}
		if len(locs) != 1 {
			t.Errorf("location was deleted; got %d locations", len(locs))
		}
	})

	t.Run("items in descendant", func(t *testing.T) {
		env := newTestEnv(t)
		env.seed(t,
			[]domain.Location{
				{ID: "parent", Name: "Pai", Type: "caixa"},
				{ID: "child", Name: "Filho", Type: "pasta", ParentID: "parent"},
			},
			[]domain.InventoryItem{{ID: "i1", LocationID: "child", Quantity: 1}},
		)

		rec := env.do(t, http.MethodDelete, "/api/locations/parent", nil)
		if rec.Code != http.StatusConflict {
			t.Fatalf("DELETE status = %d, want %d", rec.Code, http.StatusConflict)
		}
	})
}

func TestDeleteCascadeRemovesDescendantsAndItems(t *testing.T) {
	env := newTestEnv(t)
	env.seed(t,
		[]domain.Location{
			{ID: "root", Name: "Raiz", Type: "caixa"},
			{ID: "child", Name: "Filho", Type: "pasta", ParentID: "root"},
			{ID: "grandchild", Name: "Neto", Type: "pasta", ParentID: "child"},
			{ID: "other", Name: "Outro", Type: "caixa"},
		},
		[]domain.InventoryItem{
			{ID: "i1", LocationID: "root", Quantity: 1},
			{ID: "i2", LocationID: "child", Quantity: 2},
			{ID: "i3", LocationID: "grandchild", Quantity: 3},
			{ID: "i4", LocationID: "other", Quantity: 4},
		},
	)

	rec := env.do(t, http.MethodDelete, "/api/locations/root?cascade=true", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE status = %d, want %d (body %s)", rec.Code, http.StatusNoContent, rec.Body.String())
	}

	locs, err := env.locations.Read()
	if err != nil {
		t.Fatalf("read locations: %v", err)
	}
	if len(locs) != 1 || locs[0].ID != "other" {
		t.Errorf("locations after cascade = %+v, want only %q", locs, "other")
	}

	items, err := env.items.Read()
	if err != nil {
		t.Fatalf("read items: %v", err)
	}
	if len(items) != 1 || items[0].ID != "i4" {
		t.Errorf("items after cascade = %+v, want only %q", items, "i4")
	}

	rec = env.do(t, http.MethodDelete, "/api/locations/unknown?cascade=true", nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("DELETE unknown status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
