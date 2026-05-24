package api

import (
	"context"
	"net/http"
	_ "strings"

	"auth-go/internal/auth"
)

type contextKey string

const UserIDKey contextKey = "userID"

func (s *APIServer) WithAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("auth_token")
		if err != nil {
			// Si no hay cookie, error 401
			http.Error(w, "Unauthorized - No Cookie", http.StatusUnauthorized)
			return
		}

		userID, err := auth.ValidateJWT(cookie.Value)
		if err != nil {
			http.Error(w, "Unauthorized - Invalid Token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, userID)

		next(w, r.WithContext(ctx))
	}
}
