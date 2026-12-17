# DECISIONS

## 1. Library

I used a map to store books because each book has its own ID. This makes it easier to find a book.

I tested adding, borrowing and returning a book. Everything worked correctly. When I borrowed a book, it disappeared from the available books list. After returning it, the book appeared again.

## 2. Shapes

I used the Shape interface for different geometric shapes. Each shape has its own Area() and Perimeter() methods.

I tested Rectangle, Circle, Square and Triangle. The 3-4-5 triangle returned area 6.00 and perimeter 12.00.

## 3. Company

I used an Employee interface for different employee types. Full-time and part-time employees have different salary calculations.

I also used a map to store employees by ID.

## 4. Bank

I used a BankAccount struct to store account information and balance. Transactions are stored in a slice.

I tested Deposit and Withdraw. After depositing 5000 and withdrawing 2000, the balance became 13000.

## 5. Code review and testing

I checked my project myself.

- The program starts with `go run .`.
- Library book operations work correctly.
- Shapes calculations give the expected results.
- Bank balance and transaction history work correctly.
- `go build ./...` and `go vet ./...` completed without errors.

The clearest name for me is `GetBalance()` because it clearly explains what the function returns.

One less clear name is `e` in the employee code. A name like `employee` would be easier to understand.

## 6. What I would improve

I would add more automated tests for the Library, Company and Bank packages. I would also improve input validation in the menus.