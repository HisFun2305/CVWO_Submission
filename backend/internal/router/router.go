package router

import (
	"encoding/json"
	"net/http"

	"github.com/BoFan_CVWO_Submission/backend/internal/auth"
	"github.com/BoFan_CVWO_Submission/backend/internal/login"
	"github.com/BoFan_CVWO_Submission/backend/internal/register"
	"github.com/BoFan_CVWO_Submission/backend/internal/makepost"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

type postData map[string][]string

var FRONTENDORIGINS = []string{"http://localhost:3000"}


func Setup() chi.Router {

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: FRONTENDORIGINS,
		AllowedMethods: []string{"GET", "POST", "DELETE"},
    	AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Get("/topics", func(w http.ResponseWriter, req *http.Request) {
		topics := postData{string("topics"): []string{"Anime", "Movies", "Books", "Homework"}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(topics)
	})

	r.Post("/register", register.RegisterUser)

	r.Post("/login", login.LoginUser)

	// Protected routes; involves database modification
	r.Group(func(r chi.Router){
		// Seek, verify and validate JWT tokens
		r.Use(auth.Verifier())

		// Handle valid / invalid tokens.
		r.Use(auth.Authenticator())

		r.Post("/post_form", makepost.MakePost)
	})

	return r
}
