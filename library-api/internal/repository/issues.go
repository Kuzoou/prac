package repository

import (
	"database/sql"
	"fmt"
	"time"

	"library-api/internal/models"

	"github.com/google/uuid"
)

// IssueRepository репозиторий для работы с выдачами
type IssueRepository struct {
	db *sql.DB
}

// NewIssueRepository создает новый репозиторий выдач
func NewIssueRepository(db *sql.DB) *IssueRepository {
	return &IssueRepository{db: db}
}

// IssueBook выдает книгу читателю
func (r *IssueRepository) IssueBook(req models.CreateIssueRequest) (*models.Issue, error) {
	// Проверяем, что книга существует
	bookRepo := NewBookRepository(r.db)
	book, err := bookRepo.GetByID(req.BookID)
	if err != nil {
		return nil, fmt.Errorf("Книга не найдена: %w", err)
	}

	// Проверяем, что книга доступна
	if book.Status != models.BookStatusAvailable {
		return nil, fmt.Errorf("Книга '%s' недоступна (текущий статус: %s)", book.Title, book.Status)
	}

	// Проверяем, что читатель существует
	userRepo := NewUserRepository(r.db)
	_, err = userRepo.GetByID(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("Пользователь не найден: %w", err)
	}

	// Начинаем транзакцию
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("Не удалось начать транзакцию: %w", err)
	}
	defer tx.Rollback()

	// Создаем запись о выдаче
	issueID := uuid.New().String()
	issueDate := time.Now().Format("2006-01-02")
	dueDate := time.Now().AddDate(0, 0, 14).Format("2006-01-02")

	_, err = tx.Exec(`
        INSERT INTO issues (id, book_id, user_id, issue_date, due_date)
        VALUES (?, ?, ?, ?, ?)
    `, issueID, req.BookID, req.UserID, issueDate, dueDate)
	if err != nil {
		return nil, fmt.Errorf("Не удалось выдать книгу: %w", err)
	}

	// Обновляем статус книги И holder_id
	_, err = tx.Exec(`
        UPDATE books 
        SET status = 'Issued', 
            holder_id = ?,
            updated_at = CURRENT_TIMESTAMP 
        WHERE id = ?
    `, req.UserID, req.BookID)
	if err != nil {
		return nil, fmt.Errorf("Не удалось обновить статус книги: %w", err)
	}

	// Фиксируем транзакцию
	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("Не удалось выполнить транзакцию: %w", err)
	}

	// Возвращаем информацию о выдаче
	query := `
        SELECT i.id, i.book_id, i.user_id, i.issue_date, i.due_date, i.return_date,
             b.title, b.author, u.name
        FROM issues i
        JOIN books b ON i.book_id = b.id
        JOIN users u ON i.user_id = u.id
        WHERE i.id = ?
    `

	var issue models.Issue
	err = r.db.QueryRow(query, issueID).Scan(
		&issue.ID, &issue.BookID, &issue.UserID,
		&issue.IssueDate, &issue.DueDate, &issue.ReturnDate,
		&issue.BookTitle, &issue.BookAuthor, &issue.UserName,
	)
	if err != nil {
		return nil, fmt.Errorf("Не удалось получить созданную проблему: %w", err)
	}

	return &issue, nil
}

// ReturnBook возвращает книгу
func (r *IssueRepository) ReturnBook(req models.ReturnBookRequest) (*models.Issue, error) {
	// Проверяем, что книга существует
	bookRepo := NewBookRepository(r.db)
	_, err := bookRepo.GetByID(req.BookID)
	if err != nil {
		return nil, fmt.Errorf("Книга не найдена: %w", err)
	}

	// Находим активную выдачу
	query := `
		SELECT i.id, i.book_id, i.user_id, i.issue_date, i.due_date, i.return_date,
			   b.title, b.author, u.name
		FROM issues i
		JOIN books b ON i.book_id = b.id
		JOIN users u ON i.user_id = u.id
		WHERE i.book_id = ? AND i.user_id = ? AND i.return_date IS NULL
		ORDER BY i.issue_date DESC
		LIMIT 1
	`

	var issue models.Issue
	err = r.db.QueryRow(query, req.BookID, req.UserID).Scan(
		&issue.ID, &issue.BookID, &issue.UserID,
		&issue.IssueDate, &issue.DueDate, &issue.ReturnDate,
		&issue.BookTitle, &issue.BookAuthor, &issue.UserName,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("Не найдено активных взятых книг %s и пользователя %s", req.BookID, req.UserID)
	}
	if err != nil {
		return nil, fmt.Errorf("Неудалось найти возвращённую книгу: %w", err)
	}

	// Начинаем транзакцию
	tx, err := r.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("Неудалось найти транзакцию: %w", err)
	}
	defer tx.Rollback()

	// Обновляем дату возврата
	returnDate := time.Now().Format("2006-01-02")
	_, err = tx.Exec("UPDATE issues SET return_date = ? WHERE id = ?", returnDate, issue.ID)
	if err != nil {
		return nil, fmt.Errorf("Неудалось обновить дату возврата: %w", err)
	}

	// Обновляем статус книги
	_, err = tx.Exec("UPDATE books SET status = 'Available' WHERE id = ?", req.BookID)
	if err != nil {
		return nil, fmt.Errorf("Неудалось обновить статус книги: %w", err)
	}

	// Фиксируем транзакцию
	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("Неудалось выполнить транзакцию: %w", err)
	}

	// Обновляем информацию о возврате
	issue.ReturnDate = &returnDate

	return &issue, nil
}

// GetActiveIssues возвращает список активных выдач
func (r *IssueRepository) GetActiveIssues() ([]models.Issue, error) {
	query := `
		SELECT i.id, i.book_id, i.user_id, i.issue_date, i.due_date, i.return_date,
			   b.title, b.author, u.name
		FROM issues i
		JOIN books b ON i.book_id = b.id
		JOIN users u ON i.user_id = u.id
		WHERE i.return_date IS NULL
		ORDER BY i.issue_date DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("Неудалось получить взятые книги: %w", err)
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
			return nil, fmt.Errorf("Неудалось отсканировать взятые книги: %w", err)
		}
		issues = append(issues, issue)
	}

	if issues == nil {
		issues = []models.Issue{}
	}

	return issues, nil
}

// GetReturnedIssues возвращает только возвращённые книги
func (r *IssueRepository) GetReturnedIssues() ([]models.Issue, error) {
	query := `
        SELECT 
            i.id, i.book_id, i.user_id, i.issue_date, i.due_date, i.return_date,
            b.title as book_title, b.author as book_author,
            u.name as user_name, u.email as user_email
        FROM issues i
        JOIN books b ON i.book_id = b.id
        JOIN users u ON i.user_id = u.id
        WHERE i.return_date IS NOT NULL
        ORDER BY i.return_date DESC
    `

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var issues []models.Issue
	for rows.Next() {
		var issue models.Issue
		err := rows.Scan(
			&issue.ID, &issue.BookID, &issue.UserID,
			&issue.IssueDate, &issue.DueDate, &issue.ReturnDate,
			&issue.BookTitle, &issue.BookAuthor,
			&issue.UserName, &issue.UserEmail,
		)
		if err != nil {
			return nil, err
		}
		issues = append(issues, issue)
	}

	return issues, nil
}
