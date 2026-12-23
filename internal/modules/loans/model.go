package loans

import "time"

type Loan struct {
	ID         string     `json:"id"`
	MemberID   string     `json:"member_id"`
	BookCopyID string     `json:"book_copy_id"`
	IssuedBy   string     `json:"issued_by"`
	ReturnedTo *string    `json:"returned_to,omitempty"`
	BorrowedAt time.Time  `json:"borrowed_at"`
	DueAt      time.Time  `json:"due_at"`
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
}