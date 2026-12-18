# Assignment 1 – Go Basics

**Name:** Ruzimukhammad Abishov  
**Group:** SE-2501

## About the project

This is my Assignment 1 for Advanced Programming 1. The project is written in Go and contains four packages: Library, Shapes, Company and Bank.

### 1. Library

The Library package allows users to add books, borrow books, return books and list available books.

**Sample session:**

```text
=== Library ===
1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back

Choose: 1
ID: B1
Title: Go Programming
Author: John
Book added.

Choose: 1
ID: B1
Title: Go Basics
Author: Alex
Error: book with ID B1 already exists

Choose: 2
ID: X9
Error: book X9 not found
```

### 2. Shapes

The Shapes package uses the Shape interface to calculate the area and perimeter of Rectangle, Circle, Square and Triangle.

**Sample output:**

```text
Rectangle    area: 12.00   perimeter: 14.00
Circle       area: 3.14    perimeter: 6.28
Square       area: 4.00    perimeter: 8.00
Triangle     area: 6.00    perimeter: 12.00
```

### 3. Company

The Company package stores full-time and part-time employees using the Employee interface.

**Sample output:**

```text
=== Company Employees ===
ID: 1 | Name: Ali | Type: Full-time | Monthly Salary: 300000.00
ID: 2 | Name: Ayan | Type: Part-time | Total Salary: 160000.00
```

### 4. Bank

The Bank package simulates a bank account. Users can deposit money, withdraw money, check the balance and view transaction history.

**Sample session:**

```text
=== Bank Account ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back

Choose: 1
Amount: 5000
Deposit successful.

Choose: 2
Amount: 2000
Withdrawal successful.

Choose: 3
Current balance: 13000.00

Choose: 4
=== Transaction History ===
1. Deposit: 5000.00
2. Withdraw: 2000.00
```

## Project structure

```text
assignment1/
├── bank/
│   ├── bank.go
│   └── bank_test.go
├── company/
│   ├── company.go
│   └── company_test.go
├── library/
│   ├── library.go
│   ├── menu.go
│   └── library_test.go
├── shapes/
│   ├── shapes.go
│   └── shapes_test.go
├── main.go
├── go.mod
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## How to run

Open the project folder in VS Code and run:

```bash
go run .
```

To check the project:

```bash
go build ./...
go vet ./...
go test ./...
```

## Testing

Automated tests were written for all four packages. All tests passed successfully.