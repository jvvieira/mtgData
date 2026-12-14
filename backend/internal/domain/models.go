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

// InventoryItem is a specific printing of a card stored in a location. Later
// tasks add the remaining card fields.
type InventoryItem struct {
	ID         string `json:"id"`
	LocationID string `json:"locationId"`
	Quantity   int    `json:"quantity"`
}
