package categories

type CreateRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=150"`
	Description string `json:"description"`
}

type UpdateRequest struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1,max=150"`
	Description *string `json:"description,omitempty"`
}