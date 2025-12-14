package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/poulhenry/go-crud-memory/internal/handlers"
	"github.com/poulhenry/go-crud-memory/internal/store"
)

func main() {
	r := chi.NewRouter()

	db := store.NewDB()

	r.Group(func(r chi.Router) {
		r.Use(jsonMiddleware)

		r.Get("/api/users", handlers.FindAll(db))
		r.Get("/api/users/{id}", handlers.FindByID(db))
		r.Post("/api/users", handlers.AddUser(db))
		r.Put("/api/users/{id}", handlers.UpdateUser(db))
		r.Delete("/api/users/{id}", handlers.DeleteUser(db))
	})

	if err := http.ListenAndServe(":8080", r); err != nil {
		panic(err)
	}
}

func jsonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}
