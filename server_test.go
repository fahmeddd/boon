package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/fahmeddd/boon/db"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	store, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	site := fstest.MapFS{"index.html": {Data: []byte("<h1>boon.</h1>")}}
	return newServer(store, site)
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAddThenList(t *testing.T) {
	h := newTestServer(t)

	rec := do(h, "POST", "/api/reports",
		`{"lat":28.602427,"lon":-81.200058,"food":"available","water":"unavailable","note":" gym ","author":"dan"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status %d: %s", rec.Code, rec.Body)
	}

	rec = do(h, "GET", "/api/reports", "")
	var got []db.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 report, got %d", len(got))
	}
	r := got[0]
	// The 2019 INT columns would have turned these into 28 and -81.
	if r.Lat != 28.602427 || r.Lon != -81.200058 {
		t.Errorf("coordinates lost precision: %v, %v", r.Lat, r.Lon)
	}
	if r.Food != db.Available || r.Water != db.Unavailable || r.Shelter != db.Unknown {
		t.Errorf("statuses wrong: %+v", r)
	}
	if r.Note != "gym" {
		t.Errorf("note not trimmed: %q", r.Note)
	}
	if r.ID == 0 || r.CreatedAt.IsZero() {
		t.Errorf("id/createdAt not set: %+v", r)
	}
}

func TestEmptyListIsArray(t *testing.T) {
	rec := do(newTestServer(t), "GET", "/api/reports", "")
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("want [], got %s", rec.Body)
	}
}

func TestRejectsBadReports(t *testing.T) {
	h := newTestServer(t)
	cases := map[string]string{
		"not json":       `hello`,
		"lat too big":    `{"lat":91,"lon":0,"food":"available"}`,
		"bad status":     `{"lat":0,"lon":0,"food":"lots"}`,
		"nothing marked": `{"lat":0,"lon":0}`,
		"note too long":  `{"lat":0,"lon":0,"food":"available","note":"` + strings.Repeat("x", 501) + `"}`,
	}
	for name, body := range cases {
		if rec := do(h, "POST", "/api/reports", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: want 400, got %d", name, rec.Code)
		}
	}
}

func TestServesPage(t *testing.T) {
	rec := do(newTestServer(t), "GET", "/", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "boon.") {
		t.Errorf("page not served: %d %s", rec.Code, rec.Body)
	}
}
