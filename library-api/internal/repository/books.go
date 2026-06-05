package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"library-api/internal/models"

	"github.com/google/uuid"
)

// BookRepository репозиторий для работы с книгами
type BookRepository struct {
	db *sql.DB
}

// NewBookRepository создает новый репозиторий книг
func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}

// Create создает новую книгу
func (r *BookRepository) Create(req models.CreateBookRequest) (*models.Book, error) {
	id := uuid.New().String()

	query := `
		INSERT INTO books (id, title, author, isbn, year, status)
		VALUES (?, ?, ?, ?, ?, 'Available')
	`

	_, err := r.db.Exec(query, id, req.Title, req.Author, req.ISBN, req.Year)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, fmt.Errorf("Книга с таким ISBN %s уже существует", req.ISBN)
		}
		return nil, fmt.Errorf("Неудалось создать книгу: %w", err)
	}

	return r.GetByID(id)
}

// GetAll возвращает список книг с пагинацией и фильтрацией
func (r *BookRepository) GetAll(page, limit int, filter models.BookFilter) ([]models.Book, int, error) {
	// Формируем запрос с фильтрацией
	conditions := []string{"1=1"}
	args := []interface{}{}

	if filter.Author != "" {
		conditions = append(conditions, "b.author LIKE ?")
		args = append(args, "%"+filter.Author+"%")
	}

	if filter.Status != "" {
		conditions = append(conditions, "b.status = ?")
		args = append(args, string(filter.Status))
	}

	whereClause := strings.Join(conditions, " AND ")

	// Считаем общее количество
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM books b WHERE %s", whereClause)
	var total int
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("Неудалось выбрать книги: %w", err)
	}

	// Получаем книги с пагинацией
	offset := (page - 1) * limit
	query := fmt.Sprintf(`
		SELECT b.id, b.title, b.author, b.isbn, b.year, b.status
		FROM books b
		WHERE %s
		ORDER BY b.title ASC
		LIMIT ? OFFSET ?
	`, whereClause)

	args = append(args, limit, offset)
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("Неудалось получить книги: %w", err)
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var book models.Book
		err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Year, &book.Status)
		if err != nil {
			return nil, 0, fmt.Errorf("Неудалось проверить книги: %w", err)
		}
		books = append(books, book)
	}

	if books == nil {
		books = []models.Book{}
	}

	return books, total, nil
}

// GetByID возвращает книгу по ID
func (r *BookRepository) GetByID(id string) (*models.Book, error) {
	query := `
		SELECT b.id, b.title, b.author, b.isbn, b.year, b.status
		FROM books b
		WHERE b.id = ?
	`

	var book models.Book
	err := r.db.QueryRow(query, id).Scan(
		&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Year, &book.Status,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("Книга не найдена")
	}
	if err != nil {
		return nil, fmt.Errorf("Неудалось получить книгу: %w", err)
	}

	return &book, nil
}

// Update обновляет информацию о книге
func (r *BookRepository) Update(id string, req models.UpdateBookRequest) (*models.Book, error) {
	// Проверяем, что книга существует
	_, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Формируем запрос на обновление
	setClauses := []string{}
	args := []interface{}{}

	if req.Title != nil {
		setClauses = append(setClauses, "title = ?")
		args = append(args, *req.Title)
	}
	if req.Author != nil {
		setClauses = append(setClauses, "author = ?")
		args = append(args, *req.Author)
	}
	if req.ISBN != nil {
		setClauses = append(setClauses, "isbn = ?")
		args = append(args, *req.ISBN)
	}
	if req.Year != nil {
		setClauses = append(setClauses, "year = ?")
		args = append(args, *req.Year)
	}

	if len(setClauses) == 0 {
		return nil, fmt.Errorf("Нет полей для обновления")
	}

	setClauses = append(setClauses, "updated_at = CURRENT_TIMESTAMP")

	query := fmt.Sprintf(
		"UPDATE books SET %s WHERE id = ?",
		strings.Join(setClauses, ", "),
	)
	args = append(args, id)

	_, err = r.db.Exec(query, args...)
	if err != nil {
		return nil, fmt.Errorf("Неудалось обновить книгу: %w", err)
	}

	return r.GetByID(id)
}

// UpdateStatus обновляет статус книги
func (r *BookRepository) UpdateStatus(id string, status models.BookStatus) error {
	query := "UPDATE books SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?"
	_, err := r.db.Exec(query, string(status), id)
	if err != nil {
		return fmt.Errorf("Неудалось обновить статус книги: %w", err)
	}
	return nil
}

// GetCurrentIssue возвращает текущую выдачу книги
func (r *BookRepository) GetCurrentIssue(bookID string) (*models.Issue, error) {
	query := `
		SELECT i.id, i.book_id, i.user_id, i.issue_date, i.due_date, i.return_date,
			   b.title, b.author, u.name
		FROM issues i
		JOIN books b ON i.book_id = b.id
		JOIN users u ON i.user_id = u.id
		WHERE i.book_id = ? AND i.return_date IS NULL
		ORDER BY i.issue_date DESC
		LIMIT 1
	`

	var issue models.Issue
	err := r.db.QueryRow(query, bookID).Scan(
		&issue.ID, &issue.BookID, &issue.UserID,
		&issue.IssueDate, &issue.DueDate, &issue.ReturnDate,
		&issue.BookTitle, &issue.BookAuthor, &issue.UserName,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("Неудалось выяснить текущую ошибку: %w", err)
	}

	return &issue, nil
}

// Delete удаляет книгу по ID
func (r *BookRepository) Delete(id string) error {
	// Проверяем, есть ли активные выдачи книги
	queryIssues := `
  SELECT COUNT(*) FROM issues 
  WHERE book_id = ? AND return_date IS NULL
 `
	var activeIssues int
	err := r.db.QueryRow(queryIssues, id).Scan(&activeIssues)
	if err != nil {
		return fmt.Errorf("Неудалось проверить активные выдачи: %w", err)
	}
	if activeIssues > 0 {
		return fmt.Errorf("Нельзя удалить книгу, которая выдана читателю")
	}

	// Удаляем книгу
	query := `DELETE FROM books WHERE id = ?`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("Неудалось удалить книгу: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("Книга с ID %s не найдена", id)
	}

	return nil
}
