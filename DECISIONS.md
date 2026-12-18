# DECISIONS – Assignment 1: Go Basics

**Name:** Ruzimukhammad Abishov  
**Group:** SE-2501  
**Course:** Advanced Programming 1  
**Reviewer:** Ramazan

## 1. Why does each collection fit its job?

In `library/library.go`, I used `map[string]Book` because every book has a unique ID. This makes it easy to find a book and check whether it exists. In `bank/bank.go`, I used `[]Transaction` because transactions are added one after another. A slice keeps their order and allows me to add new transactions using `append`. If I used a slice for books, finding a book by ID would require searching through the collection.

## 2. Which method must have a pointer receiver?

In `bank/bank.go`, the `Deposit()` method uses a pointer receiver: `func (b *BankAccount) Deposit(amount float64) error`. It needs to modify the original account balance and transaction history. With a value receiver, the method would work with a copy of the account, so changes would not affect the original account. I checked this by depositing money and then checking the balance. The same pointer receiver approach is used in `Withdraw()`.

## 3. How does ListEmployees print the right details?

In `company/company.go`, the `Company` struct stores employees in `map[uint64]Employee`. Both `FullTimeEmployee` and `PartTimeEmployee` implement the `Employee` interface through the `GetDetails() string` method. In `ListEmployees()`, I use a loop and call `employee.GetDetails()`. Go automatically calls the correct method depending on the actual employee type. This allows me to work with both employee types through one interface.

## 4. How would you list available books in the order they were added?

I would keep the `map[string]Book` in `library/library.go` for finding books by ID. I would also add a new field called `BookOrder []string` to the `Library` struct. In `AddBook()`, I would append each new book ID to this slice. Then `ListAvailableBooks()` would loop through `BookOrder`, get each book from the map and return only books that are not borrowed. This would preserve the order in which the books were added.

## 5. What did the reviewer find and what changed?

During the week 2 practice checkpoint on 18 December 2026, reviewer Ramazan checked my project. All four official checks passed: the main menu and `go vet`, Library error handling, the 3-4-5 triangle calculation and Bank edge cases. The requirements sweep also showed that all requirements were OK. The reviewer did not find any problems that needed changes in my Go code. I added the checkpoint results to this document and completed the project documentation.

---

# Week 2 Checkpoint – 18.12.2026

**Student:** Ruzimuhammad  
**Group:** SE-2501  
**Reviewer:** Ramazan

## Summary

- Ping-pong: answered 3 cards (2 correct, 1 partially correct, 0 incorrect).
- Sabotage: found the bug in 0:03 with no hints – Deposit loses its star.
- Change race: Hexagon – 3/3 tests in 0:07.
- Recall: 5 out of 5 answers about my code were correct.

## Official check (A1 handout)

| # | Check | Result |
|---|---|---|
| 1 | go run, menu, go vet | Passed |
| 2 | Library errors | Passed |
| 3 | Shapes 3-4-5 | Passed |
| 4 | Bank edge cases | Passed |

## Code naming review

**The clearest name:**

`ListAvailableBooks` — the name clearly explains that the function displays only available books.

**The least clear name:**

`e` — this name is not clear because it does not explain what the variable stores. `employee` would be easier to understand.

## Requirements sweep

| ID | Requirement | Result |
|---|---|---|
| P1 | Four lowercase packages; only main.go has package main | OK |
| P2 | go run . works and go vet ./... is clean | OK |
| L1 | Book has ID, Title, Author and IsBorrowed | OK |
| L2 | Library uses map[string]Book and NewLibrary() | OK |
| L3 | AddBook refuses duplicate IDs | OK |
| L4 | BorrowBook refuses missing or already borrowed books | OK |
| L5 | ReturnBook refuses missing or not borrowed books | OK |
| L6 | ListAvailableBooks shows only available books | OK |
| L7 | Library menu has Add, Borrow, Return, List and Back | OK |
| S1 | Shape interface has Area() and Perimeter() | OK |
| S2 | Rectangle, Circle, Square and Triangle implement Shape; Triangle uses Heron's formula | OK |
| S3 | One []Shape loop prints type, area and perimeter with 2 decimals | OK |
| C1 | Employee interface has GetDetails() string | OK |
| C2 | FullTimeEmployee and PartTimeEmployee implement Employee | OK |
| C3 | Company uses map[uint64]Employee and NewCompany() | OK |
| C4 | AddEmployee refuses duplicate IDs | OK |
| C5 | ListEmployees prints every employee's details | OK |
| B1 | BankAccount has account details, balance and transaction slice | OK |
| B2 | Deposit refuses zero and negative amounts | OK |
| B3 | Withdraw refuses zero, negative and amounts above balance | OK |
| B4 | GetBalance() returns the balance | OK |
| B5 | Only successful operations are added to history | OK |
| B6 | Bank menu has Deposit, Withdraw, Balance, History and Back | OK |

## Ping-pong cards

| Card | Requirement | Topic | Result |
|---|---|---|---|
| The star that does not matter | L3 | Pointer receivers | Partially correct |
| One loop, four shapes | S3 | Interfaces | Correct |
| Which GetDetails? | C5 | Interfaces | Correct |

## Recall – my code from memory

| Question | My answer | Result |
|---|---|---|
| Exact transaction field name and type | Transactions []Transaction | Correct |
| Error when borrowing a missing book | book 101 not found | Correct |
| BankAccount pointer receiver methods | Deposit, Withdraw, GetBalance, ShowHistory | Correct |
| How Shapes prints the type name | fmt.Printf("%T", shape) | Correct |
| Company map key and value types | map[uint64]Employee | Correct |

## Fix before Sunday 23:59

Nothing found in class. No code fixes were required.

## Defence Quiz preparation

Nothing was marked weak during this checkpoint. I will review structs, maps, slices, methods, interfaces and error handling before the Defence Quiz.

## What I changed after the checkpoint

I updated `DECISIONS.md` with the checkpoint results and completed the explanations about my code. I also improved `README.md` by adding sample sessions for all four exercises. No changes to the Go source code were necessary because all official checks passed. I committed the documentation changes to Git after the checkpoint.

---

## Git history

The project has at least five meaningful commits across two different days.

- 17.12.2026 – initial project packages, README, project decisions, AI usage documentation and automated tests.
- 18.12.2026 – week 2 review checkpoint.

The `.git` folder is included in the final submission ZIP.