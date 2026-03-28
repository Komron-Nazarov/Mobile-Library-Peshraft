package services

import (
	"fmt"
	"mobile-library/internal/models"
	"mobile-library/internal/repositories"
)

type BookService struct {
	bookRepo *repositories.BookRepository
}

func NewBookService(bookRepo *repositories.BookRepository) *BookService {
	return &BookService{bookRepo: bookRepo}
}

func (s *BookService) GetAll(page, pageSize int) ([]models.BookResponse, int, error) {
	books, total, err := s.bookRepo.FindAll(page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch books: %w", err)
	}

	responses := make([]models.BookResponse, len(books))
	for i, b := range books {
		responses[i] = b.ToResponse()
	}
	return responses, total, nil
}

func (s *BookService) GetByID(id uint) (*models.BookResponse, error) {
	book, err := s.bookRepo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("book not found: %w", err)
	}

	resp := book.ToResponse()
	return &resp, nil
}

func (s *BookService) Search(params models.BookSearchParams) ([]models.BookResponse, int, error) {
	books, total, err := s.bookRepo.Search(params)
	if err != nil {
		return nil, 0, fmt.Errorf("search failed: %w", err)
	}

	responses := make([]models.BookResponse, len(books))
	for i, b := range books {
		responses[i] = b.ToResponse()
	}
	return responses, total, nil
}
