package main

import (
	"encoding/json"
	"io/fs"
	"log"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fahmeddd/boon/db"
)

const (
	maxNote   = 500 // characters
	maxAuthor = 60
	maxBody   = 4 << 10 // 4 KB is far more than one report needs
	listLimit = 1000
	maxAge    = 14 * 24 * time.Hour // conditions after a disaster change fast; hide old reports
)

// newServer wires up the routes. Go 1.22+ understands "METHOD /path"
// patterns, so the gorilla/mux router from 2019 is no longer needed.
func newServer(store *db.Store, site fs.FS) http.Handler {
	mux := http.NewServeMux()

	// The page asks for every recent report to draw pins on the map.
	mux.HandleFunc("GET /api/reports", func(w http.ResponseWriter, r *http.Request) {
		reports, err := store.List(time.Now().Add(-maxAge), listLimit)
		if err != nil {
			log.Print(err)
			http.Error(w, "could not load reports", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, reports)
	})

	// The page sends one new report when someone submits the form.
	mux.HandleFunc("POST /api/reports", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		var in db.Report
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "body must be a JSON report", http.StatusBadRequest)
			return
		}
		if msg := validate(&in); msg != "" {
			http.Error(w, msg, http.StatusBadRequest)
			return
		}
		saved, err := store.Add(in)
		if err != nil {
			log.Print(err)
			http.Error(w, "could not save report", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, saved)
	})

	// Everything else is the web page itself (HTML, CSS, JS, images).
	mux.Handle("GET /", http.FileServerFS(site))
	return mux
}

// validate cleans up a report from the outside world and returns a
// human-readable problem, or "" if it is fine. Never trust the browser:
// anyone can send anything to a public API.
func validate(r *db.Report) string {
	if math.IsNaN(r.Lat) || math.IsNaN(r.Lon) || r.Lat < -90 || r.Lat > 90 || r.Lon < -180 || r.Lon > 180 {
		return "lat must be -90..90 and lon -180..180"
	}
	for _, s := range []db.Status{r.Food, r.Water, r.Shelter, r.FirstAid} {
		if !s.Valid() {
			return `each resource must be "available", "unavailable" or ""`
		}
	}
	if r.Food == "" && r.Water == "" && r.Shelter == "" && r.FirstAid == "" {
		return "mark at least one resource"
	}
	r.Note = strings.TrimSpace(r.Note)
	r.Author = strings.TrimSpace(r.Author)
	if utf8.RuneCountInString(r.Note) > maxNote || utf8.RuneCountInString(r.Author) > maxAuthor {
		return "note or name is too long"
	}
	r.ID = 0 // the database assigns IDs, not the caller
	return ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
