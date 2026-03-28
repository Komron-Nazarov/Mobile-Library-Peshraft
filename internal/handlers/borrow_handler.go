package handlers

import (
	"net/http"
	"strconv"

	"mobile-library/internal/services"

	"github.com/gin-gonic/gin"
)

type BorrowHandler struct {
	service *services.BorrowService
}

func NewBorrowHandler(s *services.BorrowService) *BorrowHandler {
	return &BorrowHandler{service: s}
}

func (h *BorrowHandler) BorrowBook(c *gin.Context) {
	userID := c.GetUint("userID")
	bookID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	borrow, err := h.service.BorrowBook(userID, uint(bookID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Book borrowed", "borrow": borrow})
}

func (h *BorrowHandler) ReturnBook(c *gin.Context) {
	userID := c.GetUint("userID")
	bookID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	borrow, err := h.service.ReturnBook(userID, uint(bookID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Book returned", "borrow": borrow})
}
