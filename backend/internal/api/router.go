package api

import "net/http"

// Handlers carries the dependencies shared by the HTTP handlers. It is empty
// until the first stores and services are added by later tasks.
type Handlers struct{}

// NewRouter builds the HTTP router for the API.
func NewRouter(h *Handlers) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return mux
}
