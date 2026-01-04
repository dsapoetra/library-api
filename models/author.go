package models

import "time"

type Author struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Bio       string    `json:"bio" db:"bio"`
	Country   string    `json:"country" db:"country"`
	BirthDate time.Time `json:"birth_date" db:"birth_date"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type CreateAuthorRequest struct {
	Name      string `json:"name" validate:"required"`
	Bio       string `json:"bio"`
	Country   string `json:"country"`
	BirthDate string `json:"birth_date" validate:"required"`
}

type UpdateAuthorRequest struct {
	Name      string `json:"name"`
	Bio       string `json:"bio"`
	Country   string `json:"country"`
	BirthDate string `json:"birth_date"`
}
