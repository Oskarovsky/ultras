package main

import (
	"net/http"
	"sort"
)

type clubScore struct {
	ClubID   string `json:"clubId"`
	Club     string `json:"club"`
	City     string `json:"city"`
	Fans     int    `json:"fans"`
	Prestige int    `json:"prestige"`
	Trips    int    `json:"trips"`
	Checkins int    `json:"checkins"`
}

type matchRivalry struct {
	MatchID      string `json:"matchId"`
	Home         string `json:"home"`
	Away         string `json:"away"`
	HomeFans     int    `json:"homeFans"`
	AwayFans     int    `json:"awayFans"`
	HomePrestige int    `json:"homePrestige"`
	AwayPrestige int    `json:"awayPrestige"`
	Leader       string `json:"leader"`
}

func (s *server) rivalry(w http.ResponseWriter, r *http.Request, u user) {
	scores := map[string]*clubScore{}
	for _, club := range clubs {
		scores[club.ID] = &clubScore{ClubID: club.ID, Club: club.Name, City: club.City}
	}
	rows, err := s.db.Query(`SELECT id, club_id, respect, scarf, shirt FROM users`)
	if err != nil {
		writeErr(w, 500, "Nie udało się policzyć rywalizacji")
		return
	}
	prestigeOf := map[int64]int{}
	clubOf := map[int64]string{}
	for rows.Next() {
		var id int64
		var clubID, scarf, shirt string
		var respect int
		if err := rows.Scan(&id, &clubID, &respect, &scarf, &shirt); err != nil {
			continue
		}
		prestige := respect + itemPrestige(scarf) + itemPrestige(shirt)
		prestigeOf[id] = prestige
		clubOf[id] = clubID
		if score := scores[clubID]; score != nil {
			score.Fans++
			score.Prestige += prestige
		}
	}
	rows.Close()

	tripRows, err := s.db.Query(`SELECT user_id FROM trips`)
	if err == nil {
		for tripRows.Next() {
			var id int64
			if tripRows.Scan(&id) == nil {
				if score := scores[clubOf[id]]; score != nil {
					score.Trips++
				}
			}
		}
		tripRows.Close()
	}
	checkRows, err := s.db.Query(`SELECT user_id FROM checkins`)
	if err == nil {
		for checkRows.Next() {
			var id int64
			if checkRows.Scan(&id) == nil {
				if score := scores[clubOf[id]]; score != nil {
					score.Checkins++
				}
			}
		}
		checkRows.Close()
	}

	table := make([]clubScore, 0, len(scores))
	for _, score := range scores {
		table = append(table, *score)
	}
	sort.Slice(table, func(i, j int) bool {
		if table[i].Prestige == table[j].Prestige {
			return table[i].Trips > table[j].Trips
		}
		return table[i].Prestige > table[j].Prestige
	})

	matchRows := []matchRivalry{}
	for _, match := range matches() {
		item := matchRivalry{MatchID: match.ID, Home: match.Home, Away: match.Away}
		fans, err := s.db.Query(`SELECT user_id FROM trips WHERE match_id = ?`, match.ID)
		if err != nil {
			continue
		}
		for fans.Next() {
			var id int64
			if fans.Scan(&id) != nil {
				continue
			}
			switch clubOf[id] {
			case match.HomeID:
				item.HomeFans++
				item.HomePrestige += prestigeOf[id]
			case match.AwayID:
				item.AwayFans++
				item.AwayPrestige += prestigeOf[id]
			}
		}
		fans.Close()
		switch {
		case item.HomePrestige > item.AwayPrestige:
			item.Leader = match.Home
		case item.AwayPrestige > item.HomePrestige:
			item.Leader = match.Away
		default:
			item.Leader = "remis"
		}
		matchRows = append(matchRows, item)
	}

	writeJSON(w, 200, map[string]any{
		"clubs":   table,
		"matches": matchRows,
		"mine":    u.Club,
	})
}
