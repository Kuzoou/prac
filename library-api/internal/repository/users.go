package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"library-api/internal/models"

	"github.com/google/uuid"
)

// UserRepository репозиторий для работы с читателями
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository создает новый репозиторий читателей
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create создает нового читателя
func (r *UserRepository) Create(req models.CreateUserRequest) (*models.User, error) {
	id := uuid.New().String()

	query := `
		INSERT INTO users (id, name, email)
		VALUES (?, ?, ?)
	`

	_, err := r.db.Exec(query, id, req.Name, req.Email)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, fmt.Errorf("Пользователь с почтой %s уже существует", req.Email)
		}
		return nil, fmt.Errorf("Неудалось создать пользователя: %w", err)
	}

	return r.GetByID(id)
}

// GetByID возвращает читателя по ID
func (r *UserRepository) GetByID(id string) (*models.User, error) {
	query := `
		SELECT id, name, email, registration_date
		FROM users
		WHERE id = ?
	`

	var user models.User
	err := r.db.QueryRow(query, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.RegistrationDate,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("Пользователь не найден")
	}
	if err != nil {
		return nil, fmt.Errorf("Неудалось получить пользователя: %w", err)
	}

	return &user, nil
}

// GetUserBooks возвращает список книг, которые сейчас на руках у читателя
func (r *UserRepository) GetUserBooks(userID string) ([]models.Issue, error) {
	query := `
		SELECT i.id, i.book_id, i.user_id, i.issue_date, i.due_date, i.return_date,
			   b.title, b.author, u.name
		FROM issues i
		JOIN books b ON i.book_id = b.id
		JOIN users u ON i.user_id = u.id
		WHERE i.user_id = ? AND i.return_date IS NULL
		ORDER BY i.issue_date DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("Неудалось получить книги пользователя: %w", err)
	}
	defer rows.Close()

	var issues []models.Issue
	for rows.Next() {
		var issue models.Issue
		err := rows.Scan(
			&issue.ID, &issue.BookID, &issue.UserID,
			&issue.IssueDate, &issue.DueDate, &issue.ReturnDate,
			&issue.BookTitle, &issue.BookAuthor, &issue.UserName,
		)
		if err != nil {
			return nil, fmt.Errorf("Неудалось отсканировать проблему: %w", err)
		}
		issues = append(issues, issue)
	}

	if issues == nil {
		issues = []models.Issue{}
	}

	return issues, nil
}

// GetAll возвращает всех пользователей
func (r *UserRepository) GetAll() ([]models.User, int, error) {
	query := `
		SELECT id, name, email, registration_date
		FROM users
		ORDER BY registration_date DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, 0, fmt.Errorf("Неудалось получить пользователей: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID, &user.Name, &user.Email, &user.RegistrationDate,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("Неудалось отсканировать пользователя: %w", err)
		}
		users = append(users, user)
	}

	if users == nil {
		users = []models.User{}
	}

	return users, len(users), nil
}

// Update обновляет данные пользователя
func (r *UserRepository) Update(id string, req models.UpdateUserRequest) (*models.User, error) {
	// Проверяем, что пользователь существует
	_, err := r.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("Пользователь с ID %s не найден", id)
	}

	query := "UPDATE users SET "
	var setClauses []string
	var args []interface{}

	if req.Name != "" {
		setClauses = append(setClauses, "name = ?")
		args = append(args, req.Name)
	}
	if req.Email != "" {
		setClauses = append(setClauses, "email = ?")
		args = append(args, req.Email)
	}

	if len(setClauses) == 0 {
		return nil, fmt.Errorf("Нет полей для обновления")
	}

	query += strings.Join(setClauses, ", ")
	query += " WHERE id = ?"
	args = append(args, id)

	_, err = r.db.Exec(query, args...)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, fmt.Errorf("Пользователь с почтой %s уже существует", req.Email)
		}
		return nil, fmt.Errorf("Неудалось обновить пользователя: %w", err)
	}

	return r.GetByID(id)
}

// Delete удаляет пользователя
func (r *UserRepository) Delete(id string) error {
	// Проверяем, есть ли у пользователя активные книги
	books, err := r.GetUserBooks(id)
	if err != nil {
		return fmt.Errorf("Неудалось проверить книги пользователя: %w", err)
	}
	if len(books) > 0 {
		return fmt.Errorf("Нельзя удалить пользователя с активными книгами")
	}

	query := "DELETE FROM users WHERE id = ?"
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("Неудалось удалить пользователя: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("Пользователь с ID %s не найден", id)
	}

	return nil
}
