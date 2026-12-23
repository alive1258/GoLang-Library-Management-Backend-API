package members

type CreateRequest struct {
	UserID     string `json:"user_id" validate:"required,uuid"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
	MemberCode string `json:"member_code"`
}

type UpdateRequest struct {
	Phone   *string `json:"phone,omitempty"`
	Address *string `json:"address,omitempty"`
}

type StatusUpdateRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE SUSPENDED BLOCKED EXPIRED"`
}