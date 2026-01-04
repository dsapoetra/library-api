package repository

import (
	"database/sql"
	"fmt"

	"github.com/dsapoetra/aws-learn-postgre/models"
)

type MemberRepository struct {
	db *sql.DB
}

func NewMemberRepository(db *sql.DB) *MemberRepository {
	return &MemberRepository{db: db}
}

func (r *MemberRepository) GetAll() ([]models.Member, error) {
	query := `SELECT id, first_name, last_name, email, phone, address, membership_id, join_date, status, created_at, updated_at FROM members ORDER BY last_name, first_name`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.Member
	for rows.Next() {
		var member models.Member
		if err := rows.Scan(&member.ID, &member.FirstName, &member.LastName, &member.Email,
			&member.Phone, &member.Address, &member.MembershipID, &member.JoinDate,
			&member.Status, &member.CreatedAt, &member.UpdatedAt); err != nil {
			return nil, err
		}
		members = append(members, member)
	}
	return members, nil
}

func (r *MemberRepository) GetByID(id int) (*models.Member, error) {
	query := `SELECT id, first_name, last_name, email, phone, address, membership_id, join_date, status, created_at, updated_at FROM members WHERE id = $1`
	var member models.Member
	err := r.db.QueryRow(query, id).Scan(&member.ID, &member.FirstName, &member.LastName,
		&member.Email, &member.Phone, &member.Address, &member.MembershipID, &member.JoinDate,
		&member.Status, &member.CreatedAt, &member.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("member not found")
	}
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *MemberRepository) Create(req models.CreateMemberRequest) (*models.Member, error) {
	// Generate membership ID
	var count int
	r.db.QueryRow("SELECT COUNT(*) FROM members").Scan(&count)
	membershipID := fmt.Sprintf("MEM%03d", count+1)

	query := `
		INSERT INTO members (first_name, last_name, email, phone, address, membership_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, first_name, last_name, email, phone, address, membership_id, join_date, status, created_at, updated_at`

	var member models.Member
	err := r.db.QueryRow(query, req.FirstName, req.LastName, req.Email, req.Phone,
		req.Address, membershipID).Scan(&member.ID, &member.FirstName, &member.LastName,
		&member.Email, &member.Phone, &member.Address, &member.MembershipID, &member.JoinDate,
		&member.Status, &member.CreatedAt, &member.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *MemberRepository) Update(id int, req models.UpdateMemberRequest) (*models.Member, error) {
	query := `UPDATE members SET `
	args := []interface{}{}
	argCount := 1

	if req.FirstName != "" {
		query += fmt.Sprintf("first_name = $%d, ", argCount)
		args = append(args, req.FirstName)
		argCount++
	}
	if req.LastName != "" {
		query += fmt.Sprintf("last_name = $%d, ", argCount)
		args = append(args, req.LastName)
		argCount++
	}
	if req.Email != "" {
		query += fmt.Sprintf("email = $%d, ", argCount)
		args = append(args, req.Email)
		argCount++
	}
	if req.Phone != "" {
		query += fmt.Sprintf("phone = $%d, ", argCount)
		args = append(args, req.Phone)
		argCount++
	}
	if req.Address != "" {
		query += fmt.Sprintf("address = $%d, ", argCount)
		args = append(args, req.Address)
		argCount++
	}
	if req.Status != "" {
		query += fmt.Sprintf("status = $%d, ", argCount)
		args = append(args, req.Status)
		argCount++
	}

	if len(args) == 0 {
		return r.GetByID(id)
	}

	query = query[:len(query)-2]
	query += fmt.Sprintf(" WHERE id = $%d RETURNING id, first_name, last_name, email, phone, address, membership_id, join_date, status, created_at, updated_at", argCount)
	args = append(args, id)

	var member models.Member
	err := r.db.QueryRow(query, args...).Scan(&member.ID, &member.FirstName, &member.LastName,
		&member.Email, &member.Phone, &member.Address, &member.MembershipID, &member.JoinDate,
		&member.Status, &member.CreatedAt, &member.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("member not found")
	}
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *MemberRepository) Delete(id int) error {
	query := `DELETE FROM members WHERE id = $1`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("member not found")
	}
	return nil
}
