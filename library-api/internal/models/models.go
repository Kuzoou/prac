package models

import (
	"time"
)

// BookStatus представляет статус книги
type BookStatus string

const (
	BookStatusAvailable BookStatus = "Available"
	BookStatusIssued    BookStatus = "Issued"
)

// Book представляет книгу
type Book struct {
	ID     string
	Title  string
	Author string
	ISBN   string
	Year   int
	Status BookStatus

	// Для отображения информации о текущем читателе (опционально)
	CurrentUserID   *string
	CurrentUserName *string
	IssueDate       *string
	DueDate         *string
}

// User представляет читателя
type User struct {
	ID               string
	Name             string
	Email            string
	RegistrationDate time.Time
	CurrentBooks     []Issue
}

// Issue представляет выдачу книги
type Issue struct {
	ID         string
	BookID     string
	UserID     string
	IssueDate  string
	DueDate    string
	ReturnDate *string

	// Для отображения дополнительной информации
	BookTitle  string
	BookAuthor string
	UserName   string
	UserEmail  string
}

// CreateBookRequest запрос на создание книги
type CreateBookRequest struct {
	Title  string
	Author string
	ISBN   string
	Year   int
}

// UpdateBookRequest запрос на обновление книги
type UpdateBookRequest struct {
	Title  *string
	Author *string
	ISBN   *string
	Year   *int
}

// CreateUserRequest запрос на регистрацию читателя
type CreateUserRequest struct {
	Name  string
	Email string
}

// CreateIssueRequest запрос на выдачу книги
type CreateIssueRequest struct {
	BookID    string
	UserID    string
	IssueDate string
	DueDate   string
}

// ReturnBookRequest запрос на возврат книги
type ReturnBookRequest struct {
	BookID string
	UserID string
}

// Pagination параметры пагинации
type Pagination struct {
	Page  int
	Limit int
}

// BookFilter параметры фильтрации книг
type BookFilter struct {
	Author string
	Status BookStatus
}

// ErrorResponse стандартный ответ с ошибкой
type ErrorResponse struct {
	Error   string
	Message string
}

type UpdateUserRequest struct {
	Name  string
	Email string
}
