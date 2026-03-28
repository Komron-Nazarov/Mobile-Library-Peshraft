package handlers

import (
	"net/http"
	"strconv"

	"mobile-library/internal/repositories"

	"github.com/gin-gonic/gin"
)

type FavoriteHandler struct {
	repo *repositories.FavoriteRepository
}

func NewFavoriteHandler(r *repositories.FavoriteRepository) *FavoriteHandler {
	return &FavoriteHandler{repo: r}
}

func (h *FavoriteHandler) Add(c *gin.Context) {
	userID := c.GetUint("userID")
	bookID, err := strconv.ParseUint(c.Param("book_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}
	if err := h.repo.Add(userID, uint(bookID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Added to favorites"})
}

func (h *FavoriteHandler) Remove(c *gin.Context) {
	userID := c.GetUint("userID")
	bookID, err := strconv.ParseUint(c.Param("book_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}
	if err := h.repo.Remove(userID, uint(bookID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Removed from favorites"})
}

func (h *FavoriteHandler) List(c *gin.Context) {
	userID := c.GetUint("userID")
	items, err := h.repo.GetByUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"favorites": items})
}
