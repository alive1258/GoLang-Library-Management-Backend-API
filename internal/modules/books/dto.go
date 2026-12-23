package books

type CreateRequest struct {
	Title           string   `json:"title" validate:"required,min=1,max=255"`
	ISBN            string   `json:"isbn" validate:"omitempty,max=20"`
	Description     string   `json:"description"`
	CategoryID      *string  `json:"category_id"`
	PublisherID     *string  `json:"publisher_id"`
	PublicationYear *int     `json:"publication_year"`
	Language        string   `json:"language"`
	AuthorIDs       []string `json:"author_ids"`
	InitialCopies   int      `json:"initial_copies" validate:"min=0,max=1000"`
}

type UpdateRequest struct {
	Title           *string  `json:"title,omitempty" validate:"omitempty,min=1,max=255"`
	ISBN            *string  `json:"isbn,omitempty"`
	Description     *string  `json:"description,omitempty"`
	CategoryID      *string  `json:"category_id,omitempty"`
	PublisherID     *string  `json:"publisher_id,omitempty"`
	PublicationYear *int     `json:"publication_year,omitempty"`
	Language        *string  `json:"language,omitempty"`
	AuthorIDs       []string `json:"author_ids,omitempty"`
}

type SearchFilter struct {
	Search     string
	CategoryID string
	AuthorID   string
	Available  *bool
	SortBy     string
	Order      string
	Limit      int
	Offset     int
}