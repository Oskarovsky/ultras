package main

type Club struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	City    string  `json:"city"`
	Stadium string  `json:"stadium"`
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	Color   string  `json:"color"`
}

type Match struct {
	ID       string `json:"id"`
	Round    int    `json:"round"`
	Kickoff  string `json:"kickoff"`
	HomeID   string `json:"homeId"`
	AwayID   string `json:"awayId"`
	Home     string `json:"home"`
	Away     string `json:"away"`
	City     string `json:"city"`
	Stadium  string `json:"stadium"`
	Lat      float64 `json:"lat"`
	Lng      float64 `json:"lng"`
}

var clubs = []Club{
	{"cracovia", "Cracovia", "Kraków", "Stadion im. Józefa Piłsudskiego", 50.05778, 19.92028, "#d0122d"},
	{"gks", "GKS Katowice", "Katowice", "Arena Katowice", 50.25167, 18.97444, "#f5c518"},
	{"gornik", "Górnik Zabrze", "Zabrze", "Stadion im. Ernesta Pohla", 50.29639, 18.76806, "#0b5cab"},
	{"jagiellonia", "Jagiellonia Białystok", "Białystok", "Chorten Arena", 53.10639, 23.14806, "#f2c200"},
	{"korona", "Korona Kielce", "Kielce", "Exbud Arena", 50.86149, 20.62479, "#f0c400"},
	{"lech", "Lech Poznań", "Poznań", "Enea Stadion", 52.39722, 16.85806, "#0057b8"},
	{"legia", "Legia Warszawa", "Warszawa", "Stadion Wojska Polskiego", 52.22056, 21.04083, "#0b6b3a"},
	{"motor", "Motor Lublin", "Lublin", "Arena Lublin", 51.23241, 22.55744, "#f2c200"},
	{"piast", "Piast Gliwice", "Gliwice", "Stadion im. Piotra Wieczorka", 50.30658, 18.69587, "#d0122d"},
	{"pogon", "Pogoń Szczecin", "Szczecin", "Stadion im. Floriana Krygiera", 53.43639, 14.51778, "#0b2a6b"},
	{"radomiak", "Radomiak Radom", "Radom", "Stadion im. Braci Czachorów", 51.40910, 21.17150, "#0b7a3b"},
	{"rakow", "Raków Częstochowa", "Częstochowa", "Stadion Miejski Raków", 50.77667, 19.15917, "#d0122d"},
	{"slask", "Śląsk Wrocław", "Wrocław", "Tarczyński Arena", 51.14114, 16.94381, "#0b7a3b"},
	{"widzew", "Widzew Łódź", "Łódź", "Stadion Widzewa", 51.76508, 19.51189, "#d0122d"},
	{"wieczysta", "Wieczysta Kraków", "Kraków", "Synerise Arena", 50.06361, 19.91194, "#f2c200"},
	{"wisla", "Wisła Kraków", "Kraków", "Synerise Arena", 50.06361, 19.91194, "#d0122d"},
	{"wisla-plock", "Wisła Płock", "Płock", "Orlen Stadion im. Kazimierza Górskiego", 52.56200, 19.68420, "#0b5cab"},
	{"zaglebie", "Zagłębie Lubin", "Lubin", "KGHM Zagłębie Arena", 51.41333, 16.19750, "#f28c00"},
}

// Terminarz 19. kolejki 2026/27, ekstraklasa.org, godziny czasu polskiego.
var fixtures = [][4]string{
	{"2027-01-29T18:00:00+01:00", "radomiak", "gks", "19"},
	{"2027-01-29T20:30:00+01:00", "wisla", "piast", "19"},
	{"2027-01-30T14:45:00+01:00", "gornik", "korona", "19"},
	{"2027-01-30T17:30:00+01:00", "pogon", "cracovia", "19"},
	{"2027-01-30T20:15:00+01:00", "zaglebie", "legia", "19"},
	{"2027-01-31T12:15:00+01:00", "rakow", "slask", "19"},
	{"2027-01-31T14:45:00+01:00", "widzew", "wisla-plock", "19"},
	{"2027-01-31T17:30:00+01:00", "lech", "wieczysta", "19"},
	{"2027-02-01T19:00:00+01:00", "jagiellonia", "motor", "19"},
}

func clubByID(id string) (Club, bool) {
	for _, c := range clubs {
		if c.ID == id {
			return c, true
		}
	}
	return Club{}, false
}

func matches() []Match {
	out := make([]Match, 0, len(fixtures))
	for i, f := range fixtures {
		home, _ := clubByID(f[1])
		away, _ := clubByID(f[2])
		out = append(out, Match{
			ID:      "r19-" + itoa(i+1),
			Round:   19,
			Kickoff: f[0],
			HomeID:  home.ID,
			AwayID:  away.ID,
			Home:    home.Name,
			Away:    away.Name,
			City:    home.City,
			Stadium: home.Stadium,
			Lat:     home.Lat,
			Lng:     home.Lng,
		})
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
