package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type server struct {
	db *sql.DB
	mu sync.Mutex
}

type user struct {
	ID         int64   `json:"id"`
	Nick       string  `json:"nick"`
	ClubID     string  `json:"clubId"`
	Club       string  `json:"club"`
	City       string  `json:"city"`
	Respect    int     `json:"respect"`
	Prestige   int     `json:"prestige"`
	Title      string  `json:"title"`
	Coins      int     `json:"coins"`
	Scarf      string  `json:"scarf"`
	Shirt      string  `json:"shirt"`
	Looking    string  `json:"looking"`
	GroupID    *int64  `json:"groupId"`
	GroupName  string  `json:"groupName"`
}

func main() {
	path := os.Getenv("WYJAZD_DB")
	if path == "" {
		path = "wyjazd.db"
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		log.Fatal(err)
	}
	s := &server{db: db}
	if err := s.migrate(); err != nil {
		log.Fatal(err)
	}
	addr := os.Getenv("WYJAZD_ADDR")
	if addr == "" {
		addr = "0.0.0.0:8787"
	}
	log.Printf("Wyjazd API http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, s.routes()))
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true})
	})
	mux.HandleFunc("GET /api/clubs", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, clubs)
	})
	mux.HandleFunc("GET /api/matches", s.listMatches)
	mux.HandleFunc("POST /api/register", s.register)
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("GET /api/me", s.auth(s.me))
	mux.HandleFunc("POST /api/looking", s.auth(s.setLooking))
	mux.HandleFunc("POST /api/presence", s.auth(s.presence))
	mux.HandleFunc("GET /api/nearby", s.auth(s.nearby))
	mux.HandleFunc("GET /api/groups", s.auth(s.listGroups))
	mux.HandleFunc("POST /api/groups", s.auth(s.createGroup))
	mux.HandleFunc("POST /api/groups/{id}/join", s.auth(s.joinGroup))
	mux.HandleFunc("POST /api/matches/{id}/trip", s.auth(s.joinTrip))
	mux.HandleFunc("GET /api/matches/{id}/trip", s.auth(s.tripPeople))
	mux.HandleFunc("POST /api/matches/{id}/checkin", s.auth(s.checkin))
	mux.HandleFunc("POST /api/meet", s.auth(s.meet))
	mux.HandleFunc("GET /api/meets", s.auth(s.listMeets))
	mux.HandleFunc("POST /api/meets/{id}/accept", s.auth(s.acceptMeet))
	mux.HandleFunc("GET /api/shops", s.auth(s.listShops))
	mux.HandleFunc("GET /api/items", s.listItems)
	mux.HandleFunc("GET /api/bag", s.auth(s.bag))
	mux.HandleFunc("POST /api/shops/{id}/buy", s.auth(s.buy))
	mux.HandleFunc("POST /api/wear", s.auth(s.wear))
	mux.HandleFunc("GET /api/rivalry", s.auth(s.rivalry))
	mux.HandleFunc("GET /api/marks", s.auth(s.listMarks))
	mux.HandleFunc("POST /api/marks/{id}/claim", s.auth(s.claimMark))
	mux.HandleFunc("GET /api/region", s.auth(s.currentRegion))
	mux.HandleFunc("GET /api/expansion", s.auth(s.expansion))
	return withCORS(mux)
}

func (s *server) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY,
  nick TEXT NOT NULL UNIQUE,
  pass TEXT NOT NULL,
  club_id TEXT NOT NULL,
  respect INTEGER NOT NULL DEFAULT 0,
  looking TEXT NOT NULL DEFAULT 'none',
  adult INTEGER NOT NULL,
  created TEXT NOT NULL,
  coins INTEGER NOT NULL DEFAULT 50,
  scarf TEXT NOT NULL DEFAULT '',
  shirt TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS sessions (
  token TEXT PRIMARY KEY,
  user_id INTEGER NOT NULL,
  created TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS presence (
  user_id INTEGER PRIMARY KEY,
  lat REAL NOT NULL,
  lng REAL NOT NULL,
  seen TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS groups (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL,
  club_id TEXT NOT NULL,
  city TEXT NOT NULL,
  owner_id INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS group_members (
  group_id INTEGER NOT NULL,
  user_id INTEGER NOT NULL UNIQUE
);
CREATE TABLE IF NOT EXISTS trips (
  match_id TEXT NOT NULL,
  user_id INTEGER NOT NULL,
  UNIQUE(match_id, user_id)
);
CREATE TABLE IF NOT EXISTS checkins (
  match_id TEXT NOT NULL,
  user_id INTEGER NOT NULL,
  UNIQUE(match_id, user_id)
);
CREATE TABLE IF NOT EXISTS meets (
  id INTEGER PRIMARY KEY,
  from_id INTEGER NOT NULL,
  to_id INTEGER NOT NULL,
  kind TEXT NOT NULL,
  status TEXT NOT NULL,
  UNIQUE(from_id, to_id, kind)
);
CREATE TABLE IF NOT EXISTS bag (
  user_id INTEGER NOT NULL,
  item_id TEXT NOT NULL,
  UNIQUE(user_id, item_id)
);
CREATE TABLE IF NOT EXISTS marks (
  spot_id TEXT PRIMARY KEY,
  club_id TEXT NOT NULL,
  user_id INTEGER NOT NULL,
  updated TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS mark_claims (
  user_id INTEGER NOT NULL,
  spot_id TEXT NOT NULL,
  day TEXT NOT NULL,
  UNIQUE(user_id, spot_id, day)
);
CREATE TABLE IF NOT EXISTS region_walks (
  user_id INTEGER NOT NULL,
  spot_id TEXT NOT NULL,
  day TEXT NOT NULL,
  meters REAL NOT NULL,
  last_lat REAL NOT NULL,
  last_lng REAL NOT NULL,
  PRIMARY KEY(user_id, spot_id, day)
);
`)
	if err != nil {
		return err
	}
	if err := s.ensureUserColumns(); err != nil {
		return err
	}
	return s.ensureMarkColumns()
}

func (s *server) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nick     string `json:"nick"`
		Password string `json:"password"`
		ClubID   string `json:"clubId"`
		Adult    bool   `json:"adult"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Zły zapis")
		return
	}
	in.Nick = strings.TrimSpace(in.Nick)
	if !in.Adult {
		writeErr(w, 400, "Gra jest tylko dla osób pełnoletnich")
		return
	}
	if len(in.Nick) < 3 || len(in.Password) < 6 {
		writeErr(w, 400, "Nick od 3 znaków, hasło od 6")
		return
	}
	if _, ok := clubByID(in.ClubID); !ok {
		writeErr(w, 400, "Wybierz klub Ekstraklasy")
		return
	}
	res, err := s.db.Exec(`INSERT INTO users(nick, pass, club_id, adult, created, coins) VALUES(?,?,?,?,?,?)`,
		in.Nick, hashPass(in.Password), in.ClubID, 1, time.Now().UTC().Format(time.RFC3339), 50)
	if err != nil {
		writeErr(w, 409, "Ten nick jest już zajęty")
		return
	}
	id, _ := res.LastInsertId()
	token, err := s.newSession(id)
	if err != nil {
		writeErr(w, 500, "Nie udało się założyć sesji")
		return
	}
	writeJSON(w, 200, map[string]any{"token": token, "me": s.loadUser(id)})
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Nick     string `json:"nick"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Zły zapis")
		return
	}
	var id int64
	var pass string
	err := s.db.QueryRow(`SELECT id, pass FROM users WHERE nick = ?`, strings.TrimSpace(in.Nick)).Scan(&id, &pass)
	if err != nil || pass != hashPass(in.Password) {
		writeErr(w, 401, "Zły nick albo hasło")
		return
	}
	token, err := s.newSession(id)
	if err != nil {
		writeErr(w, 500, "Nie udało się założyć sesji")
		return
	}
	writeJSON(w, 200, map[string]any{"token": token, "me": s.loadUser(id)})
}

func (s *server) me(w http.ResponseWriter, r *http.Request, u user) {
	writeJSON(w, 200, s.loadUser(u.ID))
}

func (s *server) setLooking(w http.ResponseWriter, r *http.Request, u user) {
	var in struct {
		Looking string `json:"looking"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Zły zapis")
		return
	}
	switch in.Looking {
	case "none", "company", "partner":
	default:
		writeErr(w, 400, "Nieznany wybór")
		return
	}
	_, _ = s.db.Exec(`UPDATE users SET looking = ? WHERE id = ?`, in.Looking, u.ID)
	writeJSON(w, 200, s.loadUser(u.ID))
}

func (s *server) presence(w http.ResponseWriter, r *http.Request, u user) {
	var in struct {
		Lat float64 `json:"lat"`
		Lng float64 `json:"lng"`
	}
	if err := readJSON(r, &in); err != nil || !validCoord(in.Lat, in.Lng) {
		writeErr(w, 400, "Brak pozycji")
		return
	}
	_, err := s.db.Exec(`INSERT INTO presence(user_id, lat, lng, seen) VALUES(?,?,?,?)
		ON CONFLICT(user_id) DO UPDATE SET lat=excluded.lat, lng=excluded.lng, seen=excluded.seen`,
		u.ID, in.Lat, in.Lng, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		writeErr(w, 500, "Nie zapisano pozycji")
		return
	}
	region, claimed := s.noteWalk(u, in.Lat, in.Lng)
	out := map[string]any{"ok": true, "region": region, "claimed": claimed}
	if claimed {
		out["me"] = s.loadUser(u.ID)
	}
	writeJSON(w, 200, out)
}

func (s *server) nearby(w http.ResponseWriter, r *http.Request, u user) {
	var lat, lng float64
	var seen string
	err := s.db.QueryRow(`SELECT lat, lng, seen FROM presence WHERE user_id = ?`, u.ID).Scan(&lat, &lng, &seen)
	if err != nil {
		writeJSON(w, 200, []any{})
		return
	}
	cut := time.Now().UTC().Add(-3 * time.Minute).Format(time.RFC3339)
	rows, err := s.db.Query(`
SELECT u.id, u.nick, u.club_id, u.respect, u.looking, u.scarf, u.shirt, p.lat, p.lng
FROM presence p JOIN users u ON u.id = p.user_id
WHERE p.user_id != ? AND p.seen >= ?`, u.ID, cut)
	if err != nil {
		writeErr(w, 500, "Nie udało się odczytać okolicy")
		return
	}
	defer rows.Close()
	type pin struct {
		ID       int64   `json:"id"`
		Nick     string  `json:"nick"`
		ClubID   string  `json:"clubId"`
		Club     string  `json:"club"`
		Title    string  `json:"title"`
		Looking  string  `json:"looking"`
		Meters   int     `json:"meters"`
		SameClub bool    `json:"sameClub"`
	}
	out := []pin{}
	for rows.Next() {
		var id int64
		var nick, clubID, looking, scarf, shirt string
		var respect int
		var plat, plng float64
		if err := rows.Scan(&id, &nick, &clubID, &respect, &looking, &scarf, &shirt, &plat, &plng); err != nil {
			continue
		}
		meters := int(haversine(lat, lng, plat, plng))
		if meters > 2500 {
			continue
		}
		if looking == "partner" && u.Looking != "partner" {
			looking = "none"
		}
		club, _ := clubByID(clubID)
		out = append(out, pin{
			ID: id, Nick: nick, ClubID: clubID, Club: club.Name, Title: titleFor(respect + itemPrestige(scarf) + itemPrestige(shirt)),
			Looking: looking, Meters: roundMeters(meters), SameClub: clubID == u.ClubID,
		})
	}
	writeJSON(w, 200, out)
}

func (s *server) listMatches(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, matches())
}

func (s *server) listGroups(w http.ResponseWriter, r *http.Request, u user) {
	rows, err := s.db.Query(`
SELECT g.id, g.name, g.club_id, g.city, COUNT(m.user_id)
FROM groups g LEFT JOIN group_members m ON m.group_id = g.id
GROUP BY g.id ORDER BY g.id DESC`)
	if err != nil {
		writeErr(w, 500, "Nie udało się odczytać grup")
		return
	}
	defer rows.Close()
	type group struct {
		ID      int64  `json:"id"`
		Name    string `json:"name"`
		ClubID  string `json:"clubId"`
		Club    string `json:"club"`
		City    string `json:"city"`
		Members int    `json:"members"`
		Mine    bool   `json:"mine"`
	}
	out := []group{}
	for rows.Next() {
		var g group
		if err := rows.Scan(&g.ID, &g.Name, &g.ClubID, &g.City, &g.Members); err != nil {
			continue
		}
		club, _ := clubByID(g.ClubID)
		g.Club = club.Name
		g.Mine = u.GroupID != nil && *u.GroupID == g.ID
		out = append(out, g)
	}
	writeJSON(w, 200, out)
}

func (s *server) createGroup(w http.ResponseWriter, r *http.Request, u user) {
	if u.GroupID != nil {
		writeErr(w, 409, "Jesteś już w grupie")
		return
	}
	var in struct {
		Name string `json:"name"`
		City string `json:"city"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Zły zapis")
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	in.City = strings.TrimSpace(in.City)
	if len(in.Name) < 3 || in.City == "" {
		writeErr(w, 400, "Podaj nazwę grupy i miasto")
		return
	}
	res, err := s.db.Exec(`INSERT INTO groups(name, club_id, city, owner_id) VALUES(?,?,?,?)`, in.Name, u.ClubID, in.City, u.ID)
	if err != nil {
		writeErr(w, 500, "Nie udało się założyć grupy")
		return
	}
	id, _ := res.LastInsertId()
	_, _ = s.db.Exec(`INSERT INTO group_members(group_id, user_id) VALUES(?,?)`, id, u.ID)
	s.addRespect(u.ID, 15)
	s.addCoins(u.ID, 20)
	writeJSON(w, 200, s.loadUser(u.ID))
}

func (s *server) joinGroup(w http.ResponseWriter, r *http.Request, u user) {
	if u.GroupID != nil {
		writeErr(w, 409, "Jesteś już w grupie")
		return
	}
	id := r.PathValue("id")
	var clubID string
	if err := s.db.QueryRow(`SELECT club_id FROM groups WHERE id = ?`, id).Scan(&clubID); err != nil {
		writeErr(w, 404, "Nie ma takiej grupy")
		return
	}
	if clubID != u.ClubID {
		writeErr(w, 403, "Do tej grupy wchodzą kibice tego samego klubu")
		return
	}
	_, err := s.db.Exec(`INSERT INTO group_members(group_id, user_id) VALUES(?,?)`, id, u.ID)
	if err != nil {
		writeErr(w, 409, "Nie udało się dołączyć")
		return
	}
	s.addRespect(u.ID, 8)
	s.addCoins(u.ID, 10)
	writeJSON(w, 200, s.loadUser(u.ID))
}

func (s *server) joinTrip(w http.ResponseWriter, r *http.Request, u user) {
	id := r.PathValue("id")
	if !matchExists(id) {
		writeErr(w, 404, "Nie ma takiego meczu")
		return
	}
	res, err := s.db.Exec(`INSERT OR IGNORE INTO trips(match_id, user_id) VALUES(?,?)`, id, u.ID)
	if err != nil {
		writeErr(w, 500, "Nie udało się zapisać wyjazdu")
		return
	}
	if n, _ := res.RowsAffected(); n == 1 {
		s.addRespect(u.ID, 10)
		s.addCoins(u.ID, 15)
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *server) tripPeople(w http.ResponseWriter, r *http.Request, u user) {
	rows, err := s.db.Query(`
SELECT u.nick, u.club_id FROM trips t JOIN users u ON u.id = t.user_id WHERE t.match_id = ?`, r.PathValue("id"))
	if err != nil {
		writeErr(w, 500, "Nie udało się odczytać wyjazdu")
		return
	}
	defer rows.Close()
	type person struct {
		Nick string `json:"nick"`
		Club string `json:"club"`
	}
	out := []person{}
	for rows.Next() {
		var nick, clubID string
		if err := rows.Scan(&nick, &clubID); err != nil {
			continue
		}
		club, _ := clubByID(clubID)
		out = append(out, person{Nick: nick, Club: club.Name})
	}
	writeJSON(w, 200, out)
}

func (s *server) checkin(w http.ResponseWriter, r *http.Request, u user) {
	id := r.PathValue("id")
	var found *Match
	for _, m := range matches() {
		if m.ID == id {
			mm := m
			found = &mm
			break
		}
	}
	if found == nil {
		writeErr(w, 404, "Nie ma takiego meczu")
		return
	}
	kick, err := time.Parse(time.RFC3339, found.Kickoff)
	if err != nil {
		writeErr(w, 500, "Zła godzina meczu")
		return
	}
	now := time.Now()
	if now.Before(kick.Add(-4*time.Hour)) || now.After(kick.Add(3*time.Hour)) {
		writeErr(w, 400, "Meldunek działa od 4 godzin przed meczem do 3 godzin po rozpoczęciu")
		return
	}
	var lat, lng float64
	if err := s.db.QueryRow(`SELECT lat, lng FROM presence WHERE user_id = ?`, u.ID).Scan(&lat, &lng); err != nil {
		writeErr(w, 400, "Najpierw włącz pozycję w mieście")
		return
	}
	if haversine(lat, lng, found.Lat, found.Lng) > 700 {
		writeErr(w, 400, "Jesteś za daleko od stadionu")
		return
	}
	res, err := s.db.Exec(`INSERT OR IGNORE INTO checkins(match_id, user_id) VALUES(?,?)`, id, u.ID)
	if err != nil {
		writeErr(w, 500, "Nie udało się zameldować")
		return
	}
	if n, _ := res.RowsAffected(); n == 1 {
		s.addRespect(u.ID, 25)
		s.addCoins(u.ID, 40)
	}
	writeJSON(w, 200, s.loadUser(u.ID))
}

func (s *server) meet(w http.ResponseWriter, r *http.Request, u user) {
	var in struct {
		UserID int64  `json:"userId"`
		Kind   string `json:"kind"`
	}
	if err := readJSON(r, &in); err != nil || in.UserID == u.ID {
		writeErr(w, 400, "Zły zapis")
		return
	}
	if in.Kind != "meet" && in.Kind != "partner" {
		writeErr(w, 400, "Nieznany rodzaj spotkania")
		return
	}
	other := s.loadUser(in.UserID)
	if other.ID == 0 {
		writeErr(w, 404, "Nie ma takiej osoby")
		return
	}
	if in.Kind == "partner" && (u.Looking != "partner" || other.Looking != "partner") {
		writeErr(w, 403, "Obie osoby muszą szukać kogoś o podobnym kibicowaniu")
		return
	}
	_, err := s.db.Exec(`INSERT INTO meets(from_id, to_id, kind, status) VALUES(?,?,?,?)`, u.ID, in.UserID, in.Kind, "pending")
	if err != nil {
		writeErr(w, 409, "Zaproszenie już poszło")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *server) listMeets(w http.ResponseWriter, r *http.Request, u user) {
	rows, err := s.db.Query(`
SELECT m.id, m.kind, m.status, a.nick, b.nick, m.from_id, m.to_id
FROM meets m JOIN users a ON a.id = m.from_id JOIN users b ON b.id = m.to_id
WHERE m.from_id = ? OR m.to_id = ? ORDER BY m.id DESC`, u.ID, u.ID)
	if err != nil {
		writeErr(w, 500, "Nie udało się odczytać zaproszeń")
		return
	}
	defer rows.Close()
	type meet struct {
		ID     int64  `json:"id"`
		Kind   string `json:"kind"`
		Status string `json:"status"`
		From   string `json:"from"`
		To     string `json:"to"`
		Mine   bool   `json:"incoming"`
	}
	out := []meet{}
	for rows.Next() {
		var m meet
		var fromID, toID int64
		if err := rows.Scan(&m.ID, &m.Kind, &m.Status, &m.From, &m.To, &fromID, &toID); err != nil {
			continue
		}
		m.Mine = toID == u.ID && m.Status == "pending"
		out = append(out, m)
	}
	writeJSON(w, 200, out)
}

func (s *server) acceptMeet(w http.ResponseWriter, r *http.Request, u user) {
	res, err := s.db.Exec(`UPDATE meets SET status = 'accepted' WHERE id = ? AND to_id = ? AND status = 'pending'`, r.PathValue("id"), u.ID)
	if err != nil {
		writeErr(w, 500, "Nie udało się przyjąć")
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeErr(w, 404, "Nie ma takiego zaproszenia")
		return
	}
	s.addRespect(u.ID, 6)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *server) auth(next func(http.ResponseWriter, *http.Request, user)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		var id int64
		err := s.db.QueryRow(`SELECT user_id FROM sessions WHERE token = ?`, token).Scan(&id)
		if err != nil {
			writeErr(w, 401, "Zaloguj się")
			return
		}
		u := s.loadUser(id)
		if u.ID == 0 {
			writeErr(w, 401, "Zaloguj się")
			return
		}
		next(w, r, u)
	}
}

func (s *server) loadUser(id int64) user {
	var u user
	var clubID string
	err := s.db.QueryRow(`SELECT id, nick, club_id, respect, looking, coins, scarf, shirt FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Nick, &clubID, &u.Respect, &u.Looking, &u.Coins, &u.Scarf, &u.Shirt)
	if err != nil {
		return user{}
	}
	club, _ := clubByID(clubID)
	u.ClubID = clubID
	u.Club = club.Name
	u.City = club.City
	u.Prestige = u.Respect + itemPrestige(u.Scarf) + itemPrestige(u.Shirt)
	u.Title = titleFor(u.Prestige)
	var gid int64
	var gname string
	err = s.db.QueryRow(`SELECT g.id, g.name FROM group_members m JOIN groups g ON g.id = m.group_id WHERE m.user_id = ?`, id).Scan(&gid, &gname)
	if err == nil {
		u.GroupID = &gid
		u.GroupName = gname
	}
	return u
}

func (s *server) addRespect(id int64, n int) {
	_, _ = s.db.Exec(`UPDATE users SET respect = respect + ? WHERE id = ?`, n, id)
}

func (s *server) addCoins(id int64, n int) {
	_, _ = s.db.Exec(`UPDATE users SET coins = coins + ? WHERE id = ?`, n, id)
}

func (s *server) ensureUserColumns() error {
	cols := map[string]string{}
	rows, err := s.db.Query(`PRAGMA table_info(users)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		cols[name] = ctype
	}
	for _, col := range []struct{ name, def string }{
		{"coins", "INTEGER NOT NULL DEFAULT 50"},
		{"scarf", "TEXT NOT NULL DEFAULT ''"},
		{"shirt", "TEXT NOT NULL DEFAULT ''"},
	} {
		if _, ok := cols[col.name]; ok {
			continue
		}
		if _, err := s.db.Exec(`ALTER TABLE users ADD COLUMN ` + col.name + ` ` + col.def); err != nil {
			return err
		}
	}
	return nil
}

func (s *server) ensureMarkColumns() error {
	cols := map[string]bool{}
	rows, err := s.db.Query(`PRAGMA table_info(marks)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		cols[name] = true
	}
	if !cols["group_name"] {
		if _, err := s.db.Exec(`ALTER TABLE marks ADD COLUMN group_name TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	return nil
}

func (s *server) newSession(userID int64) (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	_, err := s.db.Exec(`INSERT INTO sessions(token, user_id, created) VALUES(?,?,?)`, token, userID, time.Now().UTC().Format(time.RFC3339))
	return token, err
}

func hashPass(pass string) string {
	sum := sha256.Sum256([]byte("wyjazd:" + pass))
	return hex.EncodeToString(sum[:])
}

func titleFor(respect int) string {
	switch {
	case respect >= 400:
		return "Legenda"
	case respect >= 150:
		return "Wyjazdowiec"
	case respect >= 50:
		return "Swój"
	default:
		return "Nowy"
	}
}

func matchExists(id string) bool {
	for _, m := range matches() {
		if m.ID == id {
			return true
		}
	}
	return false
}

func validCoord(lat, lng float64) bool {
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180 && !(lat == 0 && lng == 0)
}

func haversine(lat1, lng1, lat2, lng2 float64) float64 {
	const r = 6371000
	p1 := lat1 * math.Pi / 180
	p2 := lat2 * math.Pi / 180
	dp := (lat2 - lat1) * math.Pi / 180
	dl := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return 2 * r * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func roundMeters(m int) int {
	if m < 50 {
		return 50
	}
	return ((m + 25) / 50) * 50
}

func readJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}
