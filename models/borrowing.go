package models

import "time"

type Borrowing struct {
	ID         int        `json:"id" db:"id"`
	BookID     int        `json:"book_id" db:"book_id"`
	MemberID   int        `json:"member_id" db:"member_id"`
	BorrowDate time.Time  `json:"borrow_date" db:"borrow_date"`
	DueDate    time.Time  `json:"due_date" db:"due_date"`
	ReturnDate *time.Time `json:"return_date,omitempty" db:"return_date"`
	Status     string     `json:"status" db:"status"` // borrowed, returned, overdue
	Fine       float64    `json:"fine" db:"fine"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
}

type BorrowingWithDetails struct {
	Borrowing
	BookTitle      string `json:"book_title" db:"book_title"`
	MemberName     string `json:"member_name" db:"member_name"`
	MemberEmail    string `json:"member_email" db:"member_email"`
	MembershipID   string `json:"membership_id" db:"membership_id"`
}

type CreateBorrowingRequest struct {
	BookID   int `json:"book_id" validate:"required"`
	MemberID int `json:"member_id" validate:"required"`
}

type ReturnBookRequest struct {
	BorrowingID int `json:"borrowing_id" validate:"required"`
}
