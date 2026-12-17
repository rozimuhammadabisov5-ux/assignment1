package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(number, holder string, balance float64) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
		Balance:       balance,
		Transactions:  []Transaction{},
	}
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}

	b.Balance += amount
	b.Transactions = append(b.Transactions, Transaction{
		Type: "Deposit", Amount: amount,
	})
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}

	if amount > b.Balance {
		return fmt.Errorf("insufficient balance")
	}

	b.Balance -= amount
	b.Transactions = append(b.Transactions, Transaction{
		Type: "Withdraw", Amount: amount,
	})
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func (b *BankAccount) ShowHistory() {
	fmt.Println("\n=== Transaction History ===")

	if len(b.Transactions) == 0 {
		fmt.Println("No transactions.")
		return
	}

	for i, transaction := range b.Transactions {
		fmt.Printf("%d. %s: %.2f\n",
			i+1, transaction.Type, transaction.Amount)
	}
}

func RunBank() {
	account := NewBankAccount("KZ001", "Ali", 10000)
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Bank Account ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("Amount: ")
			input, _ := reader.ReadString('\n')
			amount, err := strconv.ParseFloat(strings.TrimSpace(input), 64)

			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}

			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}

		case "2":
			fmt.Print("Amount: ")
			input, _ := reader.ReadString('\n')
			amount, err := strconv.ParseFloat(strings.TrimSpace(input), 64)

			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}

			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}

		case "3":
			fmt.Printf("Current balance: %.2f\n",
				account.GetBalance())

		case "4":
			account.ShowHistory()

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}
