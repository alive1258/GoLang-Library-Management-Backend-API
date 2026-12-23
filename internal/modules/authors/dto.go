package authors

type CreateRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
	Bio  string `json:"bio"`
}

type UpdateRequest struct {
	Name *string `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Bio  *string `json:"bio,omitempty"`
}