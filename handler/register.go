package handler

import (
	"html/template"
	"net/http"
	"strings"
	"unicode/utf8"
)

func RegisterPageHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/base.html", "templates/register.html")
	if err != nil {
		http.Error(w, "gagal load template: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "base.html", nil); err != nil {
		http.Error(w, "gagal render: "+err.Error(), http.StatusInternalServerError)
	}
}

func RegisterSubmitHandler(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")
	confirm := r.FormValue("password_confirm")

	if errMsg := ValidateRegister(name, email, password, confirm); errMsg != "" {
		w.Write([]byte(`<p class="text-red-500 text-sm">` + errMsg + `</p>`))
		return
	}

	// TODO: hash the password (bcrypt) and insert the user into the database
	w.Header().Set("HX-Redirect", "/dashboard")
	w.WriteHeader(http.StatusOK)
}

func ValidateRegister(name, email, password, confirm string) string {
	if name == "" || email == "" || password == "" || confirm == "" {
		return "Semua kolom wajib diisi"
	}
	if n := utf8.RuneCountInString(name); n < 2 || n > 50 {
		return "Nama harus 2-50 karakter"
	}
	if !isValidEmail(email) {
		return "Format email tidak valid"
	}
	if len(password) < 8 {
		return "Kata sandi minimal 8 karakter"
	}
	if len(password) > 72 {
		return "Kata sandi maksimal 72 karakter"
	}
	if password != confirm {
		return "Konfirmasi kata sandi tidak sama"
	}
	return ""
}
