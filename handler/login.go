package handler

import (
	"html/template"
	"net/http"
	"net/mail"
	"strings"
)

func LoginPageHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/base.html", "templates/login.html")
	if err != nil {
		http.Error(w, "gagal load template: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "base.html", nil); err != nil {
		http.Error(w, "gagal render: "+err.Error(), http.StatusInternalServerError)
	}
}

func LoginSubmitHandler(w http.ResponseWriter, r *http.Request) {
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	ok, errMsg := ValidateLogin(email, password)
	if !ok {
		w.Write([]byte(`<p class="text-red-500 text-sm">` + errMsg + `</p>`))
		return
	}

	w.Header().Set("HX-Redirect", "/dashboard")
	w.WriteHeader(http.StatusOK)
}

func ValidateLogin(email, password string) (bool, string) {
	if email == "" || password == "" {
		return false, "Email dan kata sandi wajib diisi"
	}
	if !isValidEmail(email) {
		return false, "Format email tidak valid"
	}
	// TODO: replace with database lookup + password hash check
	if email == "admin@sanilog.id" && password == "admin123" {
		return true, ""
	}
	return false, "Email atau kata sandi salah"
}

func isValidEmail(email string) bool {
	a, err := mail.ParseAddress(email)
	return err == nil && a.Address == email && len(email) <= 100
}
