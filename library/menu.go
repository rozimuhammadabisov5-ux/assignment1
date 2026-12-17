package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RunMenu() {
	lib := NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("ID: ")
			id, _ := reader.ReadString('\n')

			fmt.Print("Title: ")
			title, _ := reader.ReadString('\n')

			fmt.Print("Author: ")
			author, _ := reader.ReadString('\n')

			book := Book{
				ID:     strings.TrimSpace(id),
				Title:  strings.TrimSpace(title),
				Author: strings.TrimSpace(author),
			}

			err := lib.AddBook(book)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			id, _ := reader.ReadString('\n')

			err := lib.BorrowBook(strings.TrimSpace(id))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			id, _ := reader.ReadString('\n')

			err := lib.ReturnBook(strings.TrimSpace(id))
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			}

			for _, book := range books {
				fmt.Printf("ID: %s | Title: %s | Author: %s\n",
					book.ID, book.Title, book.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}
