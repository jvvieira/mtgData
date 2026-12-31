package inventory

import (
	"sort"
	"strconv"
	"strings"

	"jvvieira-mtgdata/internal/domain"
)

type Params struct {
	Q          string
	Colors     []string
	Sets       []string
	LocationID string
	MinQty     *int
	MaxQty     *int
	MinCMC     *float64
	MaxCMC     *float64
	Sort       string
	Dir        string
	Page       int
	PageSize   int
}

func Query(items []domain.InventoryItem, p Params) ([]domain.InventoryItem, int) {
	out := make([]domain.InventoryItem, 0, len(items))
	for _, it := range items {
		if !matches(it, p) {
			continue
		}
		out = append(out, it)
	}

	sortItems(out, p.Sort, p.Dir)

	total := len(out)
	page := p.Page
	if page < 1 {
		page = 1
	}
	size := p.PageSize
	if size <= 0 {
		size = 50
	}
	start := (page - 1) * size
	if start > len(out) {
		return []domain.InventoryItem{}, total
	}
	end := start + size
	if end > len(out) {
		end = len(out)
	}
	return out[start:end], total
}

func Summary(items []domain.InventoryItem) (totalCards int, distinctNames int) {
	seen := map[string]struct{}{}
	for _, it := range items {
		totalCards += it.Quantity
		key := strings.TrimSpace(it.NameKey)
		if key == "" {
			key = strings.ToLower(strings.TrimSpace(it.NameEn))
		}
		if key == "" {
			continue
		}
		seen[key] = struct{}{}
	}
	return totalCards, len(seen)
}

func matches(it domain.InventoryItem, p Params) bool {
	if q := strings.TrimSpace(p.Q); q != "" {
		q = strings.ToLower(q)
		name := strings.ToLower(it.NameEn + " " + it.NamePt)
		if !strings.Contains(name, q) {
			return false
		}
	}
	if loc := strings.TrimSpace(p.LocationID); loc != "" && it.LocationID != loc {
		return false
	}
	if len(p.Colors) > 0 && !matchesColors(it, p.Colors) {
		return false
	}
	if len(p.Sets) > 0 && !matchesSet(it, p.Sets) {
		return false
	}
	if p.MinQty != nil && it.Quantity < *p.MinQty {
		return false
	}
	if p.MaxQty != nil && it.Quantity > *p.MaxQty {
		return false
	}
	if p.MinCMC != nil {
		if it.CMC == nil || *it.CMC < *p.MinCMC {
			return false
		}
	}
	if p.MaxCMC != nil {
		if it.CMC == nil || *it.CMC > *p.MaxCMC {
			return false
		}
	}
	return true
}

func matchesSet(it domain.InventoryItem, sets []string) bool {
	set := strings.ToLower(strings.TrimSpace(it.SetCode))
	for _, s := range sets {
		if set == strings.ToLower(strings.TrimSpace(s)) {
			return true
		}
	}
	return false
}

func matchesColors(it domain.InventoryItem, selected []string) bool {
	for _, sel := range selected {
		if matchesColor(it, sel) {
			return true
		}
	}
	return false
}

func matchesColor(it domain.InventoryItem, sel string) bool {
	sel = strings.ToUpper(strings.TrimSpace(sel))
	color := strings.ToUpper(strings.TrimSpace(it.Color))
	switch sel {
	case "L":
		return color == "L" || color == "LAND"
	case "C", "A", "S":
		if color == "A" || color == "C" || color == "S" || color == "COLORLESS" {
			return true
		}
		// enriched explicit colorless: no colors and not a land/multicolor marker
		if len(it.Colors) == 0 && (color == "" || color == "C") && !isLandColor(color) {
			// unknown with no marker is not confidently colorless
			return color == "C"
		}
		return false
	case "W", "U", "B", "R", "G":
		// exact color in enriched colors
		known := normalizedColors(it)
		for _, c := range known {
			if c == sel {
				return true
			}
		}
		if len(known) > 0 {
			return false
		}
		// no known specific colors: CSV multicolor/unknown marker matches any WUBRG selection
		if color == "M" || color == "GLD" || color == "MULTICOLOR" {
			return true
		}
		// single color marker already handled by normalizedColors; nothing else
		return false
	default:
		for _, c := range it.Colors {
			if strings.ToUpper(strings.TrimSpace(c)) == sel {
				return true
			}
		}
		return color == sel
	}
}

func isLandColor(color string) bool {
	return color == "L" || color == "LAND"
}

func isLand(it domain.InventoryItem) bool {
	color := strings.ToUpper(strings.TrimSpace(it.Color))
	if color == "L" || color == "LAND" {
		return true
	}
	// If it has explicit WUBRG colors, treat as colored (even if land type like Dryad Arbor isn't in our data model).
	if len(normalizedColors(it)) > 0 {
		return false
	}
	if color == "M" || color == "GLD" || color == "MULTICOLOR" {
		return false
	}
	tl := strings.ToLower(it.TypeLine)
	return strings.Contains(tl, "land")
}

func isColorless(it domain.InventoryItem) bool {
	if isLand(it) {
		return false
	}
	color := strings.ToUpper(strings.TrimSpace(it.Color))
	if color == "A" || color == "C" || color == "S" || color == "COLORLESS" {
		return true
	}
	if len(it.Colors) == 0 {
		// if no enriched colors and no explicit color marker, treat as colorless only when not M/L/WUBRG
		if color == "" || color == "A" || color == "C" {
			// but empty color might also mean unknown; only treat as colorless when explicitly artifact/colorless-ish
			// however for safety: if Colors empty and Color empty and type says artifact? hard to know.
			// Use explicit markers; empty means unknown.
			if color == "" {
				return false
			}
			return true
		}
	}
	return false
}

func sortItems(items []domain.InventoryItem, sortKey, dir string) {
	desc := strings.EqualFold(dir, "desc")
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		cmp := 0
		switch strings.ToLower(strings.TrimSpace(sortKey)) {
		case "quantity":
			if a.Quantity != b.Quantity {
				if a.Quantity < b.Quantity {
					cmp = -1
				} else {
					cmp = 1
				}
			}
		case "set":
			sa, sb := strings.ToLower(a.SetCode), strings.ToLower(b.SetCode)
			if sa != sb {
				if sa < sb {
					cmp = -1
				} else {
					cmp = 1
				}
			}
		case "cmc":
			cmp = compareCMC(a.CMC, b.CMC)
		case "color":
			ca, cb := colorRank(a), colorRank(b)
			if ca != cb {
				if ca < cb {
					cmp = -1
				} else {
					cmp = 1
				}
			}
		case "collector":
			sa, sb := strings.ToLower(a.SetCode), strings.ToLower(b.SetCode)
			if sa != sb {
				if sa < sb {
					cmp = -1
				} else {
					cmp = 1
				}
			} else {
				cmp = compareCollectorNumber(a.CollectorNumber, b.CollectorNumber)
			}
		case "name", "":
			na, nb := strings.ToLower(a.NameEn), strings.ToLower(b.NameEn)
			if na != nb {
				if na < nb {
					cmp = -1
				} else {
					cmp = 1
				}
			}
		default:
			na, nb := strings.ToLower(a.NameEn), strings.ToLower(b.NameEn)
			if na != nb {
				if na < nb {
					cmp = -1
				} else {
					cmp = 1
				}
			}
		}
		// For CMC, nil must be last in both asc and desc.
		if strings.ToLower(strings.TrimSpace(sortKey)) == "cmc" {
			if a.CMC == nil && b.CMC == nil {
				cmp = 0
			} else if a.CMC == nil {
				return false
			} else if b.CMC == nil {
				return true
			}
		}
		if cmp == 0 {
			sa, sb := strings.ToLower(a.SetCode), strings.ToLower(b.SetCode)
			if sa != sb {
				return sa < sb
			}
			cn := compareCollectorNumber(a.CollectorNumber, b.CollectorNumber)
			if cn != 0 {
				return cn < 0
			}
			na, nb := strings.ToLower(a.NameEn), strings.ToLower(b.NameEn)
			if na != nb {
				return na < nb
			}
			return a.ID < b.ID
		}
		if desc {
			return cmp > 0
		}
		return cmp < 0
	})
}

func compareCMC(a, b *float64) int {
	// nil last in both directions: return cmp such that nil is "greater than any value" in asc ordering.
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1
	}
	if b == nil {
		return -1
	}
	if *a < *b {
		return -1
	}
	if *a > *b {
		return 1
	}
	return 0
}

func compareCollectorNumber(a, b string) int {
	an, asuf, aok := parseCollectorNumber(a)
	bn, bsuf, bok := parseCollectorNumber(b)
	if !aok && !bok {
		return strings.Compare(strings.ToLower(strings.TrimSpace(a)), strings.ToLower(strings.TrimSpace(b)))
	}
	if !aok {
		return 1
	}
	if !bok {
		return -1
	}
	if an != bn {
		if an < bn {
			return -1
		}
		return 1
	}
	if asuf != bsuf {
		if asuf < bsuf {
			return -1
		}
		return 1
	}
	return strings.Compare(strings.ToLower(strings.TrimSpace(a)), strings.ToLower(strings.TrimSpace(b)))
}

func parseCollectorNumber(v string) (num int, suffix string, ok bool) {
	s := strings.TrimSpace(v)
	if s == "" {
		return 0, "", false
	}
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		return 0, strings.ToLower(s), false
	}
	n, err := strconv.Atoi(s[:i])
	if err != nil {
		return 0, strings.ToLower(s), false
	}
	return n, strings.ToLower(strings.TrimSpace(s[i:])), true
}

func colorRank(it domain.InventoryItem) int {
	if isLand(it) {
		return 8
	}
	colors := normalizedColors(it)
	if len(colors) == 0 {
		// unknown multicolor marker
		c := strings.ToUpper(strings.TrimSpace(it.Color))
		if c == "M" || c == "GLD" || c == "MULTICOLOR" {
			return 6
		}
		return 7 // colorless
	}
	if len(colors) > 1 {
		return 6
	}
	switch colors[0] {
	case "W":
		return 0
	case "U":
		return 1
	case "B":
		return 2
	case "R":
		return 3
	case "G":
		return 4
	default:
		return 7
	}
}

func normalizedColors(it domain.InventoryItem) []string {
	out := []string{}
	seen := map[string]struct{}{}
	add := func(v string) {
		v = strings.ToUpper(strings.TrimSpace(v))
		if v == "" {
			return
		}
		if _, ok := seen[v]; ok {
			return
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	for _, c := range it.Colors {
		add(c)
	}
	if len(out) == 0 {
		c := strings.ToUpper(strings.TrimSpace(it.Color))
		switch c {
		case "W", "U", "B", "R", "G":
			add(c)
		}
	}
	return out
}
