package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"jvvieira-mtgdata/internal/domain"
)

func multipartCSV(t *testing.T, fieldName, filename string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile(fieldName, filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	return &body, w.FormDataContentType()
}

func doImport(t *testing.T, router http.Handler, locationID string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	body, contentType := multipartCSV(t, "file", "export.csv", content)
	req := httptest.NewRequest(http.MethodPost, "/api/locations/"+locationID+"/import", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func sampleCSV(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "importer", "testdata", "sample.csv"))
	if err != nil {
		t.Fatalf("read sample csv: %v", err)
	}
	return b
}

func smallCSV() []byte {
	header := `"Edicao (PTBR)","Edicao (EN)","Edicao (Sigla)","Card (PT)","Card (EN)",Quantidade,"Qualidade (M NM SP MP HP D)","Idioma (BR EN DE ES FR IT JP KO RU TW)","Raridade (M R U C)","Cor (W U B R G M A L)",Extras,"Card #",Comentario`
	row := `"Alara Reunida","Alara Reborn",arb,"Arquitetos do Arbitrio","Architects of Will",4,,,C,M,,17,`
	return []byte(header + "\n" + row + "\n")
}

func TestImportReplacesOnlyTargetLocation(t *testing.T) {
	env := newTestEnv(t)
	env.seed(t,
		[]domain.Location{
			{ID: "loc-a", Name: "A", Type: "caixa"},
			{ID: "loc-b", Name: "B", Type: "caixa"},
		},
		[]domain.InventoryItem{
			{ID: "old-a", LocationID: "loc-a", NameEn: "Keep Me", Quantity: 1},
			{ID: "old-b", LocationID: "loc-b", NameEn: "Replace Me", Quantity: 2},
		},
	)

	rec := doImport(t, env.router, "loc-b", smallCSV())
	if rec.Code != http.StatusOK {
		t.Fatalf("POST import status = %d, want %d (body %s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var resp importResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Imported != 1 {
		t.Errorf("Imported = %d, want 1", resp.Imported)
	}
	if resp.Pending != 1 {
		t.Errorf("Pending = %d, want 1 (all new items are unenriched)", resp.Pending)
	}

	items, err := env.items.Read()
	if err != nil {
		t.Fatalf("read items: %v", err)
	}

	var locA, locB []domain.InventoryItem
	for _, it := range items {
		switch it.LocationID {
		case "loc-a":
			locA = append(locA, it)
		case "loc-b":
			locB = append(locB, it)
		}
	}
	if len(locA) != 1 || locA[0].NameEn != "Keep Me" {
		t.Errorf("loc-a items = %+v, want only Keep Me", locA)
	}
	if len(locB) != 1 {
		t.Fatalf("loc-b items = %+v, want exactly 1 imported item", locB)
	}
	if locB[0].NameEn != "Architects of Will" {
		t.Errorf("loc-b imported NameEn = %q, want %q", locB[0].NameEn, "Architects of Will")
	}
	if locB[0].ID == "" {
		t.Error("imported item ID is empty")
	}
	if locB[0].LocationID != "loc-b" {
		t.Errorf("imported LocationID = %q, want %q", locB[0].LocationID, "loc-b")
	}
	if locB[0].Enriched {
		t.Error("imported item should not be enriched yet")
	}
}

func TestImportUnknownLocationReturns404(t *testing.T) {
	env := newTestEnv(t)

	rec := doImport(t, env.router, "missing", smallCSV())
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}

func TestImportBadCSVReturns400(t *testing.T) {
	env := newTestEnv(t)
	env.seed(t, []domain.Location{{ID: "loc-1", Name: "Box", Type: "caixa"}}, nil)

	rec := doImport(t, env.router, "loc-1", []byte("Name,Qty\nBolt,1\n"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "error") {
		t.Errorf("body = %s, want error message", rec.Body.String())
	}

	items, err := env.items.Read()
	if err != nil {
		t.Fatalf("read items: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("items after bad import = %+v, want none", items)
	}
}
