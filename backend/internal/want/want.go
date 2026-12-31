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
	TypeLine       string    `json:"typeLine,omitempty"`
	SetCode        string    `json:"setCode,omitempty"`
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
	idx := inventoryIndex(items)

	type acc struct {
		oracleID string
		name     string
		nameKey  string
		needed   int
		isBasic  bool
		image    string
		typeLine string
		setCode  string
	}
	order := []string{}
	byKey := map[string]*acc{}
	for _, c := range d.Cards {
		key := CardKey(c.OracleID, c.NameKey, c.NameEN)
		basicOrToken := IsBasic(c.NameEN, "")
		if a, ok := byKey[key]; ok {
			a.needed += c.Quantity
			if a.image == "" {
				a.image = c.ImageSmall
			}
			if a.typeLine == "" {
				a.typeLine = c.TypeLine
			}
			if a.setCode == "" {
				a.setCode = c.SetCode
			}
			continue
		}
		order = append(order, key)
		byKey[key] = &acc{oracleID: c.OracleID, name: c.NameEN, nameKey: nameKeyOf(c.NameKey, c.NameEN), needed: c.Quantity, isBasic: basicOrToken, image: c.ImageSmall, typeLine: c.TypeLine, setCode: c.SetCode}
	}

	rows := []Row{}
	for _, key := range order {
		a := byKey[key]
		isBasicOrToken := a.isBasic || idx.basic(a.nameKey)
		if isBasicOrToken && !includeBasics {
			continue
		}
		ownedQty := idx.qty(a.oracleID, a.nameKey)
		missing := a.needed - ownedQty
		if missing < 0 {
			missing = 0
		}
		img := a.image
		if img == "" {
			img = idx.image(a.nameKey)
		}
		rows = append(rows, Row{
			NameKey:        a.nameKey,
			NameEN:         a.name,
			Needed:         a.needed,
			Owned:          ownedQty,
			Missing:        missing,
			ImageSmall:     img,
			TypeLine:       a.typeLine,
			SetCode:        a.setCode,
			IsBasicOrToken: isBasicOrToken,
			Decks:          []DeckRef{{ID: d.ID, Name: d.Name, Pool: d.Pool}},
		})
	}
	return rows
}

func General(decks []domain.Deck, items []domain.InventoryItem, includeBasics bool) []Row {
	idx := inventoryIndex(items)

	type acc struct {
		oracleID  string
		name      string
		nameKey   string
		exclusive int
		sharedMax int
		isBasic   bool
		image     string
		typeLine  string
		setCode   string
		decks     []DeckRef
		seenDeck  map[string]bool
	}
	order := []string{}
	byKey := map[string]*acc{}

	for _, d := range decks {
		// aggregate per deck first so duplicate lines don't inflate shared max incorrectly
		perDeck := map[string]int{}
		perDeckOracle := map[string]string{}
		perDeckName := map[string]string{}
		perDeckImage := map[string]string{}
		perDeckBasic := map[string]bool{}
		perDeckType := map[string]string{}
		perDeckSet := map[string]string{}
		perDeckOrder := []string{}
		for _, c := range d.Cards {
			key := CardKey(c.OracleID, c.NameKey, c.NameEN)
			if _, ok := perDeck[key]; !ok {
				perDeckOrder = append(perDeckOrder, key)
				perDeckOracle[key] = c.OracleID
				perDeckName[key] = c.NameEN
				perDeckImage[key] = c.ImageSmall
				perDeckBasic[key] = IsBasic(c.NameEN, "")
				perDeckType[key] = c.TypeLine
				perDeckSet[key] = c.SetCode
			}
			perDeck[key] += c.Quantity
			if perDeckImage[key] == "" {
				perDeckImage[key] = c.ImageSmall
			}
			if perDeckType[key] == "" {
				perDeckType[key] = c.TypeLine
			}
			if perDeckSet[key] == "" {
				perDeckSet[key] = c.SetCode
			}
		}
		for _, key := range perDeckOrder {
			a, ok := byKey[key]
			if !ok {
				a = &acc{oracleID: perDeckOracle[key], name: perDeckName[key], nameKey: nameKeyOf("", perDeckName[key]), image: perDeckImage[key], isBasic: perDeckBasic[key], typeLine: perDeckType[key], setCode: perDeckSet[key], seenDeck: map[string]bool{}}
				byKey[key] = a
				order = append(order, key)
			}
			if a.name == "" {
				a.name = perDeckName[key]
			}
			if a.image == "" {
				a.image = perDeckImage[key]
			}
			if a.typeLine == "" {
				a.typeLine = perDeckType[key]
			}
			if a.setCode == "" {
				a.setCode = perDeckSet[key]
			}
			if perDeckBasic[key] {
				a.isBasic = true
			}
			qty := perDeck[key]
			switch d.Pool {
			case "shared":
				if qty > a.sharedMax {
					a.sharedMax = qty
				}
			default: // exclusive
				a.exclusive += qty
			}
			if !a.seenDeck[d.ID] {
				a.decks = append(a.decks, DeckRef{ID: d.ID, Name: d.Name, Pool: d.Pool})
				a.seenDeck[d.ID] = true
			}
		}
	}

	rows := []Row{}
	for _, key := range order {
		a := byKey[key]
		needed := a.exclusive + a.sharedMax
		if needed == 0 {
			continue
		}
		isBasicOrToken := a.isBasic || idx.basic(a.nameKey)
		if isBasicOrToken && !includeBasics {
			continue
		}
		ownedQty := idx.qty(a.oracleID, a.nameKey)
		missing := needed - ownedQty
		if missing < 0 {
			missing = 0
		}
		img := a.image
		if img == "" {
			img = idx.image(a.nameKey)
		}
		rows = append(rows, Row{
			NameKey:        a.nameKey,
			NameEN:         a.name,
			Needed:         needed,
			Owned:          ownedQty,
			Missing:        missing,
			ImageSmall:     img,
			TypeLine:       a.typeLine,
			SetCode:        a.setCode,
			IsBasicOrToken: isBasicOrToken,
			Decks:          a.decks,
		})
	}
	return rows
}

type ownedIndex struct {
	byOracle     map[string]int
	byName       map[string]int
	legacyByName map[string]int
	imageByName  map[string]string
	basicByName  map[string]bool
}

func inventoryIndex(items []domain.InventoryItem) ownedIndex {
	idx := ownedIndex{
		byOracle:     map[string]int{},
		byName:       map[string]int{},
		legacyByName: map[string]int{},
		imageByName:  map[string]string{},
		basicByName:  map[string]bool{},
	}
	for _, it := range items {
		nameKey := nameKeyOf(it.NameKey, it.NameEn)
		idx.byName[nameKey] += it.Quantity
		if it.OracleID != "" {
			idx.byOracle[it.OracleID] += it.Quantity
		} else {
			idx.legacyByName[nameKey] += it.Quantity
		}
		if idx.imageByName[nameKey] == "" && it.ImageSmall != "" {
			idx.imageByName[nameKey] = it.ImageSmall
		}
		if IsBasic(it.NameEn, it.TypeLine) || IsToken(it.TypeLine, it.SetNameEn) {
			idx.basicByName[nameKey] = true
		}
	}
	return idx
}

func (idx ownedIndex) qty(oracleID, nameKey string) int {
	if oracleID != "" {
		return idx.byOracle[oracleID] + idx.legacyByName[nameKey]
	}
	return idx.byName[nameKey]
}

func (idx ownedIndex) image(nameKey string) string { return idx.imageByName[nameKey] }
func (idx ownedIndex) basic(nameKey string) bool    { return idx.basicByName[nameKey] }


func ForWishList(l domain.WishList, items []domain.InventoryItem) []Row {
	idx := inventoryIndex(items)
	type acc struct {
		oracleID string
		name     string
		nameKey  string
		needed   int
		image    string
		typeLine string
		setCode  string
		isBasic  bool
	}
	order := []string{}
	byKey := map[string]*acc{}
	for _, c := range l.Cards {
		key := CardKey(c.OracleID, c.NameKey, c.NameEN)
		if a, ok := byKey[key]; ok {
			a.needed += c.Quantity
			if a.image == "" {
				a.image = c.ImageSmall
			}
			if a.typeLine == "" {
				a.typeLine = c.TypeLine
			}
			if a.setCode == "" {
				a.setCode = c.SetCode
			}
			continue
		}
		order = append(order, key)
		byKey[key] = &acc{oracleID: c.OracleID, name: c.NameEN, nameKey: nameKeyOf(c.NameKey, c.NameEN), needed: c.Quantity, image: c.ImageSmall, typeLine: c.TypeLine, setCode: c.SetCode, isBasic: IsBasic(c.NameEN, "")}
	}
	rows := []Row{}
	for _, key := range order {
		a := byKey[key]
		ownedQty := idx.qty(a.oracleID, a.nameKey)
		missing := a.needed - ownedQty
		if missing < 0 {
			missing = 0
		}
		img := a.image
		if img == "" {
			img = idx.image(a.nameKey)
		}
		rows = append(rows, Row{
			NameKey:        a.nameKey,
			NameEN:         a.name,
			Needed:         a.needed,
			Owned:          ownedQty,
			Missing:        missing,
			ImageSmall:     img,
			TypeLine:       a.typeLine,
			SetCode:        a.setCode,
			IsBasicOrToken: a.isBasic || idx.basic(a.nameKey),
		})
	}
	return rows
}
