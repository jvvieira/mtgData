package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"jvvieira-mtgdata/internal/cardname"
	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/want"
)

var errWishListNotFound = errors.New("wishlist not found")
var errWishCardNotFound = errors.New("wish card not found")

type wishListInput struct {
	Name string `json:"name"`
}
type wishListPatch struct {
	Name *string `json:"name"`
}
type wishCardInput struct {
	ScryfallID      string   `json:"scryfallId"`
	OracleID        string   `json:"oracleId"`
	NameEN          string   `json:"nameEn"`
	SetCode         string   `json:"setCode"`
	CollectorNumber string   `json:"collectorNumber"`
	Quantity        int      `json:"quantity"`
	ImageSmall      string   `json:"imageSmall"`
	CMC             *float64 `json:"cmc"`
	Colors          []string `json:"colors"`
	TypeLine        string   `json:"typeLine"`
}
type wishCardPatch struct {
	Quantity *int `json:"quantity"`
}

func (h *Handlers) listWishLists(w http.ResponseWriter, r *http.Request) {
	lists, err := h.WishLists.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read wish lists")
		return
	}
	writeJSON(w, http.StatusOK, lists)
}

func (h *Handlers) createWishList(w http.ResponseWriter, r *http.Request) {
	var in wishListInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	wl := domain.WishList{ID: newID(), Name: name, CreatedAt: time.Now().UTC().Format(time.RFC3339), Cards: []domain.WishCard{}}
	if err := h.WishLists.Update(func(lists []domain.WishList) ([]domain.WishList, error) { return append(lists, wl), nil }); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save wish list")
		return
	}
	writeJSON(w, http.StatusCreated, wl)
}

func (h *Handlers) getWishList(w http.ResponseWriter, r *http.Request) {
	wl, err := h.findWishList(r.PathValue("id"))
	if errors.Is(err, errWishListNotFound) {
		writeError(w, http.StatusNotFound, "wish list not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read wish list")
		return
	}
	writeJSON(w, http.StatusOK, wl)
}

func (h *Handlers) patchWishList(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var patch wishListPatch
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if patch.Name != nil {
		name := strings.TrimSpace(*patch.Name)
		if name == "" {
			writeError(w, http.StatusBadRequest, "name is required")
			return
		}
		patch.Name = &name
	}
	var updated domain.WishList
	err := h.WishLists.Update(func(lists []domain.WishList) ([]domain.WishList, error) {
		for i := range lists {
			if lists[i].ID != id {
				continue
			}
			if patch.Name != nil {
				lists[i].Name = *patch.Name
			}
			updated = lists[i]
			return lists, nil
		}
		return nil, errWishListNotFound
	})
	if errors.Is(err, errWishListNotFound) {
		writeError(w, http.StatusNotFound, "wish list not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save wish list")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handlers) deleteWishList(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := h.WishLists.Update(func(lists []domain.WishList) ([]domain.WishList, error) {
		kept := lists[:0]
		found := false
		for _, l := range lists {
			if l.ID == id {
				found = true
				continue
			}
			kept = append(kept, l)
		}
		if !found {
			return nil, errWishListNotFound
		}
		return kept, nil
	})
	if errors.Is(err, errWishListNotFound) {
		writeError(w, http.StatusNotFound, "wish list not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save wish list")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) addWishCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in wishCardInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	name := strings.TrimSpace(in.NameEN)
	if name == "" {
		writeError(w, http.StatusBadRequest, "nameEn is required")
		return
	}
	if in.Quantity < 1 {
		writeError(w, http.StatusBadRequest, "quantity must be >= 1")
		return
	}
	card := domain.WishCard{
		ID:              newID(),
		ScryfallID:      strings.TrimSpace(in.ScryfallID),
		OracleID:        strings.TrimSpace(in.OracleID),
		NameEN:          name,
		NameKey:         cardname.Key(name),
		SetCode:         strings.TrimSpace(in.SetCode),
		CollectorNumber: strings.TrimSpace(in.CollectorNumber),
		Quantity:        in.Quantity,
		ImageSmall:      strings.TrimSpace(in.ImageSmall),
		CMC:             in.CMC,
		Colors:          append([]string{}, in.Colors...),
		TypeLine:        strings.TrimSpace(in.TypeLine),
	}
	err := h.WishLists.Update(func(lists []domain.WishList) ([]domain.WishList, error) {
		for i := range lists {
			if lists[i].ID == id {
				lists[i].Cards = append(lists[i].Cards, card)
				return lists, nil
			}
		}
		return nil, errWishListNotFound
	})
	if errors.Is(err, errWishListNotFound) {
		writeError(w, http.StatusNotFound, "wish list not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save wish list")
		return
	}
	writeJSON(w, http.StatusCreated, card)
	h.triggerWishResolution()
}

func (h *Handlers) patchWishCard(w http.ResponseWriter, r *http.Request) {
	listID, cardID := r.PathValue("id"), r.PathValue("cardId")
	var patch wishCardPatch
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if patch.Quantity != nil && *patch.Quantity < 1 {
		writeError(w, http.StatusBadRequest, "quantity must be >= 1")
		return
	}
	var updated domain.WishCard
	err := h.WishLists.Update(func(lists []domain.WishList) ([]domain.WishList, error) {
		for i := range lists {
			if lists[i].ID != listID {
				continue
			}
			for j := range lists[i].Cards {
				if lists[i].Cards[j].ID != cardID {
					continue
				}
				if patch.Quantity != nil {
					lists[i].Cards[j].Quantity = *patch.Quantity
				}
				updated = lists[i].Cards[j]
				return lists, nil
			}
			return nil, errWishCardNotFound
		}
		return nil, errWishListNotFound
	})
	if errors.Is(err, errWishListNotFound) {
		writeError(w, http.StatusNotFound, "wish list not found")
		return
	}
	if errors.Is(err, errWishCardNotFound) {
		writeError(w, http.StatusNotFound, "wish card not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save wish list")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handlers) deleteWishCard(w http.ResponseWriter, r *http.Request) {
	listID, cardID := r.PathValue("id"), r.PathValue("cardId")
	err := h.WishLists.Update(func(lists []domain.WishList) ([]domain.WishList, error) {
		for i := range lists {
			if lists[i].ID != listID {
				continue
			}
			kept := lists[i].Cards[:0]
			found := false
			for _, c := range lists[i].Cards {
				if c.ID == cardID {
					found = true
					continue
				}
				kept = append(kept, c)
			}
			if !found {
				return nil, errWishCardNotFound
			}
			lists[i].Cards = kept
			return lists, nil
		}
		return nil, errWishListNotFound
	})
	if errors.Is(err, errWishListNotFound) || errors.Is(err, errWishCardNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save wish list")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) getWishListWant(w http.ResponseWriter, r *http.Request) {
	wl, err := h.findWishList(r.PathValue("id"))
	if errors.Is(err, errWishListNotFound) {
		writeError(w, http.StatusNotFound, "wish list not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read wish list")
		return
	}
	items, err := h.Items.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read inventory")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": want.ForWishList(wl, items)})
}

func (h *Handlers) findWishList(id string) (domain.WishList, error) {
	lists, err := h.WishLists.Read()
	if err != nil {
		return domain.WishList{}, err
	}
	for _, l := range lists {
		if l.ID == id {
			return l, nil
		}
	}
	return domain.WishList{}, errWishListNotFound
}
