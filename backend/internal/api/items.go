package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"jvvieira-mtgdata/internal/cardname"
	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/scryfall"
)

var errItemNotFound = errors.New("item not found")

type addItemInput struct {
	ScryfallID      string `json:"scryfallId"`
	OracleID        string `json:"oracleId"`
	SetCode         string `json:"setCode"`
	CollectorNumber string `json:"collectorNumber"`
	Quantity        int    `json:"quantity"`
	Condition       string `json:"condition"`
	Language        string `json:"language"`
}

type patchItemInput struct {
	Quantity   *int    `json:"quantity"`
	LocationID *string `json:"locationId"`
	Condition  *string `json:"condition"`
	Language   *string `json:"language"`
}

func (h *Handlers) searchCards(w http.ResponseWriter, r *http.Request) {
	if h.Scryfall == nil {
		writeError(w, http.StatusServiceUnavailable, "card search not configured")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, map[string]any{"cards": []scryfall.Card{}})
		return
	}
	cards, err := h.Scryfall.Search(r.Context(), q)
	if err != nil {
		if scryfall.IsNotFound(err) {
			writeJSON(w, http.StatusOK, map[string]any{"cards": []scryfall.Card{}})
			return
		}
		writeError(w, http.StatusBadGateway, "card search failed")
		return
	}
	if cards == nil {
		cards = []scryfall.Card{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"cards": cards})
}

func (h *Handlers) addLocationItem(w http.ResponseWriter, r *http.Request) {
	locationID := r.PathValue("id")
	locations, err := h.Locations.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read locations")
		return
	}
	if !containsLocation(locations, locationID) {
		writeError(w, http.StatusNotFound, "location not found")
		return
	}

	var in addItemInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	in.SetCode = strings.TrimSpace(in.SetCode)
	in.CollectorNumber = strings.TrimSpace(in.CollectorNumber)
	in.Condition = strings.TrimSpace(in.Condition)
	in.Language = strings.TrimSpace(in.Language)
	if in.SetCode == "" || in.CollectorNumber == "" {
		writeError(w, http.StatusBadRequest, "setCode and collectorNumber are required")
		return
	}
	if in.Quantity < 1 {
		writeError(w, http.StatusBadRequest, "quantity must be >= 1")
		return
	}
	if h.Scryfall == nil {
		writeError(w, http.StatusServiceUnavailable, "card lookup not configured")
		return
	}
	card, err := h.Scryfall.CardBySetNumber(r.Context(), in.SetCode, in.CollectorNumber)
	if err != nil {
		if scryfall.IsNotFound(err) {
			writeError(w, http.StatusNotFound, "card not found")
			return
		}
		writeError(w, http.StatusBadGateway, "card lookup failed")
		return
	}

	cmc := card.CMC
	item := domain.InventoryItem{
		ID:              newID(),
		ScryfallID:      card.ID,
		OracleID:        card.OracleID,
		LocationID:      locationID,
		NameEn:          card.Name,
		SetCode:         card.Set,
		CollectorNumber: card.CollectorNumber,
		Quantity:        in.Quantity,
		Condition:       in.Condition,
		Language:        in.Language,
		Rarity:          card.Rarity,
		Colors:          append([]string{}, card.Colors...),
		CMC:             &cmc,
		ImageSmall:      card.ImageThumb,
		ImageNormal:     card.ImageGrid,
		FaceImages:      append([]string{}, card.FaceImages...),
		Enriched:        true,
		Manual:          true,
		NameKey:         cardname.Key(card.Name),
		TypeLine:        card.TypeLine,
	}
	if item.Colors == nil {
		item.Colors = []string{}
	}
	if item.SetCode == "" {
		item.SetCode = strings.ToLower(in.SetCode)
	}
	if item.CollectorNumber == "" {
		item.CollectorNumber = in.CollectorNumber
	}

	if err := h.Items.Update(func(items []domain.InventoryItem) ([]domain.InventoryItem, error) {
		return append(items, item), nil
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save item")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handlers) patchItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var patch patchItemInput
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if patch.Quantity != nil && *patch.Quantity < 1 {
		writeError(w, http.StatusBadRequest, "quantity must be >= 1")
		return
	}
	if patch.LocationID != nil {
		locID := strings.TrimSpace(*patch.LocationID)
		if locID == "" {
			writeError(w, http.StatusBadRequest, "locationId is required")
			return
		}
		locations, err := h.Locations.Read()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not read locations")
			return
		}
		if !containsLocation(locations, locID) {
			writeError(w, http.StatusNotFound, "location not found")
			return
		}
		patch.LocationID = &locID
	}

	var updated domain.InventoryItem
	err := h.Items.Update(func(items []domain.InventoryItem) ([]domain.InventoryItem, error) {
		for i := range items {
			if items[i].ID != id {
				continue
			}
			if !items[i].Manual {
				return nil, errImportedItem
			}
			if patch.Quantity != nil {
				items[i].Quantity = *patch.Quantity
			}
			if patch.LocationID != nil {
				items[i].LocationID = *patch.LocationID
			}
			if patch.Condition != nil {
				items[i].Condition = strings.TrimSpace(*patch.Condition)
			}
			if patch.Language != nil {
				items[i].Language = strings.TrimSpace(*patch.Language)
			}
			updated = items[i]
			return items, nil
		}
		return nil, errItemNotFound
	})
	if errors.Is(err, errItemNotFound) {
		writeError(w, http.StatusNotFound, "item not found")
		return
	}
	if errors.Is(err, errImportedItem) {
		writeError(w, http.StatusConflict, "imported items cannot be edited")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save item")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

var errImportedItem = errors.New("imported item")

func (h *Handlers) deleteItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := h.Items.Update(func(items []domain.InventoryItem) ([]domain.InventoryItem, error) {
		kept := items[:0]
		found := false
		for _, it := range items {
			if it.ID == id {
				if !it.Manual {
					return nil, errImportedItem
				}
				found = true
				continue
			}
			kept = append(kept, it)
		}
		if !found {
			return nil, errItemNotFound
		}
		return kept, nil
	})
	if errors.Is(err, errItemNotFound) {
		writeError(w, http.StatusNotFound, "item not found")
		return
	}
	if errors.Is(err, errImportedItem) {
		writeError(w, http.StatusConflict, "imported items cannot be deleted")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save item")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
