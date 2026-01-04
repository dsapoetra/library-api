package models

import "time"

type Book struct {
	ID              int       `json:"id" db:"id"`
	Title           string    `json:"title" db:"title"`
	ISBN            string    `json:"isbn" db:"isbn"`
	AuthorID        int       `json:"author_id" db:"author_id"`
	PublicationYear int       `json:"publication_year" db:"publication_year"`
	Genre           string    `json:"genre" db:"genre"`
	TotalCopies     int       `json:"total_copies" db:"total_copies"`
	AvailableCopies int       `json:"available_copies" db:"available_copies"`
	Description     string    `json:"description" db:"description"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

type BookWithAuthor struct {
	Book
	AuthorName string `json:"author_name" db:"author_name"`
}

type CreateBookRequest struct {
	Title           string `json:"title" validate:"required"`
	ISBN            string `json:"isbn" validate:"required"`
	AuthorID        int    `json:"author_id" validate:"required"`
	PublicationYear int    `json:"publication_year" validate:"required"`
	Genre           string `json:"genre"`
	TotalCopies     int    `json:"total_copies" validate:"required,min=1"`
	Description     string `json:"description"`
}

type UpdateBookRequest struct {
	Title           string `json:"title"`
	ISBN            string `json:"isbn"`
	AuthorID        int    `json:"author_id"`
	PublicationYear int    `json:"publication_year"`
	Genre           string `json:"genre"`
	TotalCopies     int    `json:"total_copies"`
	Description     string `json:"description"`
}
