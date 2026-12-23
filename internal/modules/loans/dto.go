package loans

type IssueRequest struct {
	MemberID   string `json:"member_id" validate:"required,uuid"`
	BookCopyID string `json:"book_copy_id" validate:"required,uuid"`
}

type ReturnResult struct {
	Loan        Loan    `json:"loan"`
	OverdueDays int     `json:"overdue_days"`
	FineAmount  float64 `json:"fine_amount"`
	FineID      *string `json:"fine_id,omitempty"`
}