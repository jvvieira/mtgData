package api

import (
	"net/http"

	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/enrich"
	"jvvieira-mtgdata/internal/scryfall"
	"jvvieira-mtgdata/internal/store"
)

// Handlers carries the dependencies shared by the HTTP handlers.
type Handlers struct {
	Locations *store.File[domain.Location]
	Items     *store.File[domain.InventoryItem]
	Decks     *store.File[domain.Deck]
	WishLists *store.File[domain.WishList]
	Scryfall  scryfall.Client
	Enrich    *enrich.Service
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
	mux.HandleFunc("GET /api/decks", h.listDecks)
	mux.HandleFunc("POST /api/decks", h.createDeck)
	mux.HandleFunc("GET /api/decks/{id}", h.getDeck)
	mux.HandleFunc("PATCH /api/decks/{id}", h.patchDeck)
	mux.HandleFunc("DELETE /api/decks/{id}", h.deleteDeck)
	mux.HandleFunc("POST /api/decks/{id}/cards", h.addDeckCard)
	mux.HandleFunc("PATCH /api/decks/{id}/cards/{cardId}", h.patchDeckCard)
	mux.HandleFunc("POST /api/decks/{id}/cards/{cardId}/resolve", h.resolveDeckCard)
	mux.HandleFunc("DELETE /api/decks/{id}/cards/{cardId}", h.deleteDeckCard)
	mux.HandleFunc("GET /api/decks/{id}/want", h.getDeckWant)
	mux.HandleFunc("GET /api/want", h.getGeneralWant)
	mux.HandleFunc("GET /api/wishlists", h.listWishLists)
	mux.HandleFunc("POST /api/wishlists", h.createWishList)
	mux.HandleFunc("GET /api/wishlists/{id}", h.getWishList)
	mux.HandleFunc("PATCH /api/wishlists/{id}", h.patchWishList)
	mux.HandleFunc("DELETE /api/wishlists/{id}", h.deleteWishList)
	mux.HandleFunc("POST /api/wishlists/{id}/cards", h.addWishCard)
	mux.HandleFunc("PATCH /api/wishlists/{id}/cards/{cardId}", h.patchWishCard)
	mux.HandleFunc("DELETE /api/wishlists/{id}/cards/{cardId}", h.deleteWishCard)
	mux.HandleFunc("GET /api/wishlists/{id}/want", h.getWishListWant)
	mux.HandleFunc("POST /api/enrichment", h.runEnrichment)
	mux.HandleFunc("GET /api/inventory", h.listInventory)
	mux.HandleFunc("GET /api/cards/search", h.searchCards)
	mux.HandleFunc("POST /api/locations/{id}/items", h.addLocationItem)
	mux.HandleFunc("PATCH /api/items/{id}", h.patchItem)
	mux.HandleFunc("DELETE /api/items/{id}", h.deleteItem)
	return mux
}
