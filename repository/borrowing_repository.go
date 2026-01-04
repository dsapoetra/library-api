package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/dsapoetra/aws-learn-postgre/models"
)

type BorrowingRepository struct {
	db *sql.DB
}

func NewBorrowingRepository(db *sql.DB) *BorrowingRepository {
	return &BorrowingRepository{db: db}
}

func (r *BorrowingRepository) GetAll() ([]models.BorrowingWithDetails, error) {
	query := `
		SELECT br.id, br.book_id, br.member_id, br.borrow_date, br.due_date, br.return_date,
		       br.status, br.fine, br.created_at, br.updated_at,
		       b.title as book_title,
		       m.first_name || ' ' || m.last_name as member_name,
		       m.email as member_email,
		       m.membership_id
		FROM borrowings br
		JOIN books b ON br.book_id = b.id
		JOIN members m ON br.member_id = m.id
		ORDER BY br.borrow_date DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var borrowings []models.BorrowingWithDetails
	for rows.Next() {
		var borrowing models.BorrowingWithDetails
		if err := rows.Scan(&borrowing.ID, &borrowing.BookID, &borrowing.MemberID,
			&borrowing.BorrowDate, &borrowing.DueDate, &borrowing.ReturnDate, &borrowing.Status,
			&borrowing.Fine, &borrowing.CreatedAt, &borrowing.UpdatedAt, &borrowing.BookTitle,
			&borrowing.MemberName, &borrowing.MemberEmail, &borrowing.MembershipID); err != nil {
			return nil, err
		}
		borrowings = append(borrowings, borrowing)
	}
	return borrowings, nil
}

func (r *BorrowingRepository) GetByID(id int) (*models.BorrowingWithDetails, error) {
	query := `
		SELECT br.id, br.book_id, br.member_id, br.borrow_date, br.due_date, br.return_date,
		       br.status, br.fine, br.created_at, br.updated_at,
		       b.title as book_title,
		       m.first_name || ' ' || m.last_name as member_name,
		       m.email as member_email,
		       m.membership_id
		FROM borrowings br
		JOIN books b ON br.book_id = b.id
		JOIN members m ON br.member_id = m.id
		WHERE br.id = $1`

	var borrowing models.BorrowingWithDetails
	err := r.db.QueryRow(query, id).Scan(&borrowing.ID, &borrowing.BookID, &borrowing.MemberID,
		&borrowing.BorrowDate, &borrowing.DueDate, &borrowing.ReturnDate, &borrowing.Status,
		&borrowing.Fine, &borrowing.CreatedAt, &borrowing.UpdatedAt, &borrowing.BookTitle,
		&borrowing.MemberName, &borrowing.MemberEmail, &borrowing.MembershipID)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("borrowing not found")
	}
	if err != nil {
		return nil, err
	}
	return &borrowing, nil
}

func (r *BorrowingRepository) GetByMemberID(memberID int) ([]models.BorrowingWithDetails, error) {
	query := `
		SELECT br.id, br.book_id, br.member_id, br.borrow_date, br.due_date, br.return_date,
		       br.status, br.fine, br.created_at, br.updated_at,
		       b.title as book_title,
		       m.first_name || ' ' || m.last_name as member_name,
		       m.email as member_email,
		       m.membership_id
		FROM borrowings br
		JOIN books b ON br.book_id = b.id
		JOIN members m ON br.member_id = m.id
		WHERE br.member_id = $1
		ORDER BY br.borrow_date DESC`

	rows, err := r.db.Query(query, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var borrowings []models.BorrowingWithDetails
	for rows.Next() {
		var borrowing models.BorrowingWithDetails
		if err := rows.Scan(&borrowing.ID, &borrowing.BookID, &borrowing.MemberID,
			&borrowing.BorrowDate, &borrowing.DueDate, &borrowing.ReturnDate, &borrowing.Status,
			&borrowing.Fine, &borrowing.CreatedAt, &borrowing.UpdatedAt, &borrowing.BookTitle,
			&borrowing.MemberName, &borrowing.MemberEmail, &borrowing.MembershipID); err != nil {
			return nil, err
		}
		borrowings = append(borrowings, borrowing)
	}
	return borrowings, nil
}

func (r *BorrowingRepository) Create(req models.CreateBorrowingRequest) (*models.BorrowingWithDetails, error) {
	// Check if book is available
	var availableCopies int
	err := r.db.QueryRow("SELECT available_copies FROM books WHERE id = $1", req.BookID).Scan(&availableCopies)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("book not found")
		}
		return nil, err
	}

	if availableCopies <= 0 {
		return nil, fmt.Errorf("no available copies of this book")
	}

	// Check if member exists and is active
	var memberStatus string
	err = r.db.QueryRow("SELECT status FROM members WHERE id = $1", req.MemberID).Scan(&memberStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("member not found")
		}
		return nil, err
	}

	if memberStatus != "active" {
		return nil, fmt.Errorf("member is not active")
	}

	// Start transaction
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Create borrowing record (14 days loan period)
	dueDate := time.Now().Add(14 * 24 * time.Hour)
	query := `
		INSERT INTO borrowings (book_id, member_id, due_date)
		VALUES ($1, $2, $3)
		RETURNING id, book_id, member_id, borrow_date, due_date, return_date, status, fine, created_at, updated_at`

	var borrowing models.Borrowing
	err = tx.QueryRow(query, req.BookID, req.MemberID, dueDate).Scan(&borrowing.ID,
		&borrowing.BookID, &borrowing.MemberID, &borrowing.BorrowDate, &borrowing.DueDate,
		&borrowing.ReturnDate, &borrowing.Status, &borrowing.Fine, &borrowing.CreatedAt,
		&borrowing.UpdatedAt)

	if err != nil {
		return nil, err
	}

	// Update available copies
	_, err = tx.Exec("UPDATE books SET available_copies = available_copies - 1 WHERE id = $1", req.BookID)
	if err != nil {
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.GetByID(borrowing.ID)
}

func (r *BorrowingRepository) ReturnBook(borrowingID int) (*models.BorrowingWithDetails, error) {
	// Get borrowing details
	borrowing, err := r.GetByID(borrowingID)
	if err != nil {
		return nil, err
	}

	if borrowing.Status == "returned" {
		return nil, fmt.Errorf("book already returned")
	}

	// Start transaction
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Calculate fine if overdue (0.50 per day)
	returnDate := time.Now()
	var fine float64 = 0
	var status string = "returned"

	if returnDate.After(borrowing.DueDate) {
		overdueDays := int(returnDate.Sub(borrowing.DueDate).Hours() / 24)
		fine = float64(overdueDays) * 0.50
		status = "returned"
	}

	// Update borrowing record
	query := `
		UPDATE borrowings
		SET return_date = $1, status = $2, fine = $3
		WHERE id = $4`

	_, err = tx.Exec(query, returnDate, status, fine, borrowingID)
	if err != nil {
		return nil, err
	}

	// Update available copies
	_, err = tx.Exec("UPDATE books SET available_copies = available_copies + 1 WHERE id = $1", borrowing.BookID)
	if err != nil {
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.GetByID(borrowingID)
}

func (r *BorrowingRepository) Delete(id int) error {
	query := `DELETE FROM borrowings WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("borrowing not found")
	}
	return nil
}
