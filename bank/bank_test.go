package bank

import "testing"

func TestNewBankAccount(t *testing.T) {
	account := NewBankAccount("KZ001", "Ali", 10000)

	if account.GetBalance() != 10000 {
		t.Errorf("Expected 10000, got %.2f", account.GetBalance())
	}
}

func TestDeposit(t *testing.T) {
	account := NewBankAccount("KZ001", "Ali", 10000)

	err := account.Deposit(5000)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if account.GetBalance() != 15000 {
		t.Errorf("Expected 15000, got %.2f", account.GetBalance())
	}

	if len(account.Transactions) != 1 {
		t.Errorf("Expected 1 transaction")
	}
}

func TestWithdraw(t *testing.T) {
	account := NewBankAccount("KZ001", "Ali", 10000)

	err := account.Withdraw(2000)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if account.GetBalance() != 8000 {
		t.Errorf("Expected 8000, got %.2f", account.GetBalance())
	}
}

func TestDepositInvalidAmount(t *testing.T) {
	account := NewBankAccount("KZ001", "Ali", 10000)

	err := account.Deposit(0)

	if err == nil {
		t.Error("Expected error for zero deposit")
	}

	if account.GetBalance() != 10000 {
		t.Error("Balance should not change")
	}
}

func TestWithdrawInsufficientBalance(t *testing.T) {
	account := NewBankAccount("KZ001", "Ali", 10000)

	err := account.Withdraw(15000)

	if err == nil {
		t.Error("Expected insufficient balance error")
	}

	if account.GetBalance() != 10000 {
		t.Error("Balance should not change")
	}
}

func TestTransactionHistory(t *testing.T) {
	account := NewBankAccount("KZ001", "Ali", 10000)

	account.Deposit(5000)
	account.Withdraw(2000)

	if len(account.Transactions) != 2 {
		t.Errorf("Expected 2 transactions, got %d",
			len(account.Transactions))
	}

	if account.Transactions[0].Type != "Deposit" {
		t.Error("First transaction should be Deposit")
	}

	if account.Transactions[1].Type != "Withdraw" {
		t.Error("Second transaction should be Withdraw")
	}
}
