package handler

import (
	"html/template"
	"net/http"
)

type SessionStep1Data struct {
	Step int
}

type SessionStep2Data struct {
	Step int
}

func SessionStep1Handler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/base.html", "templates/session1.html", "templates/bottom_nav.html")
	if err != nil {
		http.Error(w, "gagal load template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := SessionStep1Data{Step: 1}
	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, "gagal render: "+err.Error(), http.StatusInternalServerError)
	}
}

func SessionStep2Handler(w http.ResponseWriter, r *http.Request) {
	// We only return the partial content for the form container,
	// and use OOB for the badges.
	tmpl, err := template.ParseFiles("templates/session2.html")
	if err != nil {
		http.Error(w, "gagal load template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := SessionStep2Data{Step: 2}
	if err := tmpl.ExecuteTemplate(w, "session2_content", data); err != nil {
		http.Error(w, "gagal render: "+err.Error(), http.StatusInternalServerError)
	}
}

func SessionSaveHandler(w http.ResponseWriter, r *http.Request) {
	// Mock saving logic
	w.Header().Set("HX-Redirect", "/dashboard")
	w.WriteHeader(http.StatusOK)
}
