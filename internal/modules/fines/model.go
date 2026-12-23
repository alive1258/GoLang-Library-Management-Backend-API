package fines

import "time"

type Fine struct {
	ID         string    `json:"id"`
	LoanID     string    `json:"loan_id"`
	MemberID   string    `json:"member_id"`
	Amount     float64   `json:"amount"`
	PaidAmount float64   `json:"paid_amount"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type Payment struct {
	ID     string    `json:"id"`
	FineID string    `json:"fine_id"`
	Amount float64   `json:"amount"`
	PaidBy *string   `json:"paid_by,omitempty"`
	PaidAt time.Time `json:"paid_at"`
	Note   string    `json:"note,omitempty"`
}