package handlers

import (
	"net/http"
	"strconv"

	"github.com/dsapoetra/aws-learn-postgre/models"
	"github.com/dsapoetra/aws-learn-postgre/repository"
	"github.com/labstack/echo/v4"
)

type MemberHandler struct {
	repo *repository.MemberRepository
}

func NewMemberHandler(repo *repository.MemberRepository) *MemberHandler {
	return &MemberHandler{repo: repo}
}

// GetAllMembers godoc
// @Summary Get all members
// @Description Retrieve a list of all library members
// @Tags members
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Members retrieved successfully"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /members [get]
func (h *MemberHandler) GetAllMembers(c echo.Context) error {
	members, err := h.repo.GetAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    members,
		"message": "Members retrieved successfully",
	})
}

// GetMemberByID godoc
// @Summary Get member by ID
// @Description Retrieve a specific member by their ID
// @Tags members
// @Accept json
// @Produce json
// @Param id path int true "Member ID"
// @Success 200 {object} map[string]interface{} "Member retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid member ID"
// @Failure 404 {object} map[string]string "Member not found"
// @Router /members/{id} [get]
func (h *MemberHandler) GetMemberByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid member ID"})
	}

	member, err := h.repo.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    member,
		"message": "Member retrieved successfully",
	})
}

// CreateMember godoc
// @Summary Create a new member
// @Description Create a new library member with the provided information
// @Tags members
// @Accept json
// @Produce json
// @Param member body models.CreateMemberRequest true "Member information"
// @Success 201 {object} map[string]interface{} "Member created successfully"
// @Failure 400 {object} map[string]string "Invalid request body"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /members [post]
func (h *MemberHandler) CreateMember(c echo.Context) error {
	var req models.CreateMemberRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	member, err := h.repo.Create(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{
		"data":    member,
		"message": "Member created successfully",
	})
}

// UpdateMember godoc
// @Summary Update a member
// @Description Update an existing member's information
// @Tags members
// @Accept json
// @Produce json
// @Param id path int true "Member ID"
// @Param member body models.UpdateMemberRequest true "Updated member information"
// @Success 200 {object} map[string]interface{} "Member updated successfully"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /members/{id} [put]
func (h *MemberHandler) UpdateMember(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid member ID"})
	}

	var req models.UpdateMemberRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	member, err := h.repo.Update(id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    member,
		"message": "Member updated successfully",
	})
}

// DeleteMember godoc
// @Summary Delete a member
// @Description Delete a member by their ID
// @Tags members
// @Accept json
// @Produce json
// @Param id path int true "Member ID"
// @Success 200 {object} map[string]string "Member deleted successfully"
// @Failure 400 {object} map[string]string "Invalid member ID"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /members/{id} [delete]
func (h *MemberHandler) DeleteMember(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid member ID"})
	}

	if err := h.repo.Delete(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Member deleted successfully"})
}
