package main

import (
	"net/http"
	"sort"
	"time"
)

type clubCount struct {
	ClubID string `json:"clubId"`
	Club   string `json:"club"`
	Count  int    `json:"count"`
}

type regionView struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Kind       string      `json:"kind"`
	ClubID     string      `json:"clubId"`
	Club       string      `json:"club"`
	GroupName  string      `json:"groupName"`
	WalkMeters int         `json:"walkMeters"`
	WalkNeed   int         `json:"walkNeed"`
	Mine       bool        `json:"mine"`
	Fans       []clubCount `json:"fans"`
	Leader     string      `json:"leader"`
	Lead       int         `json:"lead"`
	Notice     string      `json:"notice"`
}

func walkNeed(p place) float64 {
	switch {
	case p.Pop >= 100000:
		return 500
	case p.Pop >= 20000:
		return 300
	default:
		return 180
	}
}

func regionRadius(p place) float64 {
	if p.Pop >= 50000 {
		return claimRadius(p)
	}
	if p.Pop >= 20000 {
		return 1800
	}
	return 900
}

func regionAt(lat, lng float64) (place, bool) {
	loadPlaces()
	var best place
	found := false
	bestDist := 0.0
	bestCity := false
	for _, item := range places {
		dist := haversine(lat, lng, item.Lat, item.Lng)
		if dist > regionRadius(item) {
			continue
		}
		city := item.Pop >= 50000
		if !found || (bestCity && !city) || (city == bestCity && dist < bestDist) {
			best = item
			bestDist = dist
			bestCity = city
			found = true
		}
	}
	return best, found
}

func (s *server) currentRegion(w http.ResponseWriter, r *http.Request, u user) {
	var lat, lng float64
	if err := s.db.QueryRow(`SELECT lat, lng FROM presence WHERE user_id = ?`, u.ID).Scan(&lat, &lng); err != nil {
		writeJSON(w, 200, nil)
		return
	}
	writeJSON(w, 200, s.regionStatus(u, lat, lng, false))
}

func (s *server) noteWalk(u user, lat, lng float64) (*regionView, bool) {
	item, ok := regionAt(lat, lng)
	if !ok {
		return nil, false
	}
	day := time.Now().Format("2006-01-02")
	var meters, lastLat, lastLng float64
	err := s.db.QueryRow(`SELECT meters, last_lat, last_lng FROM region_walks WHERE user_id = ? AND spot_id = ? AND day = ?`, u.ID, item.ID, day).Scan(&meters, &lastLat, &lastLng)
	entered := err != nil
	if err != nil {
		meters = 0
	} else {
		step := haversine(lastLat, lastLng, lat, lng)
		if step >= 8 && step <= 150 {
			meters += step
		}
	}
	_, _ = s.db.Exec(`INSERT INTO region_walks(user_id, spot_id, day, meters, last_lat, last_lng) VALUES(?,?,?,?,?,?)
		ON CONFLICT(user_id, spot_id, day) DO UPDATE SET meters=excluded.meters, last_lat=excluded.last_lat, last_lng=excluded.last_lng`,
		u.ID, item.ID, day, meters, lat, lng)

	claimed := false
	owner, _, _ := s.markHolder(item.ID)
	if meters >= walkNeed(item) && owner != u.ClubID {
		if s.claimTerritory(u, item) == "" {
			claimed = true
		}
	}
	view := s.regionStatus(u, lat, lng, entered)
	if claimed && view != nil {
		view.Notice = "Teren " + item.Name + " zajmuje teraz " + u.Club + "."
	}
	return view, claimed
}

func (s *server) regionStatus(u user, lat, lng float64, entered bool) *regionView {
	item, ok := regionAt(lat, lng)
	if !ok {
		return nil
	}
	day := time.Now().Format("2006-01-02")
	var meters float64
	_ = s.db.QueryRow(`SELECT meters FROM region_walks WHERE user_id = ? AND spot_id = ? AND day = ?`, u.ID, item.ID, day).Scan(&meters)
	clubID, clubName, groupName := s.markHolder(item.ID)
	fans := s.regionFans(item)
	leader, lead := fanLead(fans)
	notice := ""
	if entered && clubID != u.ClubID {
		notice = "Tu można zająć teren: " + item.Name + ". Przejdź ten rejon."
	}
	return &regionView{
		ID: item.ID, Name: item.Name, Kind: item.Kind,
		ClubID: clubID, Club: clubName, GroupName: groupName,
		WalkMeters: int(meters), WalkNeed: int(walkNeed(item)),
		Mine: clubID == u.ClubID, Fans: fans, Leader: leader, Lead: lead, Notice: notice,
	}
}

func (s *server) markHolder(id string) (string, string, string) {
	var clubID, groupName string
	_ = s.db.QueryRow(`SELECT club_id, COALESCE(group_name, '') FROM marks WHERE spot_id = ?`, id).Scan(&clubID, &groupName)
	clubName := ""
	if club, ok := clubByID(clubID); ok {
		clubName = club.Name
	}
	return clubID, clubName, groupName
}

func (s *server) regionFans(item place) []clubCount {
	cut := time.Now().UTC().Add(-3 * time.Minute).Format(time.RFC3339)
	rows, err := s.db.Query(`
SELECT u.club_id, p.lat, p.lng
FROM presence p JOIN users u ON u.id = p.user_id
WHERE p.seen >= ?`, cut)
	if err != nil {
		return []clubCount{}
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var clubID string
		var lat, lng float64
		if rows.Scan(&clubID, &lat, &lng) != nil {
			continue
		}
		here, ok := regionAt(lat, lng)
		if ok && here.ID == item.ID {
			counts[clubID]++
		}
	}
	out := make([]clubCount, 0, len(counts))
	for clubID, count := range counts {
		name := clubID
		if club, ok := clubByID(clubID); ok {
			name = club.Name
		}
		out = append(out, clubCount{ClubID: clubID, Club: name, Count: count})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count == out[j].Count {
			return out[i].Club < out[j].Club
		}
		return out[i].Count > out[j].Count
	})
	return out
}

func fanLead(fans []clubCount) (string, int) {
	if len(fans) == 0 {
		return "", 0
	}
	if len(fans) == 1 || fans[0].Count > fans[1].Count {
		lead := fans[0].Count
		if len(fans) > 1 {
			lead = fans[0].Count - fans[1].Count
		}
		return fans[0].Club, lead
	}
	return "remis", 0
}

func (s *server) claimTerritory(u user, item place) string {
	day := time.Now().Format("2006-01-02")
	var already int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM mark_claims WHERE user_id = ? AND spot_id = ? AND day = ?`, u.ID, item.ID, day).Scan(&already)
	if already > 0 {
		return "Dziś już zajmowałeś ten teren"
	}
	owner, _, _ := s.markHolder(item.ID)
	if owner == u.ClubID {
		return "Ten teren już należy do twojego klubu"
	}
	_, err := s.db.Exec(`INSERT INTO marks(spot_id, club_id, user_id, group_name, updated) VALUES(?,?,?,?,?)
		ON CONFLICT(spot_id) DO UPDATE SET club_id=excluded.club_id, user_id=excluded.user_id, group_name=excluded.group_name, updated=excluded.updated`,
		item.ID, u.ClubID, u.ID, u.GroupName, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return "Nie udało się zająć terenu"
	}
	_, _ = s.db.Exec(`INSERT INTO mark_claims(user_id, spot_id, day) VALUES(?,?,?)`, u.ID, item.ID, day)
	points := 8
	if owner != "" {
		points = 14
	}
	if item.Kind == "miasto" {
		points += 4
	}
	s.addRespect(u.ID, points)
	s.addCoins(u.ID, 4)
	return ""
}
