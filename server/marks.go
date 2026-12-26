package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"sort"
	"sync"
	"time"
)

//go:embed places.json
var placesJSON []byte

type place struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Lat    float64 `json:"lat"`
	Lng    float64 `json:"lng"`
	Pop    int     `json:"pop"`
	Kind   string  `json:"kind"`
	Admin3 string  `json:"admin3"`
}

type markView struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Kind    string  `json:"kind"`
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	ClubID  string  `json:"clubId"`
	Club    string  `json:"club"`
	Meters  int     `json:"meters"`
	Mine    bool    `json:"mine"`
	CanTake bool    `json:"canTake"`
}

var (
	placeOnce  sync.Once
	places     []place
	placeByID  map[string]place
	placeReach map[string]float64
)

func loadPlaces() {
	placeOnce.Do(func() {
		if err := json.Unmarshal(placesJSON, &places); err != nil {
			panic(err)
		}
		places, placeReach = thinCityMarks(places)
		placeByID = make(map[string]place, len(places))
		for _, item := range places {
			placeByID[item.ID] = item
		}
	})
}

func absorbRadius(p place) float64 {
	switch {
	case p.Pop >= 20000:
		return 1500
	default:
		return 800
	}
}

func cityMark(p place) bool {
	return p.Pop >= 50000
}

func thinCityMarks(in []place) ([]place, map[string]float64) {
	sorted := append([]place(nil), in...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Pop == sorted[j].Pop {
			return sorted[i].Name < sorted[j].Name
		}
		return sorted[i].Pop > sorted[j].Pop
	})
	kept := make([]place, 0, len(sorted))
	reach := map[string]float64{}
	buckets := map[[2]int][]int{}
	cityByAdmin := map[string]int{}
	for _, item := range sorted {
		key := [2]int{int(item.Lat * 5), int(item.Lng * 5)}
		skip := false
		if item.Admin3 != "" {
			if idx, ok := cityByAdmin[item.Admin3]; ok {
				owner := kept[idx]
				dist := haversine(item.Lat, item.Lng, owner.Lat, owner.Lng)
				if dist <= 25000 && owner.Pop > item.Pop {
					skip = true
					if dist+800 > reach[owner.ID] {
						reach[owner.ID] = dist + 800
					}
				}
			}
		}
		if !skip {
			for dx := -1; dx <= 1 && !skip; dx++ {
				for dy := -1; dy <= 1 && !skip; dy++ {
					for _, idx := range buckets[[2]int{key[0] + dx, key[1] + dy}] {
						owner := kept[idx]
						if haversine(item.Lat, item.Lng, owner.Lat, owner.Lng) <= absorbRadius(owner) {
							skip = true
							break
						}
					}
				}
			}
		}
		if skip {
			continue
		}
		buckets[key] = append(buckets[key], len(kept))
		kept = append(kept, item)
		reach[item.ID] = claimRadiusBase(item)
		if cityMark(item) && item.Admin3 != "" {
			cityByAdmin[item.Admin3] = len(kept) - 1
		}
	}
	for id, radius := range reach {
		if radius > 20000 {
			reach[id] = 20000
		}
	}
	return kept, reach
}

func claimRadiusBase(p place) float64 {
	switch {
	case p.Pop >= 100000:
		return 8000
	case p.Pop >= 20000:
		return 4000
	default:
		return 2000
	}
}

func claimRadius(p place) float64 {
	if reach, ok := placeReach[p.ID]; ok && reach > 0 {
		return reach
	}
	return claimRadiusBase(p)
}

func (s *server) listMarks(w http.ResponseWriter, r *http.Request, u user) {
	loadPlaces()
	var lat, lng float64
	if err := s.db.QueryRow(`SELECT lat, lng FROM presence WHERE user_id = ?`, u.ID).Scan(&lat, &lng); err != nil {
		writeJSON(w, 200, []markView{})
		return
	}
	owned := s.markOwners()
	type ranked struct {
		view markView
		raw  int
	}
	found := []ranked{}
	for _, item := range places {
		meters := int(haversine(lat, lng, item.Lat, item.Lng))
		if meters > 25000 {
			continue
		}
		clubID := owned[item.ID]
		clubName := ""
		if club, ok := clubByID(clubID); ok {
			clubName = club.Name
		}
		found = append(found, ranked{raw: meters, view: markView{
			ID: item.ID, Name: item.Name, Kind: item.Kind, Lat: item.Lat, Lng: item.Lng,
			ClubID: clubID, Club: clubName, Meters: roundMeters(meters),
			Mine: clubID == u.ClubID, CanTake: float64(meters) <= claimRadius(item) && clubID != u.ClubID,
		}})
	}
	sort.Slice(found, func(i, j int) bool {
		hereI := float64(found[i].raw) <= claimRadius(placeByID[found[i].view.ID])
		hereJ := float64(found[j].raw) <= claimRadius(placeByID[found[j].view.ID])
		if hereI != hereJ {
			return hereI
		}
		return found[i].raw < found[j].raw
	})
	if len(found) > 30 {
		found = found[:30]
	}
	out := make([]markView, 0, len(found))
	for _, item := range found {
		out = append(out, item.view)
	}
	writeJSON(w, 200, out)
}

func (s *server) claimMark(w http.ResponseWriter, r *http.Request, u user) {
	loadPlaces()
	id := r.PathValue("id")
	item, ok := placeByID[id]
	if !ok {
		writeErr(w, 404, "Nie ma takiej miejscowości")
		return
	}
	var lat, lng float64
	if err := s.db.QueryRow(`SELECT lat, lng FROM presence WHERE user_id = ?`, u.ID).Scan(&lat, &lng); err != nil {
		writeErr(w, 400, "Najpierw włącz pozycję")
		return
	}
	here, ok := regionAt(lat, lng)
	if !ok || here.ID != id {
		writeErr(w, 400, "Musisz być w tym rejonie, żeby zająć teren")
		return
	}
	var meters float64
	day := time.Now().Format("2006-01-02")
	_ = s.db.QueryRow(`SELECT meters FROM region_walks WHERE user_id = ? AND spot_id = ? AND day = ?`, u.ID, id, day).Scan(&meters)
	if meters < walkNeed(item) {
		writeErr(w, 400, "Najpierw przejdź ten rejon")
		return
	}
	if msg := s.claimTerritory(u, item); msg != "" {
		code := 409
		if msg == "Nie udało się zająć terenu" {
			code = 500
		}
		writeErr(w, code, msg)
		return
	}
	writeJSON(w, 200, s.loadUser(u.ID))
}

func (s *server) expansion(w http.ResponseWriter, r *http.Request, u user) {
	loadPlaces()
	type held struct {
		ID    string  `json:"id"`
		Name  string  `json:"name"`
		Kind  string  `json:"kind"`
		Lat   float64 `json:"lat"`
		Lng   float64 `json:"lng"`
		Club  string  `json:"club"`
		ClubID string `json:"clubId"`
		Color string  `json:"color"`
	}
	type clubHeld struct {
		ClubID string `json:"clubId"`
		Club   string `json:"club"`
		Color  string `json:"color"`
		Places int    `json:"places"`
		Cities int    `json:"cities"`
		Claims int    `json:"claims"`
	}
	scores := map[string]*clubHeld{}
	for _, club := range clubs {
		scores[club.ID] = &clubHeld{ClubID: club.ID, Club: club.Name, Color: club.Color}
	}
	claimRows, err := s.db.Query(`SELECT spot_id, COUNT(*) FROM mark_claims GROUP BY spot_id`)
	claims := map[string]int{}
	if err == nil {
		for claimRows.Next() {
			var id string
			var n int
			if claimRows.Scan(&id, &n) == nil {
				claims[id] = n
			}
		}
		claimRows.Close()
	}
	heldPlaces := []held{}
	rows, err := s.db.Query(`SELECT spot_id, club_id FROM marks`)
	if err != nil {
		writeErr(w, 500, "Nie udało się odczytać ekspansji")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id, clubID string
		if rows.Scan(&id, &clubID) != nil {
			continue
		}
		item, ok := placeByID[id]
		club, clubOK := clubByID(clubID)
		if !ok || !clubOK {
			continue
		}
		heldPlaces = append(heldPlaces, held{
			ID: id, Name: item.Name, Kind: item.Kind, Lat: item.Lat, Lng: item.Lng,
			Club: club.Name, ClubID: club.ID, Color: club.Color,
		})
		score := scores[clubID]
		score.Places++
		score.Claims += claims[id]
		if item.Kind == "miasto" {
			score.Cities++
		}
	}
	table := make([]clubHeld, 0, len(scores))
	for _, score := range scores {
		table = append(table, *score)
	}
	sort.Slice(table, func(i, j int) bool {
		if table[i].Places == table[j].Places {
			return table[i].Claims > table[j].Claims
		}
		return table[i].Places > table[j].Places
	})
	writeJSON(w, 200, map[string]any{
		"placesTotal": len(places),
		"held":        heldPlaces,
		"clubs":       table,
		"mine":        u.Club,
	})
}

func (s *server) markOwners() map[string]string {
	out := map[string]string{}
	rows, err := s.db.Query(`SELECT spot_id, club_id FROM marks`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id, club string
		if rows.Scan(&id, &club) == nil {
			out[id] = club
		}
	}
	return out
}
