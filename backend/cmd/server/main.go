package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/jvvieira/mtgdata/internal/api"
	"github.com/jvvieira/mtgdata/internal/domain"
	"github.com/jvvieira/mtgdata/internal/store"
)

func main() {
	dataDir := os.Getenv("MTGDATA_DIR")
	if dataDir == "" {
		dataDir = "/data"
	}

	h := &api.Handlers{
		Locations: store.New[domain.Location](filepath.Join(dataDir, "locations.json")),
		Items:     store.New[domain.InventoryItem](filepath.Join(dataDir, "inventory.json")),
	}
	log.Printf("mtgdata listening on :8080 (data dir %s)", dataDir)
	log.Fatal(http.ListenAndServe(":8080", api.NewRouter(h)))
}
