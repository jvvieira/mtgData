package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"jvvieira-mtgdata/internal/cardname"
	"jvvieira-mtgdata/internal/decklist"
	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/scryfall"
	"jvvieira-mtgdata/internal/want"
)

var errDeckNotFound = errors.New("deck not found")
var errDeckCardNotFound = errors.New("deck card not found")

type deckInput struct {
	Name   string `json:"name"`
	Pool   string `json:"pool"`
	Format string `json:"format"`
	Text   string `json:"text"`
}

type deckPatch struct {
	Name   *string `json:"name"`
	Pool   *string `json:"pool"`
	Format *string `json:"format"`
	Text   *string `json:"text"`
}

type deckCardInput struct {
	ScryfallID      string   `json:"scryfallId"`
	OracleID        string   `json:"oracleId"`
	NameEN          string   `json:"nameEn"`
	SetCode         string   `json:"setCode"`
	CollectorNumber string   `json:"collectorNumber"`
	Quantity        int      `json:"quantity"`
	Section         string   `json:"section"`
	ImageSmall      string   `json:"imageSmall"`
	CMC             *float64 `json:"cmc"`
	Colors          []string `json:"colors"`
	TypeLine        string   `json:"typeLine"`
}

type deckCardPatch struct {
	Quantity *int    `json:"quantity"`
	Section  *string `json:"section"`
}

func (h *Handlers) listDecks(w http.ResponseWriter, r *http.Request) {
	decks, err := h.Decks.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read decks")
		return
	}
	writeJSON(w, http.StatusOK, decks)
}

func (h *Handlers) createDeck(w http.ResponseWriter, r *http.Request) {
	var in deckInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if !validPool(in.Pool) {
		writeError(w, http.StatusBadRequest, "pool must be exclusive or shared")
		return
	}
	format := strings.TrimSpace(in.Format)
	if !validFormat(format) {
		writeError(w, http.StatusBadRequest, "invalid format")
		return
	}

	cards, warnings, err := deckCardsFromText(in.Text)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = warnings

	deck := domain.Deck{
		ID:        newID(),
		Name:      name,
		Pool:      in.Pool,
		Format:    format,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Cards:     cards,
	}
	if err := h.Decks.Update(func(decks []domain.Deck) ([]domain.Deck, error) {
		return append(decks, deck), nil
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save deck")
		return
	}
	writeJSON(w, http.StatusCreated, deck)
	h.triggerDeckResolution()
}

func (h *Handlers) getDeck(w http.ResponseWriter, r *http.Request) {
	deck, err := h.findDeck(r.PathValue("id"))
	if errors.Is(err, errDeckNotFound) {
		writeError(w, http.StatusNotFound, "deck not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read deck")
		return
	}
	writeJSON(w, http.StatusOK, deck)
}

func (h *Handlers) patchDeck(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var patch deckPatch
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
	if patch.Pool != nil && !validPool(*patch.Pool) {
		writeError(w, http.StatusBadRequest, "pool must be exclusive or shared")
		return
	}
	if patch.Format != nil {
		format := strings.TrimSpace(*patch.Format)
		if !validFormat(format) {
			writeError(w, http.StatusBadRequest, "invalid format")
			return
		}
		patch.Format = &format
	}
	var replacement []domain.DeckCard
	if patch.Text != nil {
		cards, _, err := deckCardsFromText(*patch.Text)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		replacement = cards
	}

	var updated domain.Deck
	err := h.Decks.Update(func(decks []domain.Deck) ([]domain.Deck, error) {
		for i := range decks {
			if decks[i].ID != id {
				continue
			}
			if patch.Name != nil {
				decks[i].Name = *patch.Name
			}
			if patch.Pool != nil {
				decks[i].Pool = *patch.Pool
			}
			if patch.Format != nil {
				decks[i].Format = *patch.Format
			}
			if patch.Text != nil {
				decks[i].Cards = replacement
			}
			updated = decks[i]
			return decks, nil
		}
		return nil, errDeckNotFound
	})
	if errors.Is(err, errDeckNotFound) {
		writeError(w, http.StatusNotFound, "deck not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save deck")
		return
	}
	writeJSON(w, http.StatusOK, updated)
	if patch.Text != nil {
		h.triggerDeckResolution()
	}
}

func (h *Handlers) deleteDeck(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := h.Decks.Update(func(decks []domain.Deck) ([]domain.Deck, error) {
		kept := decks[:0]
		found := false
		for _, d := range decks {
			if d.ID == id {
				found = true
				continue
			}
			kept = append(kept, d)
		}
		if !found {
			return nil, errDeckNotFound
		}
		return kept, nil
	})
	if errors.Is(err, errDeckNotFound) {
		writeError(w, http.StatusNotFound, "deck not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save deck")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) addDeckCard(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in deckCardInput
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
	section := strings.TrimSpace(in.Section)
	if section == "" {
		section = "mainboard"
	}
	if !validSection(section) {
		writeError(w, http.StatusBadRequest, "invalid section")
		return
	}

	card := domain.DeckCard{
		ID:              newID(),
		ScryfallID:      strings.TrimSpace(in.ScryfallID),
		OracleID:        strings.TrimSpace(in.OracleID),
		NameEN:          name,
		NameKey:         cardname.Key(name),
		SetCode:         strings.TrimSpace(in.SetCode),
		CollectorNumber: strings.TrimSpace(in.CollectorNumber),
		Quantity:        in.Quantity,
		Section:         section,
		ImageSmall:      strings.TrimSpace(in.ImageSmall),
		CMC:             in.CMC,
		Colors:          append([]string{}, in.Colors...),
		TypeLine:        strings.TrimSpace(in.TypeLine),
	}

	err := h.Decks.Update(func(decks []domain.Deck) ([]domain.Deck, error) {
		for i := range decks {
			if decks[i].ID != id {
				continue
			}
			decks[i].Cards = append(decks[i].Cards, card)
			return decks, nil
		}
		return nil, errDeckNotFound
	})
	if errors.Is(err, errDeckNotFound) {
		writeError(w, http.StatusNotFound, "deck not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save deck")
		return
	}
	writeJSON(w, http.StatusCreated, card)
}

func (h *Handlers) patchDeckCard(w http.ResponseWriter, r *http.Request) {
	deckID := r.PathValue("id")
	cardID := r.PathValue("cardId")
	var patch deckCardPatch
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if patch.Quantity != nil && *patch.Quantity < 1 {
		writeError(w, http.StatusBadRequest, "quantity must be >= 1")
		return
	}
	if patch.Section != nil {
		s := strings.TrimSpace(*patch.Section)
		if !validSection(s) {
			writeError(w, http.StatusBadRequest, "invalid section")
			return
		}
		patch.Section = &s
	}

	var updated domain.DeckCard
	err := h.Decks.Update(func(decks []domain.Deck) ([]domain.Deck, error) {
		for i := range decks {
			if decks[i].ID != deckID {
				continue
			}
			for j := range decks[i].Cards {
				if decks[i].Cards[j].ID != cardID {
					continue
				}
				if patch.Quantity != nil {
					decks[i].Cards[j].Quantity = *patch.Quantity
				}
				if patch.Section != nil {
					decks[i].Cards[j].Section = *patch.Section
				}
				updated = decks[i].Cards[j]
				return decks, nil
			}
			return nil, errDeckCardNotFound
		}
		return nil, errDeckNotFound
	})
	if errors.Is(err, errDeckNotFound) {
		writeError(w, http.StatusNotFound, "deck not found")
		return
	}
	if errors.Is(err, errDeckCardNotFound) {
		writeError(w, http.StatusNotFound, "deck card not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save deck")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handlers) deleteDeckCard(w http.ResponseWriter, r *http.Request) {
	deckID := r.PathValue("id")
	cardID := r.PathValue("cardId")
	err := h.Decks.Update(func(decks []domain.Deck) ([]domain.Deck, error) {
		for i := range decks {
			if decks[i].ID != deckID {
				continue
			}
			kept := decks[i].Cards[:0]
			found := false
			for _, c := range decks[i].Cards {
				if c.ID == cardID {
					found = true
					continue
				}
				kept = append(kept, c)
			}
			if !found {
				return nil, errDeckCardNotFound
			}
			decks[i].Cards = kept
			return decks, nil
		}
		return nil, errDeckNotFound
	})
	if errors.Is(err, errDeckNotFound) || errors.Is(err, errDeckCardNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save deck")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) resolveDeckCard(w http.ResponseWriter, r *http.Request) {
	if h.Scryfall == nil {
		writeError(w, http.StatusServiceUnavailable, "card lookup not configured")
		return
	}
	deckID := r.PathValue("id")
	cardID := r.PathValue("cardId")

	decks, err := h.Decks.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read deck")
		return
	}
	var name string
	var foundDeck, foundCard bool
	for _, d := range decks {
		if d.ID != deckID {
			continue
		}
		foundDeck = true
		for _, c := range d.Cards {
			if c.ID == cardID {
				name = strings.TrimSpace(c.NameEN)
				foundCard = true
				break
			}
		}
		break
	}
	if !foundDeck {
		writeError(w, http.StatusNotFound, "deck not found")
		return
	}
	if !foundCard {
		writeError(w, http.StatusNotFound, "deck card not found")
		return
	}
	if name == "" {
		writeError(w, http.StatusBadRequest, "card name is empty")
		return
	}

	card, err := h.Scryfall.CardByName(r.Context(), name)
	if err != nil {
		status := http.StatusBadGateway
		msg := err.Error()
		if scryfall.IsNotFound(err) {
			status = http.StatusNotFound
			msg = "card not found on Scryfall"
		}
		writeError(w, status, msg)
		return
	}

	var updated domain.DeckCard
	err = h.Decks.Update(func(decks []domain.Deck) ([]domain.Deck, error) {
		for i := range decks {
			if decks[i].ID != deckID {
				continue
			}
			for j := range decks[i].Cards {
				if decks[i].Cards[j].ID != cardID {
					continue
				}
				decks[i].Cards[j].ScryfallID = card.ID
				decks[i].Cards[j].OracleID = card.OracleID
				if card.Set != "" {
					decks[i].Cards[j].SetCode = card.Set
				}
				if card.CollectorNumber != "" {
					decks[i].Cards[j].CollectorNumber = card.CollectorNumber
				}
				if card.ImageThumb != "" {
					decks[i].Cards[j].ImageSmall = card.ImageThumb
				}
				cmc := card.CMC
				decks[i].Cards[j].CMC = &cmc
				decks[i].Cards[j].Colors = append([]string{}, card.Colors...)
				if card.TypeLine != "" {
					decks[i].Cards[j].TypeLine = card.TypeLine
				}
				if card.Name != "" {
					decks[i].Cards[j].NameEN = card.Name
					decks[i].Cards[j].NameKey = cardname.Key(card.Name)
				}
				updated = decks[i].Cards[j]
				return decks, nil
			}
			return nil, errDeckCardNotFound
		}
		return nil, errDeckNotFound
	})
	if errors.Is(err, errDeckNotFound) {
		writeError(w, http.StatusNotFound, "deck not found")
		return
	}
	if errors.Is(err, errDeckCardNotFound) {
		writeError(w, http.StatusNotFound, "deck card not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save deck")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handlers) getDeckWant(w http.ResponseWriter, r *http.Request) {
	deck, err := h.findDeck(r.PathValue("id"))
	if errors.Is(err, errDeckNotFound) {
		writeError(w, http.StatusNotFound, "deck not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read deck")
		return
	}
	items, err := h.Items.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read inventory")
		return
	}
	includeBasics := r.URL.Query().Get("includeBasics") == "true"
	rows := want.ForDeck(deck, items, includeBasics)
	writeJSON(w, http.StatusOK, map[string]any{"rows": rows})
}

func (h *Handlers) findDeck(id string) (domain.Deck, error) {
	decks, err := h.Decks.Read()
	if err != nil {
		return domain.Deck{}, err
	}
	for _, d := range decks {
		if d.ID == id {
			return d, nil
		}
	}
	return domain.Deck{}, errDeckNotFound
}

func deckCardsFromText(text string) ([]domain.DeckCard, []string, error) {
	if strings.TrimSpace(text) == "" {
		return []domain.DeckCard{}, []string{}, nil
	}
	cards, warnings, err := decklist.Parse(text)
	if err != nil {
		return nil, nil, err
	}
	for i := range cards {
		cards[i].ID = newID()
	}
	if cards == nil {
		cards = []domain.DeckCard{}
	}
	return cards, warnings, nil
}

func validPool(pool string) bool {
	return pool == "exclusive" || pool == "shared"
}

func validFormat(format string) bool {
	switch format {
	case "", "commander", "standard", "modern", "pioneer", "pauper", "legacy", "vintage", "brawl", "other":
		return true
	default:
		return false
	}
}

func validSection(section string) bool {
	switch section {
	case "commander", "commandante", "mainboard", "sideboard", "maybeboard", "considering":
		return true
	default:
		return false
	}
}
