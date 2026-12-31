package scryfall

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestAutocompleteParsesNames(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cards/autocomplete" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if r.URL.Query().Get("q") != "atra" {
			t.Fatalf("q=%q", r.URL.Query().Get("q"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []string{"Atraxa, Praetors' Voice", "Atraxa's Fall"}})
	}))
	defer srv.Close()

	c := NewHTTP(srv.URL)
	got, err := c.Autocomplete(context.Background(), "atra")
	if err != nil {
		t.Fatalf("Autocomplete: %v", err)
	}
	if len(got) != 2 || got[0] != "Atraxa, Praetors' Voice" {
		t.Fatalf("got=%v", got)
	}
}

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

func TestCardBySetNumberMapsFieldsAndImages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cards/arb/17" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if ua := r.Header.Get("User-Agent"); ua == "" {
			t.Fatalf("missing User-Agent")
		}
		if accept := r.Header.Get("Accept"); accept == "" {
			t.Fatalf("missing Accept")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "abc", "name": "Architects of Will", "set": "arb", "collector_number": "17",
			"cmc": 4.0, "colors": []string{"U", "B", "R"}, "rarity": "common",
			"type_line":  "Artifact Creature — Human Wizard",
			"image_uris": map[string]any{"small": "https://img/s.jpg", "normal": "https://img/n.jpg"},
		})
	}))
	defer srv.Close()

	c := NewHTTP(srv.URL)
	card, err := c.CardBySetNumber(context.Background(), "arb", "17")
	if err != nil {
		t.Fatalf("CardBySetNumber: %v", err)
	}
	if card.Name != "Architects of Will" || card.Set != "arb" || card.CollectorNumber != "17" {
		t.Fatalf("card=%+v", card)
	}
	if card.CMC != 4.0 || card.Rarity != "common" || card.TypeLine != "Artifact Creature — Human Wizard" {
		t.Fatalf("card=%+v", card)
	}
	if len(card.Colors) != 3 || card.Colors[0] != "U" {
		t.Fatalf("colors=%v", card.Colors)
	}
	if card.ImageThumb != "https://img/s.jpg" || card.ImageGrid != "https://img/n.jpg" {
		t.Fatalf("images thumb=%q grid=%q", card.ImageThumb, card.ImageGrid)
	}
}

func TestCardBySetNumberMapsFaceImages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "cecil", "oracle_id": "oracle-cecil", "name": "Cecil, Dark Knight // Cecil, Redeemed Paladin",
			"set": "fin", "collector_number": "91", "cmc": 1.0, "rarity": "rare",
			"type_line": "Legendary Creature — Human Knight // Legendary Creature — Human Knight",
			"card_faces": []map[string]any{
				{"name": "Cecil, Dark Knight", "image_uris": map[string]any{"small": "https://img/s-front.jpg", "normal": "https://img/n-front.jpg"}},
				{"name": "Cecil, Redeemed Paladin", "image_uris": map[string]any{"small": "https://img/s-back.jpg", "normal": "https://img/n-back.jpg"}},
			},
		})
	}))
	defer srv.Close()

	c := NewHTTP(srv.URL)
	card, err := c.CardBySetNumber(context.Background(), "fin", "91")
	if err != nil {
		t.Fatalf("CardBySetNumber: %v", err)
	}
	if card.ImageThumb != "https://img/s-front.jpg" || card.ImageGrid != "https://img/n-front.jpg" {
		t.Fatalf("images thumb=%q grid=%q", card.ImageThumb, card.ImageGrid)
	}
	if len(card.FaceImages) != 2 || card.FaceImages[0] != "https://img/n-front.jpg" || card.FaceImages[1] != "https://img/n-back.jpg" {
		t.Fatalf("faceImages=%v", card.FaceImages)
	}
}

func TestCachedClientAvoidsSecondRequest(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "abc", "name": "Architects of Will", "set": "arb", "collector_number": "17",
			"cmc": 4.0, "colors": []string{"U"}, "rarity": "common", "type_line": "Artifact Creature",
			"image_uris": map[string]any{"small": "s", "normal": "n"},
		})
	}))
	defer srv.Close()

	cachePath := filepath.Join(t.TempDir(), "scryfall_cache.json")
	c := NewCached(NewHTTP(srv.URL), cachePath)
	ctx := context.Background()
	if _, err := c.CardBySetNumber(ctx, "arb", "17"); err != nil {
		t.Fatalf("first: %v", err)
	}
	if _, err := c.CardBySetNumber(ctx, "arb", "17"); err != nil {
		t.Fatalf("second: %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits=%d, want 1", hits.Load())
	}
}

func TestCachePersistsAcrossInstances(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "abc", "name": "Architects of Will", "set": "arb", "collector_number": "17",
			"cmc": 4.0, "colors": []string{"U"}, "rarity": "common", "type_line": "Artifact Creature",
			"image_uris": map[string]any{"small": "s", "normal": "n"},
		})
	}))
	defer srv.Close()

	cachePath := filepath.Join(t.TempDir(), "scryfall_cache.json")
	ctx := context.Background()
	c1 := NewCached(NewHTTP(srv.URL), cachePath)
	if _, err := c1.CardBySetNumber(ctx, "arb", "17"); err != nil {
		t.Fatalf("first: %v", err)
	}
	c2 := NewCached(NewHTTP(srv.URL), cachePath)
	card, err := c2.CardBySetNumber(ctx, "arb", "17")
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if card.Name != "Architects of Will" {
		t.Fatalf("card=%+v", card)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits=%d, want 1", hits.Load())
	}
}

func Test404ReturnsNotFoundError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"object": "error", "code": "not_found"})
	}))
	defer srv.Close()
	c := NewHTTP(srv.URL)
	_, err := c.CardByName(context.Background(), "Nope")
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsNotFound(err) {
		t.Fatalf("err=%v, want not found", err)
	}
}
