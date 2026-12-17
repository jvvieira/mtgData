package api

import (
	"net/http"

	"jvvieira-mtgdata/internal/want"
)

func (h *Handlers) getGeneralWant(w http.ResponseWriter, r *http.Request) {
	decks, err := h.Decks.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read decks")
		return
	}
	items, err := h.Items.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read inventory")
		return
	}
	includeBasics := r.URL.Query().Get("includeBasics") == "true"
	rows := want.General(decks, items, includeBasics)
	writeJSON(w, http.StatusOK, map[string]any{"rows": rows})
}
