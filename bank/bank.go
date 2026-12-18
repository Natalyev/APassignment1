package bank

import (
	"fmt"
	"math"
)

type Transaction struct {
	Type         string
	Amount       float64
	BalanceAfter float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func validAmount(amount float64) bool {
	return amount > 0 && !math.IsNaN(amount) && !math.IsInf(amount, 0)
}

func (account *BankAccount) Deposit(amount float64) error {
	if !validAmount(amount) {
		return fmt.Errorf("amount must be a finite number greater than 0")
	}
	if math.IsInf(account.Balance+amount, 0) {
		return fmt.Errorf("balance would overflow")
	}
	account.Balance += amount
	account.Transactions = append(account.Transactions, Transaction{
		Type:         "Deposit",
		Amount:       amount,
		BalanceAfter: account.Balance,
	})
	return nil
}
func (account *BankAccount) Withdraw(amount float64) error {
	if !validAmount(amount) {
		return fmt.Errorf("amount must be a finite number greater than 0")
	}
	if amount > account.Balance {
		return fmt.Errorf("insufficient balance")
	}
	account.Balance -= amount
	account.Transactions = append(account.Transactions, Transaction{
		Type:         "Withdrawal",
		Amount:       amount,
		BalanceAfter: account.Balance,
	})
	return nil
}
func (account BankAccount) GetBalance() float64 { return account.Balance }
