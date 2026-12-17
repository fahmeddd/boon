// Package db stores boon reports in a SQLite database.
//
// SQLite keeps the whole database in one ordinary file (boon.db by default),
// so there is no separate database server to install or run. The 2019
// version needed a MySQL server with a hard-coded root password; this
// replaces that.
package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // pure-Go SQLite driver: no C compiler needed
)

// Status is what a person saw for one resource at their location.
// An empty string means "didn't say".
type Status string

const (
	Available   Status = "available"
	Unavailable Status = "unavailable"
	Unknown     Status = ""
)

// Valid reports whether s is one of the three allowed values.
func (s Status) Valid() bool {
	return s == Available || s == Unavailable || s == Unknown
}

// Report is one person's snapshot of what is and isn't available at a spot.
//
// The 2019 code had a single free-text "Community" field while the form
// asked four yes/no questions, so the two never lined up. Each resource
// now has its own field.
type Report struct {
	ID        int64     `json:"id"`
	Lat       float64   `json:"lat"` // degrees, -90..90
	Lon       float64   `json:"lon"` // degrees, -180..180
	Food      Status    `json:"food"`
	Water     Status    `json:"water"`
	Shelter   Status    `json:"shelter"`
	FirstAid  Status    `json:"firstAid"`
	Note      string    `json:"note"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"createdAt"`
}

// Store wraps the database connection.
type Store struct {
	conn *sql.DB
}

// The 2019 schema stored lat/lon as INT, which rounded 28.6024 down to 28
// and stacked every report in a city on one point. REAL keeps the decimals.
const schema = `
CREATE TABLE IF NOT EXISTS reports (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	lat        REAL    NOT NULL,
	lon        REAL    NOT NULL,
	food       TEXT    NOT NULL DEFAULT '',
	water      TEXT    NOT NULL DEFAULT '',
	shelter    TEXT    NOT NULL DEFAULT '',
	first_aid  TEXT    NOT NULL DEFAULT '',
	note       TEXT    NOT NULL DEFAULT '',
	author     TEXT    NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL  -- Unix seconds, UTC
);`

// Open opens (or creates) the database file at path and makes sure the
// reports table exists. Use ":memory:" for a throwaway database in tests.
func Open(path string) (*Store, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	// SQLite allows one writer at a time; one connection avoids "database
	// is locked" errors and is plenty for this app.
	conn.SetMaxOpenConns(1)
	if _, err := conn.Exec(schema); err != nil {
		conn.Close()
		return nil, fmt.Errorf("create table: %w", err)
	}
	return &Store{conn: conn}, nil
}

// Close releases the database file.
func (s *Store) Close() error { return s.conn.Close() }

// Add saves r, fills in its ID and CreatedAt, and returns it.
func (s *Store) Add(r Report) (Report, error) {
	r.CreatedAt = time.Now().UTC().Truncate(time.Second)
	res, err := s.conn.Exec(
		`INSERT INTO reports (lat, lon, food, water, shelter, first_aid, note, author, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.Lat, r.Lon, r.Food, r.Water, r.Shelter, r.FirstAid, r.Note, r.Author, r.CreatedAt.Unix())
	if err != nil {
		return Report{}, fmt.Errorf("insert: %w", err)
	}
	if r.ID, err = res.LastInsertId(); err != nil {
		return Report{}, fmt.Errorf("insert id: %w", err)
	}
	return r, nil
}

// List returns reports newer than since, newest first, at most limit rows.
func (s *Store) List(since time.Time, limit int) ([]Report, error) {
	rows, err := s.conn.Query(
		`SELECT id, lat, lon, food, water, shelter, first_aid, note, author, created_at
		 FROM reports WHERE created_at >= ? ORDER BY id DESC LIMIT ?`,
		since.Unix(), limit)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	defer rows.Close()

	reports := []Report{} // non-nil so it encodes as [] rather than null
	for rows.Next() {
		var r Report
		var created int64
		if err := rows.Scan(&r.ID, &r.Lat, &r.Lon, &r.Food, &r.Water, &r.Shelter,
			&r.FirstAid, &r.Note, &r.Author, &created); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		r.CreatedAt = time.Unix(created, 0).UTC()
		reports = append(reports, r)
	}
	return reports, rows.Err()
}
