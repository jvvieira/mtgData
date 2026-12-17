package api

import (
	"context"
	"log"
	"net/http"
	"time"
)

type enrichmentResponse struct {
	Inventory struct {
		Enriched  int `json:"enriched"`
		Remaining int `json:"remaining"`
	} `json:"inventory"`
	Decks     int `json:"decks"`
	WishLists int `json:"wishLists"`
}

func (h *Handlers) runEnrichment(w http.ResponseWriter, r *http.Request) {
	if h.Enrich == nil {
		writeError(w, http.StatusServiceUnavailable, "enrichment not configured")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()

	invEnriched, invRemaining, err := h.Enrich.EnrichInventory(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not enrich inventory")
		return
	}
	decksResolved, _, err := h.Enrich.ResolveDeckCards(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not resolve deck cards")
		return
	}
	wishesResolved, _, err := h.Enrich.ResolveWishCards(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not resolve wish cards")
		return
	}

	var resp enrichmentResponse
	resp.Inventory.Enriched = invEnriched
	resp.Inventory.Remaining = invRemaining
	resp.Decks = decksResolved
	resp.WishLists = wishesResolved
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handlers) triggerInventoryEnrichment() {
	if h.Enrich == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if _, _, err := h.Enrich.EnrichInventory(ctx); err != nil {
			log.Printf("inventory enrichment: %v", err)
		}
	}()
}

func (h *Handlers) triggerDeckResolution() {
	if h.Enrich == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if _, _, err := h.Enrich.ResolveDeckCards(ctx); err != nil {
			log.Printf("deck resolution: %v", err)
		}
	}()
}

func (h *Handlers) triggerWishResolution() {
	if h.Enrich == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if _, _, err := h.Enrich.ResolveWishCards(ctx); err != nil {
			log.Printf("wishlist resolution: %v", err)
		}
	}()
}
