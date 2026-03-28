package models

import "time"

type BorrowStatus string

const (
	BorrowActive   BorrowStatus = "active"
	BorrowReturned BorrowStatus = "returned"
	BorrowOverdue  BorrowStatus = "overdue"
)

type Borrow struct {
	ID         uint         `json:"id"`
	UserID     uint         `json:"user_id"`
	BookID     uint         `json:"book_id"`
	BorrowDate time.Time    `json:"borrow_date"`
	DueDate    time.Time    `json:"due_date"`
	ReturnDate *time.Time   `json:"return_date"`
	Status     BorrowStatus `json:"status"`
	CreatedAt  time.Time    `json:"created_at"`
}

type OverdueBorrow struct {
	ID     uint
	UserID uint
	Title  string
}

type BorrowResponse struct {
	ID        uint         `json:"id"`
	BookTitle string       `json:"book_title"`
	DueDate   string       `json:"due_date"`
	Status    BorrowStatus `json:"status"`
}

type BorrowHistoryRecord struct {
	Borrow Borrow
	Book   Book
}

func (b *Borrow) ToResponse(title string) BorrowResponse {
	return BorrowResponse{
		ID: b.ID, BookTitle: title,
		DueDate: b.DueDate.Format("2006-01-02"),
		Status:  b.Status,
	}
}
