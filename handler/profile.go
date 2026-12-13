package handler

import (
	"html/template"
	"net/http"
)

type ProfileData struct {
	Username     string
	Initials     string
	MemberSince  string
	Rank         int
	TotalKg      float64
	SessionCount int
}

func ProfilePageHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/base.html", "templates/profile.html", "templates/bottom_nav.html", "templates/icons.html")
	if err != nil {
		http.Error(w, "gagal load template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// TODO: load from database
	data := ProfileData{
		Username:     "Layen",
		Initials:     "L",
		MemberSince:  "Okt 2023",
		Rank:         12,
		TotalKg:      45.8,
		SessionCount: 12,
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, "gagal render: "+err.Error(), http.StatusInternalServerError)
	}
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: clear session cookie once real auth exists
	w.Header().Set("HX-Redirect", "/login")
	w.WriteHeader(http.StatusOK)
}
