package repository

import (
	"database/sql"
	"fmt"

	"github.com/dsapoetra/aws-learn-postgre/models"
)

type BookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) GetAll() ([]models.BookWithAuthor, error) {
	query := `
		SELECT b.id, b.title, b.isbn, b.author_id, b.publication_year, b.genre,
		       b.total_copies, b.available_copies, b.description, b.created_at, b.updated_at,
		       a.name as author_name
		FROM books b
		JOIN authors a ON b.author_id = a.id
		ORDER BY b.title`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []models.BookWithAuthor
	for rows.Next() {
		var book models.BookWithAuthor
		if err := rows.Scan(&book.ID, &book.Title, &book.ISBN, &book.AuthorID, &book.PublicationYear,
			&book.Genre, &book.TotalCopies, &book.AvailableCopies, &book.Description,
			&book.CreatedAt, &book.UpdatedAt, &book.AuthorName); err != nil {
			return nil, err
		}
		books = append(books, book)
	}
	return books, nil
}

func (r *BookRepository) GetByID(id int) (*models.BookWithAuthor, error) {
	query := `
		SELECT b.id, b.title, b.isbn, b.author_id, b.publication_year, b.genre,
		       b.total_copies, b.available_copies, b.description, b.created_at, b.updated_at,
		       a.name as author_name
		FROM books b
		JOIN authors a ON b.author_id = a.id
		WHERE b.id = $1`

	var book models.BookWithAuthor
	err := r.db.QueryRow(query, id).Scan(&book.ID, &book.Title, &book.ISBN, &book.AuthorID,
		&book.PublicationYear, &book.Genre, &book.TotalCopies, &book.AvailableCopies,
		&book.Description, &book.CreatedAt, &book.UpdatedAt, &book.AuthorName)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("book not found")
	}
	if err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *BookRepository) Create(req models.CreateBookRequest) (*models.BookWithAuthor, error) {
	query := `
		INSERT INTO books (title, isbn, author_id, publication_year, genre, total_copies, available_copies, description)
		VALUES ($1, $2, $3, $4, $5, $6, $6, $7)
		RETURNING id, title, isbn, author_id, publication_year, genre, total_copies, available_copies, description, created_at, updated_at`

	var book models.Book
	err := r.db.QueryRow(query, req.Title, req.ISBN, req.AuthorID, req.PublicationYear,
		req.Genre, req.TotalCopies, req.Description).Scan(&book.ID, &book.Title, &book.ISBN,
		&book.AuthorID, &book.PublicationYear, &book.Genre, &book.TotalCopies,
		&book.AvailableCopies, &book.Description, &book.CreatedAt, &book.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return r.GetByID(book.ID)
}

func (r *BookRepository) Update(id int, req models.UpdateBookRequest) (*models.BookWithAuthor, error) {
	query := `UPDATE books SET `
	args := []interface{}{}
	argCount := 1

	if req.Title != "" {
		query += fmt.Sprintf("title = $%d, ", argCount)
		args = append(args, req.Title)
		argCount++
	}
	if req.ISBN != "" {
		query += fmt.Sprintf("isbn = $%d, ", argCount)
		args = append(args, req.ISBN)
		argCount++
	}
	if req.AuthorID != 0 {
		query += fmt.Sprintf("author_id = $%d, ", argCount)
		args = append(args, req.AuthorID)
		argCount++
	}
	if req.PublicationYear != 0 {
		query += fmt.Sprintf("publication_year = $%d, ", argCount)
		args = append(args, req.PublicationYear)
		argCount++
	}
	if req.Genre != "" {
		query += fmt.Sprintf("genre = $%d, ", argCount)
		args = append(args, req.Genre)
		argCount++
	}
	if req.TotalCopies != 0 {
		query += fmt.Sprintf("total_copies = $%d, ", argCount)
		args = append(args, req.TotalCopies)
		argCount++
	}
	if req.Description != "" {
		query += fmt.Sprintf("description = $%d, ", argCount)
		args = append(args, req.Description)
		argCount++
	}

	if len(args) == 0 {
		return r.GetByID(id)
	}

	query = query[:len(query)-2]
	query += fmt.Sprintf(" WHERE id = $%d", argCount)
	args = append(args, id)

	_, err := r.db.Exec(query, args...)
	if err != nil {
		return nil, err
	}

	return r.GetByID(id)
}

func (r *BookRepository) Delete(id int) error {
	query := `DELETE FROM books WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("book not found")
	}
	return nil
}

func (r *BookRepository) UpdateAvailableCopies(bookID int, delta int) error {
	query := `UPDATE books SET available_copies = available_copies + $1 WHERE id = $2`
	_, err := r.db.Exec(query, delta, bookID)
	return err
}
