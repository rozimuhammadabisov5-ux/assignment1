
package library

import "testing"

func TestAddBook(t *testing.T) {
	lib := NewLibrary()

	book := Book{
		ID:     "101",
		Title:  "Go Programming",
		Author: "John",
	}

	err := lib.AddBook(book)

	if err != nil {
		t.Fatalf("AddBook failed: %v", err)
	}

	if len(lib.Books) != 1 {
		t.Errorf("Expected 1 book, got %d", len(lib.Books))
	}
}

func TestAddDuplicateBook(t *testing.T) {
	lib := NewLibrary()

	book := Book{ID: "101", Title: "Go", Author: "John"}

	lib.AddBook(book)
	err := lib.AddBook(book)

	if err == nil {
		t.Error("Expected error for duplicate book")
	}
}

func TestBorrowAndReturnBook(t *testing.T) {
	lib := NewLibrary()

	book := Book{ID: "101", Title: "Go", Author: "John"}
	lib.AddBook(book)

	err := lib.BorrowBook("101")
	if err != nil {
		t.Fatalf("BorrowBook failed: %v", err)
	}

	if !lib.Books["101"].IsBorrowed {
		t.Error("Book should be borrowed")
	}

	err = lib.ReturnBook("101")
	if err != nil {
		t.Fatalf("ReturnBook failed: %v", err)
	}

	if lib.Books["101"].IsBorrowed {
		t.Error("Book should be available")
	}
}

func TestBorrowMissingBook(t *testing.T) {
	lib := NewLibrary()

	err := lib.BorrowBook("999")

	if err == nil {
		t.Error("Expected error for missing book")
	}
}

func TestListAvailableBooks(t *testing.T) {
	lib := NewLibrary()

	lib.AddBook(Book{ID: "101", Title: "Go"})
	lib.AddBook(Book{ID: "102", Title: "Java"})

	lib.BorrowBook("102")

	books := lib.ListAvailableBooks()

	if len(books) != 1 {
		t.Errorf("Expected 1 available book, got %d", len(books))
	}

	if books[0].ID != "101" {
		t.Errorf("Expected book ID 101, got %s", books[0].ID)
	}
}
