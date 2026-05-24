package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (s *APIServer) handleGetUserProfile(w http.ResponseWriter, r *http.Request) {
	// Recuperar el ID del contexto
	userID := r.Context().Value(UserIDKey).(int64)

	fmt.Println("User ID from context:", userID)

	// Consultar BD
	user, _ := s.store.GetUserByID(r.Context(), userID)

	err := json.NewEncoder(w).Encode(user)
	if err != nil {
		return
	}
}
