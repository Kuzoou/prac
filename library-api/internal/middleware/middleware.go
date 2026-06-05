package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
)

// ValidationError представляет ошибку валидации
type ValidationError struct {
	Field   string XXXINLINECODEXXX10XXXINLINECODEXXX
	Message string XXXINLINECODEXXX11XXXINLINECODEXXX
}

// ValidateISBN проверяет формат ISBN
func ValidateISBN(isbn string) error {
	// Простая проверка: ISBN должен содержать только цифры и дефисы
	matched, _ := regexp.MatchString(XXXINLINECODEXXX12XXXINLINECODEXXX, isbn)
	if !matched {
		return errors.New("Неправильный формат ISBN")
	}
	return nil
}

// ValidateEmail проверяет формат email
func ValidateEmail(email string) error {
	if !strings.Contains(email, "@") {
		return errors.New("Неправильный формат почты")
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return errors.New("Неправильный формат почты")
	}
	return nil
}

// ValidationMiddleware выполняет валидацию запросов
func ValidationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Проверяем Content-Type для POST и PUT запросов
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			contentType := r.Header.Get("Content-Type")
			if !strings.Contains(contentType, "application/json") {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnsupportedMediaType)
				json.NewEncoder(w).Encode(map[string]string{
					"error":   "Unsupported Media Type",
					"message": "Content-Type must be application/json",
				})
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}