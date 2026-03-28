package repositories

import (
	"fmt"
	"mobile-library/internal/models"
	"strings"
)

type BookRepository struct {
	db *DB
}

func NewBookRepository(db *DB) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) Create(book *models.Book) error {
	return r.db.conn.QueryRow(
		`INSERT INTO books (title, author, description, category, year, available_copies, image_url, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		 RETURNING id, created_at`,
		book.Title, book.Author, book.Description, book.Category,
		book.Year, book.AvailableCopies, book.ImageURL,
	).Scan(&book.ID, &book.CreatedAt)
}

func (r *BookRepository) FindAll(page, pageSize int) ([]models.Book, int, error) {
	offset := (page - 1) * pageSize
	var total int
	r.db.conn.QueryRow("SELECT COUNT(*) FROM books").Scan(&total)

	rows, err := r.db.conn.Query(
		`SELECT id, title, author, description, category, year, available_copies, image_url, created_at
		 FROM books ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		rows.Scan(&b.ID, &b.Title, &b.Author, &b.Description, &b.Category,
			&b.Year, &b.AvailableCopies, &b.ImageURL, &b.CreatedAt)
		books = append(books, b)
	}
	return books, total, nil
}

func (r *BookRepository) FindByID(id uint) (*models.Book, error) {
	book := &models.Book{}
	err := r.db.conn.QueryRow(
		`SELECT id, title, author, description, category, year, available_copies, image_url, created_at
		 FROM books WHERE id = $1`, id,
	).Scan(&book.ID, &book.Title, &book.Author, &book.Description, &book.Category,
		&book.Year, &book.AvailableCopies, &book.ImageURL, &book.CreatedAt)

	if err != nil {
		return nil, err
	}
	return book, nil
}

func (r *BookRepository) Search(params models.BookSearchParams) ([]models.Book, int, error) {
	var total int
	var conditions []string
	var args []interface{}
	argCount := 0

	if params.Query != "" {
		argCount++
		conditions = append(conditions, fmt.Sprintf(
			"(title ILIKE $%d OR author ILIKE $%d OR description ILIKE $%d)",
			argCount, argCount, argCount,
		))
		args = append(args, "%"+params.Query+"%")
	}
	if params.Category != "" {
		argCount++
		conditions = append(conditions, fmt.Sprintf("category ILIKE $%d", argCount))
		args = append(args, "%"+params.Category+"%")
	}
	if params.Author != "" {
		argCount++
		conditions = append(conditions, fmt.Sprintf("author ILIKE $%d", argCount))
		args = append(args, "%"+params.Author+"%")
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	r.db.conn.QueryRow(
		fmt.Sprintf("SELECT COUNT(*) FROM books %s", where),
		args...,
	).Scan(&total)

	offset := (params.Page - 1) * params.PageSize
	argCount++
	args = append(args, params.PageSize)
	argCount++
	args = append(args, offset)

	rows, err := r.db.conn.Query(
		fmt.Sprintf(
			`SELECT id, title, author, description, category, year, available_copies, image_url, created_at
			 FROM books %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
			where, argCount-1, argCount,
		),
		args...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		rows.Scan(&b.ID, &b.Title, &b.Author, &b.Description, &b.Category,
			&b.Year, &b.AvailableCopies, &b.ImageURL, &b.CreatedAt)
		books = append(books, b)
	}
	return books, total, nil
}

func (r *BookRepository) UpdateAvailableCopies(id uint, delta int) error {
	_, err := r.db.conn.Exec(
		`UPDATE books SET available_copies = available_copies + $1 WHERE id = $2 AND available_copies + $1 >= 0`,
		delta, id,
	)
	return err
}
