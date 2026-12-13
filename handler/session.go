package handler

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type MockSession struct {
	ID       int
	Location string
	Date     string
	WeightKg float64
	Sorted   bool
}

var mockSessions = map[int]*MockSession{
	1: {ID: 1, Location: "Sungai Ciliwung, Depok", Date: "28 Sep 2023", WeightKg: 7.8, Sorted: true},
	2: {ID: 2, Location: "Jakarta Selatan", Date: "05 Okt 2023", WeightKg: 4.2, Sorted: false},
	3: {ID: 3, Location: "Depok, Jawa Barat", Date: "12 Okt 2023", WeightKg: 9.5, Sorted: true},
}

type SessionStep1Data struct {
	Step int
}

type SessionStep2Data struct {
	Step    int
	Session *MockSession
}

func SessionStep1Handler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/base.html", "templates/session1.html", "templates/bottom_nav.html", "templates/icons.html")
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
	// Validation for step 1 -> step 2
	lokasi := r.FormValue("lokasi")
	var totalWeight float64
	for i := 1; ; i++ {
		val := r.FormValue(fmt.Sprintf("weight_%d", i))
		if val == "" {
			break
		}
		w_float, _ := strconv.ParseFloat(val, 64)
		totalWeight += w_float
	}

	if lokasi == "" {
		w.Header().Set("HX-Retarget", "#session-error")
		w.Header().Set("HX-Reswap", "innerHTML")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Lokasi wajib diisi"))
		return
	}
	if totalWeight <= 0 {
		w.Header().Set("HX-Retarget", "#session-error")
		w.Header().Set("HX-Reswap", "innerHTML")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Isi berat minimal satu karung"))
		return
	}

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

func SessionSaveLaterHandler(w http.ResponseWriter, r *http.Request) {
	lokasi := r.FormValue("lokasi")
	var totalWeight float64
	for i := 1; ; i++ {
		val := r.FormValue(fmt.Sprintf("weight_%d", i))
		if val == "" {
			break
		}
		w_float, _ := strconv.ParseFloat(val, 64)
		totalWeight += w_float
	}

	if lokasi == "" {
		w.Header().Set("HX-Retarget", "#session-error")
		w.Header().Set("HX-Reswap", "innerHTML")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Lokasi wajib diisi"))
		return
	}
	if totalWeight <= 0 {
		w.Header().Set("HX-Retarget", "#session-error")
		w.Header().Set("HX-Reswap", "innerHTML")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Isi berat minimal satu karung"))
		return
	}

	// TODO: persist session with status=unsorted
	w.Header().Set("HX-Redirect", "/dashboard")
	w.WriteHeader(http.StatusOK)
}

func SessionSortHandler(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	session, ok := mockSessions[id]
	if !ok {
		http.NotFound(w, r)
		return
	}

	if session.Sorted {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	tmpl, err := template.ParseFiles("templates/session2.html")
	if err != nil {
		http.Error(w, "gagal load template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := SessionStep2Data{
		Step:    2,
		Session: session,
	}
	if err := tmpl.ExecuteTemplate(w, "session2_content", data); err != nil {
		http.Error(w, "gagal render: "+err.Error(), http.StatusInternalServerError)
	}
}

func SessionSaveHandler(w http.ResponseWriter, r *http.Request) {
	// Validate: at least one category weight must be greater than 0
	categories := []string{"hvp", "lvp", "organik", "residu", "b3"}
	var totalSortedWeight float64
	for _, cat := range categories {
		val := r.FormValue(cat)
		w_float, _ := strconv.ParseFloat(val, 64)
		totalSortedWeight += w_float
	}

	if totalSortedWeight <= 0 {
		w.Header().Set("HX-Retarget", "#sort-error")
		w.Header().Set("HX-Reswap", "innerHTML")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Isi berat minimal satu kategori"))
		return
	}

	// Mock saving logic
	w.Header().Set("HX-Redirect", "/dashboard")
	w.WriteHeader(http.StatusOK)
}
