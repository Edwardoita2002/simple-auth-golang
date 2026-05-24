package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

var secretKey = os.Getenv("JWT_SECRET_KEY")

type Header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type Payload struct {
	Sub int64 `json:"sub"`
	Exp int64 `json:"exp"`
}

// Función auxiliar para firmar con HMAC-SHA256
func sign(data string) (string, error) {
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil)), nil
}

func GenerateJWT(userID int64) (string, error) {
	header := Header{Alg: "HS256", Typ: "JWT"}
	payload := Payload{
		Sub: userID,
		Exp: time.Now().Add(time.Hour * 24).Unix(), // 24 horas
	}

	headerBytes, _ := json.Marshal(header)
	payloadBytes, _ := json.Marshal(payload)

	headerEncoded := base64.RawURLEncoding.EncodeToString(headerBytes)
	payloadEncoded := base64.RawURLEncoding.EncodeToString(payloadBytes)

	unsignedToken := headerEncoded + "." + payloadEncoded

	signature, err := sign(unsignedToken)
	if err != nil {
		return "", err
	}

	return unsignedToken + "." + signature, nil
}

func ValidateJWT(tokenString string) (int64, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return 0, errors.New("invalid token format")
	}

	unsignedToken := parts[0] + "." + parts[1]
	expectedSignature, _ := sign(unsignedToken)

	if parts[2] != expectedSignature {
		return 0, errors.New("invalid signature")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, errors.New("invalid payload")
	}

	var payload Payload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return 0, errors.New("invalid payload json")
	}

	if time.Now().Unix() > payload.Exp {
		return 0, errors.New("token expired")
	}

	return payload.Sub, nil
}
