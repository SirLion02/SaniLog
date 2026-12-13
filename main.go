package main

import (
	"log"
	"net/http"
	"sanilog/handler"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()

	fileServer := http.FileServer(http.Dir("static"))
	r.Handle("/static/*", http.StripPrefix("/static/", staticCacheMiddleware(fileServer)))

	r.Get("/login", handler.LoginPageHandler)
	r.Post("/login-submit", handler.LoginSubmitHandler)
	r.Get("/register", handler.RegisterPageHandler)
	r.Post("/register-submit", handler.RegisterSubmitHandler)
	r.Get("/dashboard", handler.DashboardPageHandler)
	r.Get("/leaderboard", handler.LeaderboardPageHandler)
	r.Get("/profile", handler.ProfilePageHandler)
	r.Post("/logout", handler.LogoutHandler)
	r.Get("/session/step-1", handler.SessionStep1Handler)
	r.Post("/session/step-2", handler.SessionStep2Handler)
	r.Get("/session/{id}/sort", handler.SessionSortHandler)
	r.Post("/session/save-later", handler.SessionSaveLaterHandler)
	r.Post("/session/save", handler.SessionSaveHandler)

	log.Println("Server jalan di :3000")
	http.ListenAndServe(":3000", r)
}

func staticCacheMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		h.ServeHTTP(w, r)
	})
}
