package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func testServer(t *testing.T) *server {
	t.Helper()
	db, err := openTestDB(t)
	if err != nil {
		t.Fatal(err)
	}
	s := &server{db: db}
	if err := s.migrate(); err != nil {
		t.Fatal(err)
	}
	return s
}

func openTestDB(t *testing.T) (*sqlDB, error) {
	t.Helper()
	return openSQLite(filepath.Join(t.TempDir(), "t.db"))
}

func post(t *testing.T, h http.Handler, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func get(t *testing.T, h http.Handler, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRegisterRequiresAdultAndClub(t *testing.T) {
	h := testServer(t).routes()
	rec := post(t, h, "/api/register", "", map[string]any{"nick": "kuba", "password": "tajne1", "clubId": "lech", "adult": false})
	if rec.Code != 400 {
		t.Fatalf("minor: %d %s", rec.Code, rec.Body.String())
	}
	rec = post(t, h, "/api/register", "", map[string]any{"nick": "kuba", "password": "tajne1", "clubId": "lech", "adult": true})
	if rec.Code != 200 {
		t.Fatalf("register: %d %s", rec.Code, rec.Body.String())
	}
}

func TestNearbyHidesExactPointAndShowsRoundedDistance(t *testing.T) {
	s := testServer(t)
	h := s.routes()
	a := register(t, h, "ania", "lech")
	b := register(t, h, "bartek", "legia")
	post(t, h, "/api/presence", a, map[string]any{"lat": 52.39722, "lng": 16.85806})
	post(t, h, "/api/presence", b, map[string]any{"lat": 52.40000, "lng": 16.86000})
	rec := get(t, h, "/api/nearby", a)
	if rec.Code != 200 {
		t.Fatalf("nearby: %d %s", rec.Code, rec.Body.String())
	}
	var pins []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &pins); err != nil {
		t.Fatal(err)
	}
	if len(pins) != 1 {
		t.Fatalf("pins: %s", rec.Body.String())
	}
	if _, ok := pins[0]["lat"]; ok {
		t.Fatal("nearby must not expose exact coordinates")
	}
	meters := int(pins[0]["meters"].(float64))
	if meters%50 != 0 {
		t.Fatalf("distance should be rounded, got %d", meters)
	}
}

func TestShopBuyNeedsPresenceAndRaisesPrestige(t *testing.T) {
	h := testServer(t).routes()
	token := register(t, h, "ewa", "lech")
	rec := post(t, h, "/api/shops/shop-lech/buy", token, map[string]any{"itemId": "scarf-basic"})
	if rec.Code != 400 {
		t.Fatalf("buy without position: %d %s", rec.Code, rec.Body.String())
	}
	post(t, h, "/api/presence", token, map[string]any{"lat": 52.39722, "lng": 16.85806})
	rec = post(t, h, "/api/shops/shop-lech/buy", token, map[string]any{"itemId": "scarf-basic"})
	if rec.Code != 200 {
		t.Fatalf("buy: %d %s", rec.Code, rec.Body.String())
	}
	rec = post(t, h, "/api/wear", token, map[string]any{"itemId": "scarf-basic"})
	if rec.Code != 200 {
		t.Fatalf("wear: %d %s", rec.Code, rec.Body.String())
	}
	var me user
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	if me.Coins != 25 || me.Scarf != "scarf-basic" || me.Prestige != 10 {
		t.Fatalf("after wear: %+v", me)
	}
}

func TestRivalryRanksClubAfterTrip(t *testing.T) {
	h := testServer(t).routes()
	token := register(t, h, "rywal", "lech")
	post(t, h, "/api/matches/r19-8/trip", token, map[string]any{})
	rec := get(t, h, "/api/rivalry", token)
	if rec.Code != 200 {
		t.Fatalf("rivalry: %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Clubs []clubScore `json:"clubs"`
		Matches []matchRivalry `json:"matches"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Clubs) != 18 || out.Clubs[0].Club != "Lech Poznań" || out.Clubs[0].Trips != 1 {
		t.Fatalf("table: %+v", out.Clubs[:1])
	}
	var found bool
	for _, match := range out.Matches {
		if match.MatchID == "r19-8" && match.HomeFans == 1 && match.Leader == "Lech Poznań" {
			found = true
		}
	}
	if !found {
		t.Fatalf("match rivalry: %+v", out.Matches)
	}
}

func TestEveryListedPlaceCanBeClaimedFromItsCenter(t *testing.T) {
	loadPlaces()
	if len(places) < 40000 || len(places) >= 45418 {
		t.Fatalf("places: %d", len(places))
	}
	for _, mark := range places {
		if (mark.Name == "Śródmieście" || mark.Name == "Ochota" || mark.Name == "Mokotów" || mark.Name == "Ursus" || mark.Name == "Wawer") && mark.Admin3 == "146501" {
			t.Fatalf("district still has its own mark: %s", mark.Name)
		}
	}
	if _, ok := placeByID["754351"]; !ok {
		t.Fatal("Ząbki should keep its own mark")
	}
	h := testServer(t).routes()
	token := register(t, h, "znak", "legia")
	post(t, h, "/api/presence", token, map[string]any{"lat": 52.22977, "lng": 21.01178})
	rec := get(t, h, "/api/marks", token)
	if rec.Code != 200 {
		t.Fatalf("marks: %d %s", rec.Code, rec.Body.String())
	}
	var marks []markView
	if err := json.Unmarshal(rec.Body.Bytes(), &marks); err != nil {
		t.Fatal(err)
	}
	if len(marks) == 0 || marks[0].Name != "Warszawa" {
		t.Fatalf("marks: %+v", marks)
	}
	for _, mark := range marks {
		if mark.Name == "Śródmieście" || mark.Name == "Ochota" || mark.Name == "Ursus" || mark.Name == "Mokotów" {
			t.Fatalf("big city still split into district marks: %+v", marks)
		}
	}
	post(t, h, "/api/presence", token, map[string]any{"lat": 50.06143, "lng": 19.93658})
	rec = post(t, h, "/api/marks/756135/claim", token, map[string]any{})
	if rec.Code != 400 {
		t.Fatalf("claim from another city: %d %s", rec.Code, rec.Body.String())
	}
	post(t, h, "/api/presence", token, map[string]any{"lat": 52.19517, "lng": 20.88419})
	rec = get(t, h, "/api/region", token)
	if rec.Code != 200 || !containsAll(rec.Body.String(), `"name":"Warszawa"`) {
		t.Fatalf("district should belong to the city region: %s", rec.Body.String())
	}
	rec = get(t, h, "/api/marks", token)
	if err := json.Unmarshal(rec.Body.Bytes(), &marks); err != nil {
		t.Fatal(err)
	}
	foundCity := false
	for _, mark := range marks {
		if mark.Name == "Warszawa" {
			foundCity = true
		}
		if mark.Name == "Ursus" || mark.Name == "Mokotów" {
			t.Fatalf("district still listed: %+v", marks)
		}
	}
	if !foundCity {
		t.Fatalf("district should still show the city mark: %+v", marks)
	}
	rec = post(t, h, "/api/marks/756135/claim", token, map[string]any{})
	if rec.Code != 400 {
		t.Fatalf("claim before walking the region: %d %s", rec.Code, rec.Body.String())
	}
	walkRegion(t, h, token, 52.19517, 20.88419)
	rec = get(t, h, "/api/region", token)
	if rec.Code != 200 || !containsAll(rec.Body.String(), `"name":"Warszawa"`, `"mine":true`) {
		t.Fatalf("walk should claim the city region: %s", rec.Body.String())
	}
	rec = get(t, h, "/api/expansion", token)
	var exp struct {
		Held []struct {
			Name string `json:"name"`
			Club string `json:"club"`
		} `json:"held"`
		PlacesTotal int `json:"placesTotal"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &exp); err != nil {
		t.Fatal(err)
	}
	if exp.PlacesTotal < 40000 || len(exp.Held) != 1 || exp.Held[0].Name != "Warszawa" || exp.Held[0].Club != "Legia Warszawa" {
		t.Fatalf("expansion: %+v", exp)
	}
}

func TestRegionShowsClubAdvantageWithoutExactPoints(t *testing.T) {
	h := testServer(t).routes()
	legia := register(t, h, "legiafan", "legia")
	legia2 := register(t, h, "legiafan2", "legia")
	lech := register(t, h, "lechfan", "lech")
	post(t, h, "/api/presence", legia, map[string]any{"lat": 52.22977, "lng": 21.01178})
	post(t, h, "/api/presence", legia2, map[string]any{"lat": 52.23040, "lng": 21.01178})
	post(t, h, "/api/presence", lech, map[string]any{"lat": 52.22990, "lng": 21.01210})
	rec := get(t, h, "/api/region", legia)
	if rec.Code != 200 {
		t.Fatalf("region: %d %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !containsAll(body, `"name":"Warszawa"`, `"club":"Legia Warszawa"`, `"count":2`, `"club":"Lech Poznań"`, `"count":1`, `"leader":"Legia Warszawa"`) {
		t.Fatalf("advantage: %s", body)
	}
	if containsAll(body, `"lat"`) || containsAll(body, `"nick"`) {
		t.Fatalf("region leaked a person: %s", body)
	}
}

func walkRegion(t *testing.T, h http.Handler, token string, lat, lng float64) {
	t.Helper()
	post(t, h, "/api/presence", token, map[string]any{"lat": lat, "lng": lng})
	for i := 1; i <= 10; i++ {
		post(t, h, "/api/presence", token, map[string]any{"lat": lat + float64(i)*0.00065, "lng": lng})
	}
}

func containsAll(body string, parts ...string) bool {
	for _, part := range parts {
		if !containsText(body, part) {
			return false
		}
	}
	return true
}

func containsText(body, part string) bool {
	return len(body) >= len(part) && (body == part || len(part) == 0 || stringIndex(body, part) >= 0)
}

func stringIndex(body, part string) int {
	for i := 0; i+len(part) <= len(body); i++ {
		if body[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}

func TestMatchesUseRealRound(t *testing.T) {
	h := testServer(t).routes()
	rec := get(t, h, "/api/matches", "")
	var list []Match
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 9 || list[0].Home != "Radomiak Radom" || list[0].City != "Radom" {
		t.Fatalf("matches: %+v", list)
	}
}

func register(t *testing.T, h http.Handler, nick, club string) string {
	t.Helper()
	rec := post(t, h, "/api/register", "", map[string]any{"nick": nick, "password": "tajne1", "clubId": club, "adult": true})
	if rec.Code != 200 {
		t.Fatalf("register %s: %s", nick, rec.Body.String())
	}
	var out struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out.Token
}
