package main

import (
	"log"
	"net/http"
	"os"

	"github.com/jvvieira/mtgdata/internal/api"
)

func main() {
	dataDir := os.Getenv("MTGDATA_DIR")
	if dataDir == "" {
		dataDir = "/data"
	}

	h := &api.Handlers{}
	log.Printf("mtgdata listening on :8080 (data dir %s)", dataDir)
	log.Fatal(http.ListenAndServe(":8080", api.NewRouter(h)))
}
