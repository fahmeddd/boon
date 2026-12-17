// Command boon runs the boon web app: one program that both serves the
// web page and answers the page's requests to save and load reports.
//
//	go run .                  # then open http://localhost:8000
//	PORT=9000 BOON_DB=/data/boon.db go run .
package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/fahmeddd/boon/db"
)

// The web page (client/) is compiled into the program, so the single
// executable is all you need to deploy.
//
//go:embed client
var clientFiles embed.FS

func main() {
	port := getenv("PORT", "8000")
	dbPath := getenv("BOON_DB", "boon.db")

	store, err := db.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	site, _ := fs.Sub(clientFiles, "client")
	handler := newServer(store, site)

	log.Printf("boon. listening on http://localhost:%s (database: %s)", port, dbPath)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
