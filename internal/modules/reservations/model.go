package reservations

import "time"

type Reservation struct {
	ID         string     `json:"id"`
	MemberID   string     `json:"member_id"`
	BookID     string     `json:"book_id"`
	Status     string     `json:"status"`
	ReservedAt time.Time  `json:"reserved_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}