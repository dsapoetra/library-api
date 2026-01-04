package repository

import (
	"database/sql"
	"fmt"

	"github.com/dsapoetra/aws-learn-postgre/models"
)

type AuthorRepository struct {
	db *sql.DB
}

func NewAuthorRepository(db *sql.DB) *AuthorRepository {
	return &AuthorRepository{db: db}
}

func (r *AuthorRepository) GetAll() ([]models.Author, error) {
	query := `SELECT id, name, bio, country, birth_date, created_at, updated_at FROM authors ORDER BY name`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var authors []models.Author
	for rows.Next() {
		var author models.Author
		if err := rows.Scan(&author.ID, &author.Name, &author.Bio, &author.Country, &author.BirthDate, &author.CreatedAt, &author.UpdatedAt); err != nil {
			return nil, err
		}
		authors = append(authors, author)
	}
	return authors, nil
}

func (r *AuthorRepository) GetByID(id int) (*models.Author, error) {
	query := `SELECT id, name, bio, country, birth_date, created_at, updated_at FROM authors WHERE id = $1`
	var author models.Author
	err := r.db.QueryRow(query, id).Scan(&author.ID, &author.Name, &author.Bio, &author.Country, &author.BirthDate, &author.CreatedAt, &author.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("author not found")
	}
	if err != nil {
		return nil, err
	}
	return &author, nil
}

func (r *AuthorRepository) Create(req models.CreateAuthorRequest) (*models.Author, error) {
	query := `INSERT INTO authors (name, bio, country, birth_date) VALUES ($1, $2, $3, $4) RETURNING id, name, bio, country, birth_date, created_at, updated_at`
	var author models.Author
	err := r.db.QueryRow(query, req.Name, req.Bio, req.Country, req.BirthDate).Scan(&author.ID, &author.Name, &author.Bio, &author.Country, &author.BirthDate, &author.CreatedAt, &author.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &author, nil
}

func (r *AuthorRepository) Update(id int, req models.UpdateAuthorRequest) (*models.Author, error) {
	// Build dynamic update query
	query := `UPDATE authors SET `
	args := []interface{}{}
	argCount := 1

	if req.Name != "" {
		query += fmt.Sprintf("name = $%d, ", argCount)
		args = append(args, req.Name)
		argCount++
	}
	if req.Bio != "" {
		query += fmt.Sprintf("bio = $%d, ", argCount)
		args = append(args, req.Bio)
		argCount++
	}
	if req.Country != "" {
		query += fmt.Sprintf("country = $%d, ", argCount)
		args = append(args, req.Country)
		argCount++
	}
	if req.BirthDate != "" {
		query += fmt.Sprintf("birth_date = $%d, ", argCount)
		args = append(args, req.BirthDate)
		argCount++
	}

	if len(args) == 0 {
		return r.GetByID(id)
	}

	// Remove trailing comma and space
	query = query[:len(query)-2]
	query += fmt.Sprintf(" WHERE id = $%d RETURNING id, name, bio, country, birth_date, created_at, updated_at", argCount)
	args = append(args, id)

	var author models.Author
	err := r.db.QueryRow(query, args...).Scan(&author.ID, &author.Name, &author.Bio, &author.Country, &author.BirthDate, &author.CreatedAt, &author.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("author not found")
	}
	if err != nil {
		return nil, err
	}
	return &author, nil
}

func (r *AuthorRepository) Delete(id int) error {
	query := `DELETE FROM authors WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("author not found")
	}
	return nil
}
