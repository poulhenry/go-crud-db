package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/poulhenry/go-crud-memory/internal/models"
	"github.com/poulhenry/go-crud-memory/internal/store"
)

type Response struct {
	Data  interface{} `json:"data"`
	Error string      `json:"error,omitempty"`
}

func FindAll(database *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users := store.FindAllUsers(database)

		sendJSON(w, Response{Data: users}, http.StatusOK)
	}
}

func FindByID(database *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := uuid.Parse(idStr)

		if err != nil {
			sendJSON(w, Response{Error: "invalid user id"}, http.StatusInternalServerError)
			return
		}

		user, exists := store.FindUserByID(database, id)

		if !exists {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		sendJSON(w, Response{Data: user}, http.StatusOK)
	}
}

func AddUser(database *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var user models.User

		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			sendJSON(w, Response{Error: "invalid request body"}, http.StatusBadRequest)
			return
		}

		user.ID = uuid.New()
		if err := store.AddUser(database, &user); err != nil {
			log.Println("error inserting user:", err)
			sendJSON(w, Response{Error: "User not inserted"}, http.StatusBadGateway)
			return
		}

		sendJSON(w, Response{Data: user}, http.StatusCreated)
	}
}

func UpdateUser(database *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := uuid.Parse(idStr)

		if err != nil {
			sendJSON(w, Response{Error: "invalid user id"}, http.StatusInternalServerError)
			return
		}

		var user models.User

		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			sendJSON(w, Response{Error: "invalid request body"}, http.StatusBadRequest)
			return
		}

		user.ID = id
		updated := store.UpdateUser(database, user)

		if !updated {
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		sendJSON(w, Response{Data: user}, http.StatusOK)
	}
}

func DeleteUser(database *sqlx.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := uuid.Parse(idStr)

		if err != nil {
			sendJSON(w, Response{Error: "invalid user id"}, http.StatusInternalServerError)
			return
		}

		if err := store.DeleteUser(database, id); err != nil {
			log.Println("error deleting user:", err)
			sendJSON(w, Response{Error: "user not found"}, http.StatusNotFound)
			return
		}

		sendJSON(w, Response{Data: "user deleted"}, http.StatusOK)
	}
}

func sendJSON(w http.ResponseWriter, resp Response, statusCode int) {
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("failed to send json response:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
