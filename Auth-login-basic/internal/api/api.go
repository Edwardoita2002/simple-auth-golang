package api

import (
	"log"
	"net/http"

	"auth-go/internal/store"
)

type APIServer struct {
	addr  string
	store store.Storage
}

func NewAPIServer(addr string, store store.Storage) *APIServer {
	return &APIServer{
		addr:  addr,
		store: store,
	}
}

func (s *APIServer) Run() error {
	router := http.NewServeMux()

	router.HandleFunc("POST /auth/register", s.handleRegister)
	router.HandleFunc("POST /auth/login", s.handleLogin)

	log.Println("Listening on", s.addr)
	return http.ListenAndServe(s.addr, router)
}