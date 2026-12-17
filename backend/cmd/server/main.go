package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"jvvieira-mtgdata/internal/api"
	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/store"
)

func main() {
	dataDir := os.Getenv("MTGDATA_DIR")
	if dataDir == "" {
		dataDir = "/data"
	}

	h := &api.Handlers{
		Locations: store.New[domain.Location](filepath.Join(dataDir, "locations.json")),
		Items:     store.New[domain.InventoryItem](filepath.Join(dataDir, "inventory.json")),
		Decks:     store.New[domain.Deck](filepath.Join(dataDir, "decks.json")),
		WishLists: store.New[domain.WishList](filepath.Join(dataDir, "wishlists.json")),
	}
	log.Printf("mtgdata listening on :8080 (data dir %s)", dataDir)
	log.Fatal(http.ListenAndServe(":8080", api.NewRouter(h)))
}
