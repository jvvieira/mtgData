package domain

// Location is a physical container (box or binder). ParentID is empty for
// top-level locations.
type Location struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	ParentID string `json:"parentId,omitempty"`
	Order    int    `json:"order"`
}

// InventoryItem is a specific printing of a card stored in a location.
type InventoryItem struct {
	ID              string   `json:"id"`
	ScryfallID      string   `json:"scryfallId,omitempty"`
	OracleID        string   `json:"oracleId,omitempty"`
	LocationID      string   `json:"locationId"`
	NameEn          string   `json:"nameEn"`
	NamePt          string   `json:"namePt"`
	SetCode         string   `json:"setCode"`
	SetNameEn       string   `json:"setNameEn"`
	SetNamePt       string   `json:"setNamePt"`
	CollectorNumber string   `json:"collectorNumber"`
	Quantity        int      `json:"quantity"`
	Condition       string   `json:"condition"`
	Language        string   `json:"language"`
	Rarity          string   `json:"rarity"`
	Color           string   `json:"color"`
	Colors          []string `json:"colors,omitempty"`
	CMC             *float64 `json:"cmc,omitempty"`
	Extras          string   `json:"extras"`
	Comment         string   `json:"comment"`
	ImageSmall      string   `json:"imageSmall,omitempty"`
	ImageNormal     string   `json:"imageNormal,omitempty"`
	FaceImages      []string `json:"faceImages,omitempty"`
	Enriched        bool     `json:"enriched"`
	Manual          bool     `json:"manual"`
	NameKey         string   `json:"nameKey"`
	TypeLine        string   `json:"typeLine,omitempty"`
}

// DeckCard is a card entry in a deck.
type DeckCard struct {
	ID              string   `json:"id"`
	ScryfallID      string   `json:"scryfallId,omitempty"`
	OracleID        string   `json:"oracleId,omitempty"`
	NameEN          string   `json:"nameEn"`
	NameKey         string   `json:"nameKey"`
	SetCode         string   `json:"setCode,omitempty"`
	CollectorNumber string   `json:"collectorNumber,omitempty"`
	Quantity        int      `json:"quantity"`
	Section         string   `json:"section"`
	ImageSmall      string   `json:"imageSmall,omitempty"`
	CMC             *float64 `json:"cmc,omitempty"`
	Colors          []string `json:"colors,omitempty"`
	TypeLine        string   `json:"typeLine,omitempty"`
}

// Deck is a named deck list with a demand pool type.
type Deck struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Pool      string     `json:"pool"`
	Format    string     `json:"format,omitempty"`
	CreatedAt string     `json:"createdAt"`
	Cards     []DeckCard `json:"cards"`
}

// WishCard is a card entry in a wish list.
type WishCard struct {
	ID              string   `json:"id"`
	ScryfallID      string   `json:"scryfallId,omitempty"`
	OracleID        string   `json:"oracleId,omitempty"`
	NameEN          string   `json:"nameEn"`
	NameKey         string   `json:"nameKey"`
	SetCode         string   `json:"setCode,omitempty"`
	CollectorNumber string   `json:"collectorNumber,omitempty"`
	Quantity        int      `json:"quantity"`
	ImageSmall      string   `json:"imageSmall,omitempty"`
	CMC             *float64 `json:"cmc,omitempty"`
	Colors          []string `json:"colors,omitempty"`
	TypeLine        string   `json:"typeLine,omitempty"`
}

// WishList is a named wish list independent of decks.
type WishList struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	CreatedAt string     `json:"createdAt"`
	Cards     []WishCard `json:"cards"`
}
