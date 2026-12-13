package handler

import (
	"html/template"
	"net/http"
)

type DashboardData struct {
	Name             string
	TotalKg          float64
	SessionCount     int
	UnsortedCount    int
	UnsortedKg       float64
	OldestUnsortedID int
	LVP              float64
	HVP              float64
	B3               float64
	Organic          float64
	Residue          float64
	Sessions         []Session
}

type Session struct {
	ID       int
	Location string
	Date     string
	WeightKg float64
	Sorted   bool
}

func DashboardPageHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/base.html", "templates/dashboard.html", "templates/bottom_nav.html", "templates/icons.html")
	if err != nil {
		http.Error(w, "gagal load template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := DashboardData{
		Name:             "Layen",
		TotalKg:          45.8,
		SessionCount:     12,
		UnsortedCount:    2,
		UnsortedKg:       7.3,
		OldestUnsortedID: 2,
		LVP:              10,
		HVP:              12,
		B3:               0,
		Organic:          20,
		Residue:          3.8,

		Sessions: []Session{
			{ID: 3, Location: "Depok, Jawa Barat", Date: "12 Okt 2023", WeightKg: 9.5, Sorted: true},
			{ID: 2, Location: "Jakarta Selatan", Date: "05 Okt 2023", WeightKg: 4.2, Sorted: false},
			{ID: 1, Location: "Sungai Ciliwung, Depok", Date: "28 Sep 2023", WeightKg: 7.8, Sorted: true},
		},
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, "gagal render: "+err.Error(), http.StatusInternalServerError)
	}
}
