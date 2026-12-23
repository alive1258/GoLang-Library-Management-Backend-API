package members

import "time"

type Member struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	MemberCode      string    `json:"member_code"`
	Phone           string    `json:"phone,omitempty"`
	Address         string    `json:"address,omitempty"`
	MembershipStart time.Time `json:"membership_start"`
	MembershipEnd   *time.Time `json:"membership_end,omitempty"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}