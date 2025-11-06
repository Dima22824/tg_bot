package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"regexp"

	"github.com/KDA2000/projectx/db"
	"github.com/KDA2000/projectx/generated/openapi"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	storage *db.Storage
}

func (s *Server) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.storage.GetUsers()
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)
}

func (s *Server) PostUsers(w http.ResponseWriter, r *http.Request) {
	var userCreate openapi.UserCreate
	if err := json.NewDecoder(r.Body).Decode(&userCreate); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	if userCreate.Phone != "" {
		if matched, _ := regexp.MatchString(`^\+?[0-9]{7,15}$`, userCreate.Phone); !matched {
			http.Error(w, "Invalid phone format", http.StatusBadRequest)
			return
		}
	}
	user, err := s.storage.CreateUser(userCreate)
	if err != nil {
		println("DB ERROR:", err.Error())
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (s *Server) PutUsersId(w http.ResponseWriter, r *http.Request, id int) {
	var UserUpdate openapi.UserUpdate
	if err := json.NewDecoder(r.Body).Decode(&UserUpdate); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
	}
	if *UserUpdate.Phone != "" {
		if matched, _ := regexp.MatchString(`^\+?[0-9]{7,15}$`, *UserUpdate.Phone); !matched {
			http.Error(w, "Invalid phone format", http.StatusBadRequest)
			return
		}
	}
	user, err := s.storage.UpdateUser(id, UserUpdate)
	if err != nil {
		http.Error(w, "Invalid server errror", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)

}

func (s *Server) DeleteUsersId(w http.ResponseWriter, r *http.Request, id int) {
	if err := s.storage.DeleteUser(id); err == sql.ErrNoRows {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Invalid server error", http.StatusInternalServerError)
	}

	w.WriteHeader(http.StatusNoContent)

}

func main() {
	storage, err := db.NewStorage("users.db")
	if err != nil {
		panic(err)
	}

	server := &Server{storage: storage}
	router := chi.NewRouter()

	router.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {

		spec, err := openapi.GetSwagger()
		if err != nil {
			http.Error(w, "Failed to get swagger spec", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(spec)
	})
	router.Handle("/docs/*", http.StripPrefix("/docs/", http.FileServer(http.Dir("public/swagger-ui"))))

	handler := openapi.HandlerFromMux(server, router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.ListenAndServe(":"+port, handler)

}
