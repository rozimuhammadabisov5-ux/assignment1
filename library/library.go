package library

import "fmt"

// Book represents a book in the library.
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library stores books using their IDs.
type Library struct {
	Books map[string]Book
}

// NewLibrary creates a new library.
func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

// AddBook adds a new book to the library.
func (l *Library) AddBook(b Book) error {
	if _, exists := l.Books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}

	l.Books[b.ID] = b
	return nil
}

// BorrowBook marks a book as borrowed.
func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}

	book.IsBorrowed = true
	l.Books[id] = book

	return nil
}

// ReturnBook returns a borrowed book.
func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}

	book.IsBorrowed = false
	l.Books[id] = book

	return nil
}

// ListAvailableBooks returns all available books.
func (l *Library) ListAvailableBooks() []Book {
	var available []Book

	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}

	return available
}
