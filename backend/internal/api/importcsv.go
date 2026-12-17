package api

import (
	"net/http"

	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/importer"
)

type importResponse struct {
	Imported int      `json:"imported"`
	Warnings []string `json:"warnings"`
	Pending  int      `json:"pending"`
}

func (h *Handlers) importLocationCSV(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	locations, err := h.Locations.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read locations")
		return
	}
	if !containsLocation(locations, id) {
		writeError(w, http.StatusNotFound, "location not found")
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	result, err := importer.ParseDelverLens(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	for i := range result.Items {
		result.Items[i].ID = newID()
		result.Items[i].LocationID = id
	}

	err = h.Items.Update(func(items []domain.InventoryItem) ([]domain.InventoryItem, error) {
		kept := make([]domain.InventoryItem, 0, len(items))
		for _, item := range items {
			if item.LocationID != id {
				kept = append(kept, item)
			}
		}
		return append(kept, result.Items...), nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save inventory")
		return
	}

	pending := 0
	for _, item := range result.Items {
		if !item.Enriched {
			pending++
		}
	}
	warnings := result.Warnings
	if warnings == nil {
		warnings = []string{}
	}
	writeJSON(w, http.StatusOK, importResponse{
		Imported: len(result.Items),
		Warnings: warnings,
		Pending:  pending,
	})
	h.triggerInventoryEnrichment()
}
