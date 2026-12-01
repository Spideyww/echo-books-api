package handlers

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/labstack/echo/v4"
)

// Book is one entry in the library.
type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Read   bool   `json:"read"`
}

// BookStore keeps books in memory.
type BookStore struct {
	mu     sync.Mutex
	books  map[int]Book
	nextID int
}

func NewBookStore() *BookStore {
	return &BookStore{
		books:  make(map[int]Book),
		nextID: 1,
	}
}

// CreateBook handles POST /books
func (s *BookStore) CreateBook(c echo.Context) error {
	var in Book
	if err := c.Bind(&in); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid body"})
	}

	s.mu.Lock()
	in.ID = s.nextID
	s.nextID++
	s.books[in.ID] = in
	s.mu.Unlock()

	return c.JSON(http.StatusCreated, in)
}

// GetBooks handles GET /books
func (s *BookStore) GetBooks(c echo.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	list := make([]Book, 0, len(s.books))
	for _, b := range s.books {
		list = append(list, b)
	}
	return c.JSON(http.StatusOK, list)
}

// GetBook handles GET /books/:id
func (s *BookStore) GetBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid id"})
	}

	s.mu.Lock()
	book, ok := s.books[id]
	s.mu.Unlock()

	if !ok {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
	}
	return c.JSON(http.StatusOK, book)
}

// UpdateBook handles PUT /books/:id
func (s *BookStore) UpdateBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid id"})
	}

	var in Book
	if err := c.Bind(&in); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid body"})
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.books[id]; !ok {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
	}
	in.ID = id
	s.books[id] = in
	return c.JSON(http.StatusOK, in)
}

// DeleteBook handles DELETE /books/:id
func (s *BookStore) DeleteBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid id"})
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.books[id]; !ok {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
	}
	delete(s.books, id)
	return c.NoContent(http.StatusNoContent)
}
