package handlers

import (
	"net/http"
	"strconv"

	"github.com/dsapoetra/aws-learn-postgre/models"
	"github.com/dsapoetra/aws-learn-postgre/repository"
	"github.com/labstack/echo/v4"
)

type AuthorHandler struct {
	repo *repository.AuthorRepository
}

func NewAuthorHandler(repo *repository.AuthorRepository) *AuthorHandler {
	return &AuthorHandler{repo: repo}
}

// GetAllAuthors godoc
// @Summary Get all authors
// @Description Retrieve a list of all authors
// @Tags authors
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Authors retrieved successfully"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /authors [get]
func (h *AuthorHandler) GetAllAuthors(c echo.Context) error {
	authors, err := h.repo.GetAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    authors,
		"message": "Authors retrieved successfully",
	})
}

// GetAuthorByID godoc
// @Summary Get author by ID
// @Description Retrieve a specific author by their ID
// @Tags authors
// @Accept json
// @Produce json
// @Param id path int true "Author ID"
// @Success 200 {object} map[string]interface{} "Author retrieved successfully"
// @Failure 400 {object} map[string]string "Invalid author ID"
// @Failure 404 {object} map[string]string "Author not found"
// @Router /authors/{id} [get]
func (h *AuthorHandler) GetAuthorByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid author ID"})
	}

	author, err := h.repo.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    author,
		"message": "Author retrieved successfully",
	})
}

// CreateAuthor godoc
// @Summary Create a new author
// @Description Create a new author with the provided information
// @Tags authors
// @Accept json
// @Produce json
// @Param author body models.CreateAuthorRequest true "Author information"
// @Success 201 {object} map[string]interface{} "Author created successfully"
// @Failure 400 {object} map[string]string "Invalid request body"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /authors [post]
func (h *AuthorHandler) CreateAuthor(c echo.Context) error {
	var req models.CreateAuthorRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	author, err := h.repo.Create(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{
		"data":    author,
		"message": "Author created successfully",
	})
}

// UpdateAuthor godoc
// @Summary Update an author
// @Description Update an existing author's information
// @Tags authors
// @Accept json
// @Produce json
// @Param id path int true "Author ID"
// @Param author body models.UpdateAuthorRequest true "Updated author information"
// @Success 200 {object} map[string]interface{} "Author updated successfully"
// @Failure 400 {object} map[string]string "Invalid request"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /authors/{id} [put]
func (h *AuthorHandler) UpdateAuthor(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid author ID"})
	}

	var req models.UpdateAuthorRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	author, err := h.repo.Update(id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":    author,
		"message": "Author updated successfully",
	})
}

// DeleteAuthor godoc
// @Summary Delete an author
// @Description Delete an author by their ID
// @Tags authors
// @Accept json
// @Produce json
// @Param id path int true "Author ID"
// @Success 200 {object} map[string]string "Author deleted successfully"
// @Failure 400 {object} map[string]string "Invalid author ID"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /authors/{id} [delete]
func (h *AuthorHandler) DeleteAuthor(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid author ID"})
	}

	if err := h.repo.Delete(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Author deleted successfully"})
}
