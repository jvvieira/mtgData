package api

import (
	"net/http"

	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/store"
)

// Handlers carries the dependencies shared by the HTTP handlers.
type Handlers struct {
	Locations *store.File[domain.Location]
	Items     *store.File[domain.InventoryItem]
}

// NewRouter builds the HTTP router for the API.
func NewRouter(h *Handlers) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /api/locations", h.listLocations)
	mux.HandleFunc("POST /api/locations", h.createLocation)
	mux.HandleFunc("PATCH /api/locations/{id}", h.patchLocation)
	mux.HandleFunc("DELETE /api/locations/{id}", h.deleteLocation)
	mux.HandleFunc("POST /api/locations/{id}/import", h.importLocationCSV)
	return mux
}
