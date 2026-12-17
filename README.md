# Assignment 1 – Go Basics

**Name:** Ruzimukhammad Abishov  
**Group:** SE-2501

## About the project

This is my first assignment in Go. The project has four parts:

- **Library** – add, borrow and return books.
- **Shapes** – calculate area and perimeter of different shapes.
- **Company** – work with employees and their salaries.
- **Bank** – deposit, withdraw and check account balance.

## Project structure

```text
assignment1/
├── bank/
├── company/
├── library/
├── shapes/
├── main.go
└── go.mod
```

## How to run

Open the project folder in VS Code and run these commands:

```bash
go build ./...
go run .
```

## Main menu

After running the program, you can choose one of the four parts from the menu.

## Checks

I checked the project using:

```bash
gofmt -w main.go
go build ./...
go vet ./...
go test ./...
```

All commands completed without errors. 
Automated tests were written for all four packages.
All tests passed successfully.