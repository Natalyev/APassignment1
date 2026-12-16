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

func (a *BankAccount) Deposit(amount float64) error {
	if !validAmount(amount) {
		return fmt.Errorf("amount must be a finite number greater than 0")
	}
	if math.IsInf(a.Balance+amount, 0) {
		return fmt.Errorf("balance would overflow")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{"Deposit", amount, a.Balance})
	return nil
}
func (a *BankAccount) Withdraw(amount float64) error {
	if !validAmount(amount) {
		return fmt.Errorf("amount must be a finite number greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient balance")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{"Withdrawal", amount, a.Balance})
	return nil
}
func (a BankAccount) GetBalance() float64 { return a.Balance }
