package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"library-api/internal/models"
	"library-api/internal/repository"
)

// BookHandler хендлер для работы с книгами
type BookHandler struct {
	repo *repository.BookRepository
	log  *slog.Logger
}

// NewBookHandler создает новый хендлер книг
func NewBookHandler(repo *repository.BookRepository, log *slog.Logger) *BookHandler {
	return &BookHandler{repo: repo, log: log}
}

// Create создает новую книгу (POST /books)
func (h *BookHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	var req models.CreateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Неверно указано тело")
		return
	}

	// Валидация
	if req.Title == "" || req.Author == "" || req.ISBN == "" {
		writeError(w, http.StatusBadRequest, "Название, автор и ISBN обязательны")
		return
	}

	book, err := h.repo.Create(req)
	if err != nil {
		h.log.Error("Неудалось создать книгу", "ошибка", err)
		if strings.Contains(err.Error(), "уже существует") {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "Неудалось создать книгу")
		return
	}

	h.log.Info("Книга создана", "id", book.ID, "Название", book.Title)
	writeJSON(w, http.StatusCreated, book)
}

// GetAll возвращает список всех книг (GET /books)
func (h *BookHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	// Параметры пагинации
	page, _ := strconv.Atoi(r.URL.Query().Get("страница"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("лимит"))
	if limit < 1 || limit > 100 {
		limit = 20
	}

	// Параметры фильтрации
	filter := models.BookFilter{
		Author: r.URL.Query().Get("Автор"),
		Status: models.BookStatus(r.URL.Query().Get("Статус")),
	}

	books, total, err := h.repo.GetAll(page, limit, filter)
	if err != nil {
		h.log.Error("Неудалось получить книги", "ошибка", err)
		writeError(w, http.StatusInternalServerError, "Неудалось получить книги")
		return
	}

	response := map[string]interface{}{
		"Дата":          books,
		"Всего книг":    total,
		"Страница":      page,
		"Лимит":         limit,
		"Всего страниц": (total + limit - 1) / limit,
	}

	writeJSON(w, http.StatusOK, response)
}

// GetByID возвращает книгу по ID (GET /books/{id})
func (h *BookHandler) GetByID(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	book, err := h.repo.GetByID(id)
	if err != nil {
		h.log.Error("Неудалось получить книгу", "id", id, "ошибка", err)
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	// Получаем текущую выдачу, если книга выдана
	if book.Status == models.BookStatusIssued {
		issue, _ := h.repo.GetCurrentIssue(id)
		if issue != nil {
			book.CurrentUserID = &issue.UserID
			book.CurrentUserName = &issue.UserName
			book.IssueDate = &issue.IssueDate
			book.DueDate = &issue.DueDate
		}
	}

	writeJSON(w, http.StatusOK, book)
}

// Delete удаляет книгу (DELETE /books/{id})
func (h *BookHandler) Delete(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.repo.Delete(id); err != nil {
		h.log.Error("Неудалось удалить книгу", "id", id, "ошибка", err)
		if strings.Contains(err.Error(), "не найдена") {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "Неудалось удалить книгу")
		return
	}

	h.log.Info("Книга удалена", "id", id)
	writeJSON(w, http.StatusOK, map[string]string{"сообщение": "Книга удалена"})
}

// Update обновляет книгу (PUT /books/{id})
func (h *BookHandler) Update(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	var req models.UpdateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Неправильное тело запроса")
		return
	}

	book, err := h.repo.Update(id, req)
	if err != nil {
		h.log.Error("Неудалось обновить книгу", "id", id, "ошибка", err)
		if strings.Contains(err.Error(), "не найдено") {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "неудалось обновить книгу")
		return
	}

	h.log.Info("Книга обновлена", "id", book.ID)
	writeJSON(w, http.StatusOK, book)
}

// Router возвращает маршрутизатор для книг
func (h *BookHandler) Router() http.Handler {
	mux := http.NewServeMux()

	// POST/GET /books
	mux.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.Create(w, r)
		case http.MethodGet:
			h.GetAll(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		}
	})

	// GET/PUT/DELETE /books/{id}
	mux.HandleFunc("/books/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/books/")
		if idStr == "" {
			writeError(w, http.StatusBadRequest, "ID книги обязательно")
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.GetByID(w, r, idStr) // передаём строку
		case http.MethodPut:
			h.Update(w, r, idStr) // передаём строку
		case http.MethodDelete:
			h.Delete(w, r, idStr) // передаём строку
		default:
			writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		}
	})

	return mux
}
