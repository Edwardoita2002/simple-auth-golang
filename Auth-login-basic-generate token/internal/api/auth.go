package api

import (
	"auth-go/internal/auth"
	"auth-go/internal/utils"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"auth-go/internal/store"

	"golang.org/x/crypto/bcrypt"
)

type RegisterPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type LoginPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type VerifyPayload struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

func (s *APIServer) handleRegister(w http.ResponseWriter, r *http.Request) {
	var payload RegisterPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if payload.Email == "" || payload.Password == "" {
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	u := &store.User{
		Email:    payload.Email,
		Password: string(hashedPassword),
		Name:     payload.Name,
	}

	if err := s.store.CreateUser(r.Context(), u); err != nil {
		if errors.Is(err, store.ErrDuplicateEmail) {
			http.Error(w, "Email already exists", http.StatusConflict)
			return
		}
		http.Error(w, "Error creating user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(u)
}

func (s *APIServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	var payload LoginPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	u, err := s.store.GetUserByEmail(r.Context(), payload.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	if u == nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(payload.Password)); err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	code, _ := utils.GenerateOTP(6)
	expiration := time.Now().Add(15 * time.Minute) // Caduca en 15 min

	if err := s.store.SetUserOTP(r.Context(), u.ID, code, expiration); err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	go func() {
		err := s.mailer.SendOTP(u.Email, code)
		if err != nil {
			http.Error(w, "Failed to send OTP email", http.StatusInternalServerError)
		}
	}()

	w.WriteHeader(http.StatusOK)
	_, err = w.Write([]byte("2FA Required. Check your email."))
	if err != nil {
		return
	}
}

func (s *APIServer) handleVerifyEmail(w http.ResponseWriter, r *http.Request) {
	var payload VerifyPayload

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	u, err := s.store.GetUserByEmail(r.Context(), payload.Email)
	if err != nil || u == nil {
		http.Error(w, "Invalid verification", http.StatusUnauthorized)
		return
	}

	if u.OTPCode != payload.Code {
		http.Error(w, "Invalid verification code", http.StatusUnauthorized)
		return
	}

	if time.Now().After(u.OTPExpiration) {
		http.Error(w, "Verification code expired", http.StatusUnauthorized)
		return
	}

	s.setSessionCookie(w, u.ID)

	w.WriteHeader(http.StatusOK)
	_, err = w.Write([]byte("Login Successful! Hello " + u.Email))
	if err != nil {
		return
	}
}

func (s *APIServer) setSessionCookie(w http.ResponseWriter, userID int64) {
	token, err := auth.GenerateJWT(userID)
	if err != nil {
		http.Error(w, "Error signing token", 500)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Path:     "/", // Válida para toda la app
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,                 // ¡CRUCIAL! JS no la ve
		Secure:   false,                // true en Producción (HTTPS)
		SameSite: http.SameSiteLaxMode, // Protege contra CSRF
	})
}
