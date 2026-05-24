package api

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

// Configuración simple para no complicarnos con structs hoy
var (
	googleClientID     = os.Getenv("GOOGLE_CLIENT_ID")
	googleClientSecret = os.Getenv("GOOGLE_CLIENT_SECRET")
	// URL de redirección exacta que pusimos en la consola
	googleRedirectURL = "http://localhost:8088/auth/google/callback"
)

func (s *APIServer) handleGoogleLogin(w http.ResponseWriter, r *http.Request) {

	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return
	}
	state := base64.URLEncoding.EncodeToString(b)

	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Expires:  time.Now().Add(10 * time.Minute),
		HttpOnly: true,
		Secure:   false,
	})

	const authURL = "https://accounts.google.com/o/oauth2/v2/auth"

	params := url.Values{}
	params.Add("client_id", googleClientID)
	params.Add("redirect_uri", googleRedirectURL)
	params.Add("response_type", "code")
	params.Add("scope", "https://www.googleapis.com/auth/userinfo.email https://www.googleapis.com/auth/userinfo.profile")
	params.Add("state", state)

	http.Redirect(w, r, authURL+"?"+params.Encode(), http.StatusTemporaryRedirect)
}

func (s *APIServer) handleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	queryState := r.URL.Query().Get("state")

	cookieState, err := r.Cookie("oauth_state")
	if err != nil {
		http.Error(w, "State cookie not found", http.StatusBadRequest)
		return
	}

	if queryState != cookieState.Value {
		http.Error(w, "Invalid OAuth state", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    "",
		Expires:  time.Now().Add(-1 * time.Hour), // Expirar al pasado
		HttpOnly: true,
	})

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Code not found", http.StatusBadRequest)
		return
	}

	// 2. Canjear código por Token (Petición POST a Google)
	tokenURL := "https://oauth2.googleapis.com/token"

	// Preparamos los datos del formulario
	data := url.Values{}
	data.Add("client_id", googleClientID)
	data.Add("client_secret", googleClientSecret)
	data.Add("code", code)
	data.Add("grant_type", "authorization_code")
	data.Add("redirect_uri", googleRedirectURL)

	// Hacemos la petición POST
	resp, err := http.PostForm(tokenURL, data)
	if err != nil {
		http.Error(w, "Error exchanging token", http.StatusInternalServerError)
		return
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println("Error closing response body:", err)
		}
	}(resp.Body)

	// 3. Decodificar la respuesta JSON (Access Token)
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		// IdToken     string `json:"id_token"` // También útil, pero usaremos el AccessToken hoy
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		http.Error(w, "Error decoding token", http.StatusInternalServerError)
		return
	}

	// 4. Usar el Token para pedir datos del usuario (Petición GET a Google API)
	userInfoURL := "https://www.googleapis.com/oauth2/v2/userinfo"

	req, _ := http.NewRequest("GET", userInfoURL, nil)
	// ¡Importante! Poner el token en la cabecera
	req.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)

	userResp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "Error fetching user info", http.StatusInternalServerError)
		return
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println("Error closing user response body:", err)
		}
	}(userResp.Body)

	// 5. Leer datos del usuario
	var googleUser struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
		// Picture string `json:"picture"`
	}
	if err := json.NewDecoder(userResp.Body).Decode(&googleUser); err != nil {
		http.Error(w, "Error decoding user info", http.StatusInternalServerError)
		return
	}

	// 6. Lógica de negocio (Upsert)
	// Buscar si el usuario ya existe en la base de datos
	user, err := s.store.GetUserByEmail(r.Context(), googleUser.Email)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Si el usuario no existe, crearlo
	if user == nil {
		user, err = s.store.CreateOAuthUser(r.Context(), googleUser.Email, googleUser.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	s.setSessionCookie(w, user.ID)

	// Devolver respuesta exitosa con los datos del usuario
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Login successful",
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
		},
	})
	if err != nil {
		return
	}
}
