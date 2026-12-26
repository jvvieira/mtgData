package api

import (
	"net/http"
	"strconv"
	"strings"

	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/inventory"
)

type inventoryResponse struct {
	Items         []domain.InventoryItem `json:"items"`
	Total         int                    `json:"total"`
	TotalCards    int                    `json:"totalCards"`
	DistinctNames int                    `json:"distinctNames"`
}

func (h *Handlers) listInventory(w http.ResponseWriter, r *http.Request) {
	params, err := parseInventoryParams(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	items, err := h.Items.Read()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read inventory")
		return
	}
	rows, total := inventory.Query(items, params)
	totalCards, distinctNames := inventory.Summary(items)
	writeJSON(w, http.StatusOK, inventoryResponse{
		Items:         rows,
		Total:         total,
		TotalCards:    totalCards,
		DistinctNames: distinctNames,
	})
}

func parseInventoryParams(r *http.Request) (inventory.Params, error) {
	q := r.URL.Query()
	p := inventory.Params{
		Q:          q.Get("q"),
		LocationID: q.Get("locationId"),
		Sort:       q.Get("sort"),
		Dir:        q.Get("dir"),
		Page:       1,
		PageSize:   50,
	}
	if c := q["color"]; len(c) > 0 {
		p.Colors = splitCSVParams(c)
	}
	if s := q["set"]; len(s) > 0 {
		p.Sets = splitCSVParams(s)
	}
	if v := q.Get("minQty"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return p, httpError("invalid minQty")
		}
		p.MinQty = &n
	}
	if v := q.Get("maxQty"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return p, httpError("invalid maxQty")
		}
		p.MaxQty = &n
	}
	if v := q.Get("minCmc"); v != "" {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return p, httpError("invalid minCmc")
		}
		p.MinCMC = &n
	}
	if v := q.Get("maxCmc"); v != "" {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return p, httpError("invalid maxCmc")
		}
		p.MaxCMC = &n
	}
	if v := q.Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return p, httpError("invalid page")
		}
		p.Page = n
	}
	if v := q.Get("pageSize"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return p, httpError("invalid pageSize")
		}
		p.PageSize = n
	}
	switch strings.ToLower(strings.TrimSpace(p.Sort)) {
	case "", "name", "color", "set", "quantity", "cmc", "collector":
	default:
		return p, httpError("invalid sort")
	}
	switch strings.ToLower(strings.TrimSpace(p.Dir)) {
	case "", "asc", "desc":
	default:
		return p, httpError("invalid dir")
	}
	return p, nil
}

func splitCSVParams(values []string) []string {
	out := []string{}
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			out = append(out, part)
		}
	}
	return out
}

type badRequestError string

func (e badRequestError) Error() string { return string(e) }
func httpError(msg string) error        { return badRequestError(msg) }
