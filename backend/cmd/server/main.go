package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"jvvieira-mtgdata/internal/api"
	"jvvieira-mtgdata/internal/domain"
	"jvvieira-mtgdata/internal/enrich"
	"jvvieira-mtgdata/internal/scryfall"
	"jvvieira-mtgdata/internal/store"
)

func main() {
	dataDir := os.Getenv("MTGDATA_DIR")
	if dataDir == "" {
		dataDir = "/data"
	}

	locations := store.New[domain.Location](filepath.Join(dataDir, "locations.json"))
	items := store.New[domain.InventoryItem](filepath.Join(dataDir, "inventory.json"))
	decks := store.New[domain.Deck](filepath.Join(dataDir, "decks.json"))
	wishLists := store.New[domain.WishList](filepath.Join(dataDir, "wishlists.json"))
	scry := scryfall.NewCached(scryfall.NewHTTP("https://api.scryfall.com"), filepath.Join(dataDir, "scryfall_cache.json"))

	h := &api.Handlers{
		Locations: locations,
		Items:     items,
		Decks:     decks,
		WishLists: wishLists,
		Scryfall:  scry,
		Enrich:    enrich.New(items, decks, wishLists, scry),
	}
	log.Printf("mtgdata listening on :8080 (data dir %s)", dataDir)
	log.Fatal(http.ListenAndServe(":8080", api.NewRouter(h)))
}
