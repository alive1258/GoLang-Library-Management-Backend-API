package books

import (
	"strconv"

	"library-management-api/internal/platform/response"
	"library-management-api/internal/platform/validator"
	"library-management-api/internal/shared/pagination"

	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Create(c echo.Context) error {
	var req CreateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	book, err := h.svc.Create(c.Request().Context(), req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Book created successfully", book)
}

func (h *Handler) Search(c echo.Context) error {
	p := pagination.FromContext(c)

	filter := SearchFilter{
		Search:     c.QueryParam("search"),
		CategoryID: c.QueryParam("category_id"),
		AuthorID:   c.QueryParam("author_id"),
		SortBy:     c.QueryParam("sort_by"),
		Order:      c.QueryParam("order"),
		Limit:      p.Limit,
		Offset:     p.Offset(),
	}
	if av := c.QueryParam("available"); av != "" {
		b, _ := strconv.ParseBool(av)
		filter.Available = &b
	}

	list, total, err := h.svc.Search(c.Request().Context(), filter)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Books retrieved successfully", list, pagination.BuildMeta(p, total))
}

func (h *Handler) Get(c echo.Context) error {
	book, err := h.svc.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Book retrieved successfully", book)
}

func (h *Handler) Update(c echo.Context) error {
	var req UpdateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	book, err := h.svc.Update(c.Request().Context(), c.Param("id"), req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Book updated successfully", book)
}

func (h *Handler) Delete(c echo.Context) error {
	if err := h.svc.Delete(c.Request().Context(), c.Param("id")); err != nil {
		return response.Error(c, err)
	}
	return response.NoContent(c)
}

func (h *Handler) ListCopies(c echo.Context) error {
	copies, err := h.svc.ListCopies(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Book copies retrieved successfully", copies)
}

type AddCopiesRequest struct {
	Count int `json:"count" validate:"required,min=1,max=100"`
}

func (h *Handler) AddCopies(c echo.Context) error {
	var req AddCopiesRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	if err := h.svc.AddCopies(c.Request().Context(), c.Param("id"), req.Count); err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Copies added successfully", nil)
}

func (h *Handler) Availability(c echo.Context) error {
	book, err := h.svc.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Availability retrieved", map[string]any{
		"book_id":          book.ID,
		"title":            book.Title,
		"total_copies":     book.TotalCopies,
		"available_copies": book.AvailableCopies,
	})
}