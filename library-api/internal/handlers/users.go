package handlers

import (
	"encoding/json"
	"library-api/internal/models"
	"library-api/internal/repository"
	"log/slog"
	"net/http"
	"strings"
)

// UserHandler хендлер для работы с читателями
type UserHandler struct {
	repo *repository.UserRepository
	log  *slog.Logger
}

// NewUserHandler создает новый хендлер читателей
func NewUserHandler(repo *repository.UserRepository, log *slog.Logger) *UserHandler {
	return &UserHandler{repo: repo, log: log}
}

// Create регистрирует нового читателя (POST /users)
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Неправильное тело запроса")
		return
	}

	// Валидация
	if req.Name == "" || req.Email == "" {
		writeError(w, http.StatusBadRequest, "Имя и почта обязательны")
		return
	}

	// Простая валидация email
	if !strings.Contains(req.Email, "@") {
		writeError(w, http.StatusBadRequest, "Неправильный формат почты")
		return
	}

	user, err := h.repo.Create(req)
	if err != nil {
		h.log.Error("Неудалось создать пользователя", "ошибка", err)
		if strings.Contains(err.Error(), "уже существует") {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "Неудалось создать пользователя")
		return
	}

	h.log.Info("Пользователь создан", "id", user.ID, "имя", user.Name)
	writeJSON(w, http.StatusCreated, user)
}

// GetAll возвращает список всех читателей (GET /users)
func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	users, total, err := h.repo.GetAll()
	if err != nil {
		h.log.Error("Неудалось получить пользователей", "ошибка", err)
		writeError(w, http.StatusInternalServerError, "Неудалось получить пользователей")
		return
	}

	response := map[string]interface{}{
		"данные": users,
		"всего":  total,
	}

	writeJSON(w, http.StatusOK, response)
}

// GetByID возвращает читателя по ID (GET /users/{id})
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	user, err := h.repo.GetByID(id)
	if err != nil {
		h.log.Error("Неудалось получить пользователя", "id", id, "ошибка", err)
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// Update обновляет читателя (PUT /users/{id})
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Неправильное тело запроса")
		return
	}

	user, err := h.repo.Update(id, req)
	if err != nil {
		h.log.Error("Неудалось обновить пользователя", "id", id, "ошибка", err)
		if strings.Contains(err.Error(), "не найден") {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "Неудалось обновить пользователя")
		return
	}

	h.log.Info("Пользователь обновлен", "id", user.ID)
	writeJSON(w, http.StatusOK, user)
}

// Delete удаляет читателя (DELETE /users/{id})
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	if err := h.repo.Delete(id); err != nil {
		h.log.Error("Неудалось удалить пользователя", "id", id, "ошибка", err)
		if strings.Contains(err.Error(), "не найден") {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		if strings.Contains(err.Error(), "активные книги") {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "Неудалось удалить пользователя")
		return
	}

	h.log.Info("Пользователь удален", "id", id)
	writeJSON(w, http.StatusOK, map[string]string{"сообщение": "Пользователь удален"})
}

// GetBooks возвращает книги на руках у читателя (GET /users/{id}/books)
func (h *UserHandler) GetBooks(w http.ResponseWriter, r *http.Request, userID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	issues, err := h.repo.GetUserBooks(userID)
	if err != nil {
		h.log.Error("Неудалось получить книги пользователя", "ID пользователя", userID, "ошибка", err)
		if strings.Contains(err.Error(), "не найдено") {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "Неудалось получить книги пользователя")
		return
	}

	writeJSON(w, http.StatusOK, issues)
}

// Router возвращает маршрутизатор для читателей
func (h *UserHandler) Router() http.Handler {
	mux := http.NewServeMux()

	// POST/GET /users
	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.Create(w, r)
		case http.MethodGet:
			h.GetAll(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		}
	})

	// GET/PUT/DELETE /users/{id} и GET /users/{id}/books
	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/users/")
		parts := strings.Split(path, "/")

		// GET /users/{id}/books
		if len(parts) == 2 && parts[1] == "books" {
			if r.Method == http.MethodGet {
				h.GetBooks(w, r, parts[0])
			} else {
				writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
			}
			return
		}

		// GET/PUT/DELETE /users/{id}
		if len(parts) == 1 && parts[0] != "" {
			switch r.Method {
			case http.MethodGet:
				h.GetByID(w, r, parts[0])
			case http.MethodPut:
				h.Update(w, r, parts[0])
			case http.MethodDelete:
				h.Delete(w, r, parts[0])
			default:
				writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
			}
			return
		}

		writeError(w, http.StatusNotFound, "Не найдено")
	})

	return mux
}
