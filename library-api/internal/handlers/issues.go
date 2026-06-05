package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"library-api/internal/models"
	"library-api/internal/repository"
)

// IssueHandler хендлер для работы с выдачами
type IssueHandler struct {
	repo *repository.IssueRepository
	log  *slog.Logger
}

// NewIssueHandler создает новый хендлер выдач
func NewIssueHandler(repo *repository.IssueRepository, log *slog.Logger) *IssueHandler {
	return &IssueHandler{repo: repo, log: log}
}

// IssueBook выдает книгу читателю (POST /issues)
func (h *IssueHandler) IssueBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	var req models.CreateIssueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Неправильное тело запроса")
		return
	}

	// Валидация
	if req.BookID == "" || req.UserID == "" {
		writeError(w, http.StatusBadRequest, "ID книги и ID пользователя обязательны")
		return
	}

	issue, err := h.repo.IssueBook(req)
	if err != nil {
		h.log.Error("Не удалось выдать книгу", "ID книги", req.BookID, "ID Пользователя", req.UserID, "ошибка", err)

		// Определяем тип ошибки
		if strings.Contains(err.Error(), "недоступно") ||
			strings.Contains(err.Error(), "не найдено") {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeError(w, http.StatusInternalServerError, "Не удалось выдать книгу")
		return
	}

	h.log.Info("Книга выдана",
		"ID Книги", issue.BookID,
		"Название книги", issue.BookTitle,
		"ID Пользователя", issue.UserID,
		"Имя пользователя", issue.UserName,
		"Дата", issue.DueDate,
	)

	writeJSON(w, http.StatusCreated, issue)
}

// ReturnBook возвращает книгу (POST /returns)
func (h *IssueHandler) ReturnBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	var req models.ReturnBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Неправильное тело запроса")
		return
	}

	// Валидация
	if req.BookID == "" || req.UserID == "" {
		writeError(w, http.StatusBadRequest, "ID книги и ID пользователя обязательны")
		return
	}

	issue, err := h.repo.ReturnBook(req)
	if err != nil {
		h.log.Error("Неудалось вернуть книгу", "ID книги", req.BookID, "ID Пользователя", req.UserID, "ошибка", err)

		if strings.Contains(err.Error(), "нет активной проблемы") ||
			strings.Contains(err.Error(), "не найдено") {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeError(w, http.StatusInternalServerError, "Неудалось вернуть книгу")
		return
	}

	h.log.Info("Книга возвращена",
		"ID Книги", issue.BookID,
		"Название книги", issue.BookTitle,
		"ID Пользователя", issue.UserID,
		"Имя пользователя", issue.UserName,
	)

	writeJSON(w, http.StatusOK, issue)
}

// GetIssues возвращает список всех выдач (GET /issues)
func (h *IssueHandler) GetIssues(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	issues, err := h.repo.GetActiveIssues()
	if err != nil {
		h.log.Error("Не удалось получить список выдач", "ошибка", err)
		writeError(w, http.StatusInternalServerError, "Не удалось получить список выдач")
		return
	}

	writeJSON(w, http.StatusOK, issues)
}

// GetReturns возвращает список всех возвратов (GET /returns)
func (h *IssueHandler) GetReturns(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		return
	}

	issues, err := h.repo.GetReturnedIssues()
	if err != nil {
		h.log.Error("Не удалось получить список возвратов", "ошибка", err)
		writeError(w, http.StatusInternalServerError, "Не удалось получить список возвратов")
		return
	}

	writeJSON(w, http.StatusOK, issues)
}

func (h *IssueHandler) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/issues", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.IssueBook(w, r)
		case http.MethodGet:
			h.GetIssues(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		}
	})

	mux.HandleFunc("/returns", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.ReturnBook(w, r)
		case http.MethodGet:
			h.GetReturns(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "Нет такого метода")
		}
	})

	return mux
}
