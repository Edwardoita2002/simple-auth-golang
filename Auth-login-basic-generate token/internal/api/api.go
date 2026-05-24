package api

import (
	"auth-go/internal/services"
	"log"
	"net/http"

	"auth-go/internal/store"
)

type APIServer struct {
	addr   string
	store  store.Storage
	mailer *services.EmailService
}

func NewAPIServer(addr string, store store.Storage, mailer *services.EmailService) *APIServer {
	return &APIServer{
		addr:   addr,
		store:  store,
		mailer: mailer,
	}
}

func (s *APIServer) Run() error {
	router := http.NewServeMux()

	router.HandleFunc("POST /auth/register", s.handleRegister)
	router.HandleFunc("POST /auth/login", s.handleLogin)
	router.HandleFunc("POST /auth/verify", s.handleVerifyEmail)

	router.HandleFunc("GET /auth/google/login", s.handleGoogleLogin)
	router.HandleFunc("GET /auth/google/callback", s.handleGoogleCallback)

	router.HandleFunc("GET /user/profile", s.WithAuth(s.handleGetUserProfile))

	log.Println("Listening on", s.addr)
	return http.ListenAndServe(s.addr, router)
}
