package reservations

type CreateRequest struct {
	MemberID string `json:"member_id" validate:"required,uuid"`
	BookID   string `json:"book_id" validate:"required,uuid"`
}