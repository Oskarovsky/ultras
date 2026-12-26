package main

import (
	"net/http"
)

type Item struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Slot     string `json:"slot"`
	Price    int    `json:"price"`
	Prestige int    `json:"prestige"`
}

type Shop struct {
	ID     string  `json:"id"`
	ClubID string  `json:"clubId"`
	Name   string  `json:"name"`
	City   string  `json:"city"`
	Lat    float64 `json:"lat"`
	Lng    float64 `json:"lng"`
}

var items = []Item{
	{"scarf-basic", "Szalik klubowy", "scarf", 25, 10},
	{"scarf-away", "Szalik wyjazdowy", "scarf", 60, 30},
	{"shirt-match", "Koszulka meczowa", "shirt", 90, 45},
	{"shirt-limited", "Koszulka limitowana", "shirt", 160, 80},
}

func itemByID(id string) (Item, bool) {
	for _, item := range items {
		if item.ID == id {
			return item, true
		}
	}
	return Item{}, false
}

func itemPrestige(id string) int {
	item, ok := itemByID(id)
	if !ok {
		return 0
	}
	return item.Prestige
}

func shops() []Shop {
	out := make([]Shop, 0, len(clubs))
	for _, club := range clubs {
		out = append(out, Shop{
			ID:     "shop-" + club.ID,
			ClubID: club.ID,
			Name:   "Sklep " + club.Name,
			City:   club.City,
			Lat:    club.Lat,
			Lng:    club.Lng,
		})
	}
	return out
}

func shopByID(id string) (Shop, bool) {
	for _, shop := range shops() {
		if shop.ID == id {
			return shop, true
		}
	}
	return Shop{}, false
}

func (s *server) listItems(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, items)
}

func (s *server) listShops(w http.ResponseWriter, r *http.Request, u user) {
	writeJSON(w, 200, shops())
}

func (s *server) bag(w http.ResponseWriter, r *http.Request, u user) {
	rows, err := s.db.Query(`SELECT item_id FROM bag WHERE user_id = ?`, u.ID)
	if err != nil {
		writeErr(w, 500, "Nie udało się odczytać barw")
		return
	}
	defer rows.Close()
	out := []Item{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			continue
		}
		if item, ok := itemByID(id); ok {
			out = append(out, item)
		}
	}
	writeJSON(w, 200, out)
}

func (s *server) buy(w http.ResponseWriter, r *http.Request, u user) {
	shop, ok := shopByID(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "Nie ma takiego sklepu")
		return
	}
	var in struct {
		ItemID string `json:"itemId"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Zły zapis")
		return
	}
	item, ok := itemByID(in.ItemID)
	if !ok {
		writeErr(w, 404, "Nie ma takiego towaru")
		return
	}
	var lat, lng float64
	if err := s.db.QueryRow(`SELECT lat, lng FROM presence WHERE user_id = ?`, u.ID).Scan(&lat, &lng); err != nil {
		writeErr(w, 400, "Najpierw podejdź do sklepu z włączoną pozycją")
		return
	}
	if haversine(lat, lng, shop.Lat, shop.Lng) > 500 {
		writeErr(w, 400, "Jesteś za daleko od tego sklepu")
		return
	}
	if u.Coins < item.Price {
		writeErr(w, 400, "Za mało kasy")
		return
	}
	var owned int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM bag WHERE user_id = ? AND item_id = ?`, u.ID, item.ID).Scan(&owned)
	if owned > 0 {
		writeErr(w, 409, "Te barwy już masz")
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		writeErr(w, 500, "Nie udało się kupić")
		return
	}
	if _, err := tx.Exec(`UPDATE users SET coins = coins - ? WHERE id = ? AND coins >= ?`, item.Price, u.ID, item.Price); err != nil {
		_ = tx.Rollback()
		writeErr(w, 500, "Nie udało się kupić")
		return
	}
	if _, err := tx.Exec(`INSERT INTO bag(user_id, item_id) VALUES(?,?)`, u.ID, item.ID); err != nil {
		_ = tx.Rollback()
		writeErr(w, 500, "Nie udało się kupić")
		return
	}
	if err := tx.Commit(); err != nil {
		writeErr(w, 500, "Nie udało się kupić")
		return
	}
	writeJSON(w, 200, s.loadUser(u.ID))
}

func (s *server) wear(w http.ResponseWriter, r *http.Request, u user) {
	var in struct {
		ItemID string `json:"itemId"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "Zły zapis")
		return
	}
	item, ok := itemByID(in.ItemID)
	if !ok {
		writeErr(w, 404, "Nie ma takiego towaru")
		return
	}
	var owned int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM bag WHERE user_id = ? AND item_id = ?`, u.ID, item.ID).Scan(&owned)
	if owned == 0 {
		writeErr(w, 403, "Najpierw kup te barwy")
		return
	}
	col := "scarf"
	if item.Slot == "shirt" {
		col = "shirt"
	}
	if _, err := s.db.Exec(`UPDATE users SET `+col+` = ? WHERE id = ?`, item.ID, u.ID); err != nil {
		writeErr(w, 500, "Nie udało się założyć barw")
		return
	}
	writeJSON(w, 200, s.loadUser(u.ID))
}
