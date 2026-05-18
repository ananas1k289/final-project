package api

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

var jwtSecret = []byte("todo-secret-key")
var todoPassword = os.Getenv("TODO_PASSWORD")

func signHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, "ошибка десериализации JSON")
		return
	}

	if req.Password != todoPassword {
		writeError(w, "неверный пароль")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"password": hashPassword(todoPassword),
		"exp":      time.Now().Add(8 * time.Hour).Unix(),
	})

	tokenStr, err := token.SignedString(jwtSecret)
	if err != nil {
		writeError(w, "ошибка создания токена")
		return
	}

	writeJSON(w, map[string]string{"token": tokenStr})
}

func hashPassword(pass string) uint32 {
	var h uint32
	for _, c := range pass {
		h = h*31 + uint32(c)
	}
	return h
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(todoPassword) == 0 {
			next(w, r)
			return
		}

		var tokenStr string
		cookie, err := r.Cookie("token")
		if err == nil {
			tokenStr = cookie.Value
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		storedHash, ok := claims["password"].(float64)
		if !ok || uint32(storedHash) != hashPassword(todoPassword) {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	})
}
