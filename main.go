package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"assignment1/bank"
	"assignment1/company"
	"assignment1/library"
	"assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== ASSIGNMENT 1: GO BASICS ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			library.RunMenu()

		case "2":
			fmt.Println("\n=== Shapes ===")
			shapes.RunShapes()

		case "3":
			company.RunCompany()

		case "4":
			bank.RunBank()

		case "0":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}
