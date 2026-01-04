package handlers

import (
	"net/http"
	"strconv"

	"github.com/dsapoetra/aws-learn-postgre/models"
	"github.com/dsapoetra/aws-learn-postgre/repository"
	"github.com/labstack/echo/v4"
)

type BorrowingHandler struct {
	repo *repository.BorrowingRepository
}

func NewBorrowingHandler(repo *repository.BorrowingRepository) *BorrowingHandler {
	return &BorrowingHandler{repo: repo}
}

// GetAllBorrowings godoc
// @Summary Get all borrowings
// @Description Retrieve a list of all book borrowing records with details
// @Tags borrowings
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Borrowings retrieved successfully"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /borrowings [get]
func (h *BorrowingHandler) GetAllBorrowings(c echo.Context) error {
	borrowings, err := h.repo.GetAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    borrowings,
		"message": "Borrowings retrieved successfully",
	})
}

// GetBorrowingByID godoc
// @Summary Get borrowing by ID
// @Description Retrieve a specific borrowing record by its ID
// @Tags borrowings
// @Accept json
// @Produce json
// @Param id path int true "Borrowing ID"
// @Success 200 {object} map[string]interface{} "Borrowing retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid borrowing ID"
// @Failure 404 {object} map[string]string "Borrowing not found"
// @Router /borrowings/{id} [get]
func (h *BorrowingHandler) GetBorrowingByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid borrowing ID"})
	}

	borrowing, err := h.repo.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    borrowing,
		"message": "Borrowing retrieved successfully",
	})
}

// GetBorrowingsByMember godoc
// @Summary Get borrowings by member
// @Description Retrieve all borrowing records for a specific member
// @Tags borrowings
// @Accept json
// @Produce json
// @Param memberID path int true "Member ID"
// @Success 200 {object} map[string]interface{} "Borrowings retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid member ID"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /borrowings/member/{memberID} [get]
func (h *BorrowingHandler) GetBorrowingsByMember(c echo.Context) error {
	memberID, err := strconv.Atoi(c.Param("memberID"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid member ID"})
	}

	borrowings, err := h.repo.GetByMemberID(memberID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    borrowings,
		"message": "Borrowings retrieved successfully",
	})
}

// BorrowBook godoc
// @Summary Borrow a book
// @Description Create a new borrowing record for a member borrowing a book
// @Tags borrowings
// @Accept json
// @Produce json
// @Param borrowing body models.CreateBorrowingRequest true "Borrowing information"
// @Success 201 {object} map[string]interface{} "Book borrowed successfully"
// @Failure 400 {object} map[string]string "Invalid request body"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /borrowings [post]
func (h *BorrowingHandler) BorrowBook(c echo.Context) error {
	var req models.CreateBorrowingRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	borrowing, err := h.repo.Create(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{
		"data":    borrowing,
		"message": "Book borrowed successfully",
	})
}

// ReturnBook godoc
// @Summary Return a borrowed book
// @Description Mark a borrowed book as returned and calculate any applicable fines
// @Tags borrowings
// @Accept json
// @Produce json
// @Param id path int true "Borrowing ID"
// @Success 200 {object} map[string]interface{} "Book returned successfully"
// @Failure 400 {object} map[string]string "Invalid borrowing ID"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /borrowings/{id}/return [put]
func (h *BorrowingHandler) ReturnBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid borrowing ID"})
	}

	borrowing, err := h.repo.ReturnBook(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    borrowing,
		"message": "Book returned successfully",
	})
}

// DeleteBorrowing godoc
// @Summary Delete a borrowing record
// @Description Delete a borrowing record by its ID
// @Tags borrowings
// @Accept json
// @Produce json
// @Param id path int true "Borrowing ID"
// @Success 200 {object} map[string]string "Borrowing deleted successfully"
// @Failure 400 {object} map[string]string "Invalid borrowing ID"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /borrowings/{id} [delete]
func (h *BorrowingHandler) DeleteBorrowing(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid borrowing ID"})
	}

	if err := h.repo.Delete(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Borrowing deleted successfully"})
}
