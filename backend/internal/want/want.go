package want

import (
	"strings"

	"jvvieira-mtgdata/internal/cardname"
	"jvvieira-mtgdata/internal/domain"
)

type DeckRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Pool string `json:"pool"`
}

type Row struct {
	NameKey        string    `json:"nameKey"`
	NameEN         string    `json:"nameEn"`
	Needed         int       `json:"needed"`
	Owned          int       `json:"owned"`
	Missing        int       `json:"missing"`
	ImageSmall     string    `json:"imageSmall,omitempty"`
	IsBasicOrToken bool      `json:"isBasicOrToken"`
	Decks          []DeckRef `json:"decks,omitempty"`
}

var basicNames = map[string]bool{
	"plains":                true,
	"island":                true,
	"swamp":                 true,
	"mountain":              true,
	"forest":                true,
	"wastes":                true,
	"snow-covered plains":   true,
	"snow-covered island":   true,
	"snow-covered swamp":    true,
	"snow-covered mountain": true,
	"snow-covered forest":   true,
	"snow-covered wastes":   true,
}

func IsBasic(name, typeLine string) bool {
	if strings.Contains(strings.ToLower(typeLine), "basic land") {
		return true
	}
	key := cardname.Key(name)
	if key == "" {
		key = strings.ToLower(strings.TrimSpace(name))
	}
	return basicNames[key]
}

func IsToken(typeLine, setName string) bool {
	if strings.Contains(strings.ToLower(typeLine), "token") {
		return true
	}
	return strings.Contains(strings.ToLower(setName), "tokens")
}

func ForDeck(d domain.Deck, items []domain.InventoryItem, includeBasics bool) []Row {
	owned := map[string]int{}
	ownedImage := map[string]string{}
	ownedBasic := map[string]bool{}
	for _, it := range items {
		key := it.NameKey
		if key == "" {
			key = cardname.Key(it.NameEn)
		}
		owned[key] += it.Quantity
		if ownedImage[key] == "" && it.ImageSmall != "" {
			ownedImage[key] = it.ImageSmall
		}
		if IsBasic(it.NameEn, it.TypeLine) || IsToken(it.TypeLine, it.SetNameEn) {
			ownedBasic[key] = true
		}
	}

	type acc struct {
		name    string
		needed  int
		isBasic bool
		image   string
	}
	order := []string{}
	byKey := map[string]*acc{}
	for _, c := range d.Cards {
		key := c.NameKey
		if key == "" {
			key = cardname.Key(c.NameEN)
		}
		basicOrToken := IsBasic(c.NameEN, "") // deck cards don't carry type line
		if a, ok := byKey[key]; ok {
			a.needed += c.Quantity
			if a.image == "" {
				a.image = c.ImageSmall
			}
			continue
		}
		order = append(order, key)
		byKey[key] = &acc{name: c.NameEN, needed: c.Quantity, isBasic: basicOrToken, image: c.ImageSmall}
	}

	rows := []Row{}
	for _, key := range order {
		a := byKey[key]
		isBasicOrToken := a.isBasic || ownedBasic[key] || IsToken("", "")
		// also mark as basic/token if inventory says so (enriched items)
		if !isBasicOrToken {
			isBasicOrToken = ownedBasic[key]
		}
		if isBasicOrToken && !includeBasics {
			continue
		}
		ownedQty := owned[key]
		missing := a.needed - ownedQty
		if missing < 0 {
			missing = 0
		}
		img := a.image
		if img == "" {
			img = ownedImage[key]
		}
		rows = append(rows, Row{
			NameKey:        key,
			NameEN:         a.name,
			Needed:         a.needed,
			Owned:          ownedQty,
			Missing:        missing,
			ImageSmall:     img,
			IsBasicOrToken: a.isBasic || ownedBasic[key],
		})
	}
	return rows
}
