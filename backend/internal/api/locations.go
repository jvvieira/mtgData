package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jvvieira/mtgdata/internal/domain"
)

var errLocationNotFound = errors.New("location not found")

type locationResponse struct {
	domain.Location
	DirectCount int `json:"directCount"`
	TotalCount  int `json:"totalCount"`
}

type locationInput struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	ParentID string `json:"parentId"`
	Order    int    `json:"order"`
}

type locationPatch struct {
	Name     *string `json:"name"`
	Type     *string `json:"type"`
	ParentID *string `json:"parentId"`
	Order    *int    `json:"order"`
}

func (h *Handlers) listLocations(w http.ResponseWriter, r *http.Request) {
	locations, err := h.Locations.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read locations")
		return
	}
	items, err := h.Items.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read inventory")
		return
	}

	direct := make(map[string]int)
	for _, item := range items {
		direct[item.LocationID] += item.Quantity
	}
	children := make(map[string][]string)
	for _, loc := range locations {
		if loc.ParentID != "" {
			children[loc.ParentID] = append(children[loc.ParentID], loc.ID)
		}
	}
	memo := make(map[string]int)
	response := make([]locationResponse, 0, len(locations))
	for _, loc := range locations {
		response = append(response, locationResponse{
			Location:    loc,
			DirectCount: direct[loc.ID],
			TotalCount:  subtreeCount(loc.ID, direct, children, memo, map[string]bool{}),
		})
	}
	writeJSON(w, http.StatusOK, response)
}

func subtreeCount(id string, direct map[string]int, children map[string][]string, memo map[string]int, visiting map[string]bool) int {
	if total, ok := memo[id]; ok {
		return total
	}
	if visiting[id] {
		return 0
	}
	visiting[id] = true
	total := direct[id]
	for _, child := range children[id] {
		total += subtreeCount(child, direct, children, memo, visiting)
	}
	visiting[id] = false
	memo[id] = total
	return total
}

func (h *Handlers) createLocation(w http.ResponseWriter, r *http.Request) {
	var input locationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if input.Type == "" {
		input.Type = "outro"
	}

	location := domain.Location{
		ID:       newID(),
		Name:     input.Name,
		Type:     input.Type,
		ParentID: input.ParentID,
		Order:    input.Order,
	}
	err := h.Locations.Update(func(locations []domain.Location) ([]domain.Location, error) {
		return append(locations, location), nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save location")
		return
	}
	writeJSON(w, http.StatusCreated, location)
}

func (h *Handlers) patchLocation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var patch locationPatch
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
	if patch.Type != nil && *patch.Type == "" {
		outro := "outro"
		patch.Type = &outro
	}

	var updated domain.Location
	err := h.Locations.Update(func(locations []domain.Location) ([]domain.Location, error) {
		for i := range locations {
			if locations[i].ID != id {
				continue
			}
			if patch.Name != nil {
				locations[i].Name = *patch.Name
			}
			if patch.Type != nil {
				locations[i].Type = *patch.Type
			}
			if patch.ParentID != nil {
				locations[i].ParentID = *patch.ParentID
			}
			if patch.Order != nil {
				locations[i].Order = *patch.Order
			}
			updated = locations[i]
			return locations, nil
		}
		return nil, errLocationNotFound
	})
	if errors.Is(err, errLocationNotFound) {
		writeError(w, http.StatusNotFound, "location not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save location")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handlers) deleteLocation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	cascade := r.URL.Query().Get("cascade") == "true"

	locations, err := h.Locations.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read locations")
		return
	}
	if !containsLocation(locations, id) {
		writeError(w, http.StatusNotFound, "location not found")
		return
	}
	items, err := h.Items.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read inventory")
		return
	}

	children := make(map[string][]string)
	for _, loc := range locations {
		if loc.ParentID != "" {
			children[loc.ParentID] = append(children[loc.ParentID], loc.ID)
		}
	}
	targets := make(map[string]bool)
	collectSubtree(id, children, targets)

	if !cascade {
		for _, item := range items {
			if targets[item.LocationID] && item.Quantity > 0 {
				writeError(w, http.StatusConflict, "location is not empty; confirm cascade delete")
				return
			}
		}
	}

	err = h.Items.Update(func(items []domain.InventoryItem) ([]domain.InventoryItem, error) {
		kept := items[:0]
		for _, item := range items {
			if !targets[item.LocationID] {
				kept = append(kept, item)
			}
		}
		return kept, nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save inventory")
		return
	}

	err = h.Locations.Update(func(locations []domain.Location) ([]domain.Location, error) {
		kept := locations[:0]
		for _, loc := range locations {
			if !targets[loc.ID] {
				kept = append(kept, loc)
			}
		}
		return kept, nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save locations")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func containsLocation(locations []domain.Location, id string) bool {
	for _, loc := range locations {
		if loc.ID == id {
			return true
		}
	}
	return false
}

func collectSubtree(id string, children map[string][]string, out map[string]bool) {
	if out[id] {
		return
	}
	out[id] = true
	for _, child := range children[id] {
		collectSubtree(child, children, out)
	}
}

func newID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b[:])
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
