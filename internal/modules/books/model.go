package books

import "time"

type Book struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	ISBN            string    `json:"isbn,omitempty"`
	Description     string    `json:"description,omitempty"`
	CategoryID      *string   `json:"category_id,omitempty"`
	PublisherID     *string   `json:"publisher_id,omitempty"`
	PublicationYear *int      `json:"publication_year,omitempty"`
	Language        string    `json:"language,omitempty"`
	AuthorIDs       []string  `json:"author_ids,omitempty"`
	AvailableCopies int       `json:"available_copies"`
	TotalCopies     int       `json:"total_copies"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type BookCopy struct {
	ID        string    `json:"id"`
	BookID    string    `json:"book_id"`
	Barcode   string    `json:"barcode"`
	Status    string    `json:"status"`
	Condition string    `json:"condition"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}