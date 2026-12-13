package handler

import (
	"html/template"
	"net/http"
)

type LeaderboardEntry struct {
	Rank     int
	Name     string
	Initials string
	Sessions int
	Kg       float64
	IsMe     bool
}

type LeaderboardData struct {
	Top      []LeaderboardEntry
	Me       LeaderboardEntry
	MeInTop  bool
}

func LeaderboardPageHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/base.html", "templates/leaderboard.html", "templates/bottom_nav.html", "templates/icons.html")
	if err != nil {
		http.Error(w, "gagal load template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := LeaderboardData{
		Top: []LeaderboardEntry{
			{Rank: 1, Name: "Rani Astuti", Initials: "RA", Sessions: 18, Kg: 62.4, IsMe: false},
			{Rank: 2, Name: "Budi Santoso", Initials: "BS", Sessions: 15, Kg: 54.1, IsMe: false},
			{Rank: 3, Name: "Dewi Putri", Initials: "DP", Sessions: 14, Kg: 49.7, IsMe: false},
			{Rank: 4, Name: "Agus Firmansyah", Initials: "AF", Sessions: 11, Kg: 41.2, IsMe: false},
			{Rank: 5, Name: "Siti Nuraini", Initials: "SN", Sessions: 10, Kg: 38.9, IsMe: false},
		},
		Me: LeaderboardEntry{
			Rank:     12,
			Name:     "Layen (Kamu)",
			Initials: "L",
			Sessions: 12,
			Kg:       45.8,
			IsMe:     true,
		},
		MeInTop: false,
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, "gagal render: "+err.Error(), http.StatusInternalServerError)
	}
}
