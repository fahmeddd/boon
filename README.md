# boon.

**A community map of food, water, shelter and first aid after a disaster.**

People mark what is *available* or *unavailable* where they are. Everyone else sees it as a coloured pin:
🟢 has supplies · 🟡 some shortages · 🔴 needs help.

Created at Knight Hacks 2019 by Dan Merino, slaminad, Denielle Kirk Abaquita and Oliver Casey.
It won the American Express challenge for "Best Single Page Web Application". This `revive-2026` branch finishes what the team couldn't get to in 36 hours.

---

## How it works (from scratch)

A web app has two halves that talk over HTTP, the language browsers and servers use:

```
 Browser (client/)                     Go program (main.go, server.go)        File on disk
 ───────────────────                   ───────────────────────────────        ────────────
 map + report form   ── GET  /api/reports ──▶  read recent reports   ──SQL──▶   boon.db
                     ◀── JSON list ─────────                                   (SQLite)
                     ── POST /api/reports ──▶  check it, save it     ──SQL──▶
                     ◀── the saved report ───
```

- **The front end** (`client/index.html`, `css/style.css`, `js/app.js`) runs in your browser. It draws the map with [Leaflet](https://leafletjs.com) and free [OpenStreetMap](https://www.openstreetmap.org) data, so no API key or account is needed. It sends your report to the server as JSON (text like `{"lat":28.60,"food":"available"}`) and draws pins from what it gets back. It checks for new reports every 30 seconds.
- **The back end** (`main.go`, `server.go`) is one Go program. It serves the web page, checks every incoming report (coordinates on Earth, only allowed values, length limits), and saves it.
- **The database** (`db/db.go`) is [SQLite](https://sqlite.org), which keeps the whole database in a single file, `boon.db`. There's no database server to install.

Reports older than 14 days are hidden, because conditions after a disaster change fast.

## Run it on your computer

1. Install Go 1.24 or newer from <https://go.dev/dl/>.
2. In this folder, run:
   ```
   go run .
   ```
3. Open <http://localhost:8000>, then click **Report.**

Settings, all optional:

| Variable  | Default   | What it does                |
|-----------|-----------|-----------------------------|
| `PORT`    | `8000`    | Which port to listen on     |
| `BOON_DB` | `boon.db` | Where to keep the database  |

Run the tests with `go test ./...`.

`go build` produces a single file (`boon`, or `boon.exe` on Windows) with the web page built in. That one file is everything you need to deploy.

## Put it on the internet

The included `Dockerfile` works on most hosts (Fly.io, Render, Railway and others). Give the app a persistent disk and set `BOON_DB` to a path on it, such as `/data/boon.db`. Otherwise reports disappear each time the app restarts.

## What changed from 2019

| 2019 problem | Fix |
|---|---|
| The form submitted to a `.js` file and `input-handling.js` was empty, so reports never reached the server | `app.js` sends reports to `POST /api/reports` |
| No pins were ever drawn, and the "list reports" handler was commented out | `GET /api/reports` plus coloured pins with popups |
| `d, err := …` hid the global database handle, so the first report crashed the server | The store is passed into the handlers explicitly |
| Latitude and longitude stored as `INT`, so 28.6024 became 28 | Stored as `REAL` (covered by a test) |
| The form asked four questions but the database had one free-text "Community" field | Separate `food`, `water`, `shelter` and `firstAid` fields |
| MySQL with a hard-coded `root:password` | SQLite file, nothing to configure |
| Google Maps API key committed in public | Leaflet and OpenStreetMap, no key needed |
| The server never served the page, a second HTML document was pasted inside the first, and the contact form posted to `action_page.php` | Go serves the embedded page, with one clean HTML document |
| Pre-modules `GOPATH` build, plus compiled `.a` files, `.idea` and `.DS_Store` committed | Go modules and a `.gitignore` |

## Ideas for next

- **Off-grid reports:** accept reports over Meshtastic (LoRa mesh) or APRS/Winlink ham radio for when cell towers are down.
- **Trust:** let people confirm someone else's report, and show official Red Cross and FEMA shelters next to crowd reports.
- **Text in, pin out:** turn free-text messages ("gym on Elm still has water") into structured reports.

MIT licensed. See `LICENSE`.
