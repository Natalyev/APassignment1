package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Natalyev/assignment1/bank"
	"github.com/Natalyev/assignment1/company"
	"github.com/Natalyev/assignment1/library"
	"github.com/Natalyev/assignment1/shapes"
)

var input = bufio.NewScanner(os.Stdin)

func read(prompt string) string {
	fmt.Print(prompt)
	if !input.Scan() {
		if err := input.Err(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	return strings.TrimSpace(input.Text())
}

func report(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(success)
	}
}

func libraryMenu(l *library.Library) {
	for {
		fmt.Println("\n=== Library ===\n1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		switch read("> ") {
		case "0":
			return
		case "1":
			b := library.Book{ID: read("ID: "), Title: read("Title: "), Author: read("Author: ")}
			report(l.AddBook(b), "Book added.")
		case "2":
			report(l.BorrowBook(read("ID: ")), "Book borrowed.")
		case "3":
			report(l.ReturnBook(read("ID: ")), "Book returned.")
		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
			}
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func showShapes() {
	items := []shapes.Shape{shapes.Rectangle{Width: 3, Height: 4}, shapes.Circle{Radius: 1}, shapes.Square{Side: 2}, shapes.Triangle{SideA: 3, SideB: 4, SideC: 5}}
	for _, s := range items {
		fmt.Printf("%s area: %.2f perimeter: %.2f\n", strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes."), s.Area(), s.Perimeter())
	}
}

func showCompany() {
	c := company.NewCompany()
	report(c.AddEmployee(1, company.FullTimeEmployee{ID: 1, Name: "Dana", MonthlySalary: 300000}), "Full-time employee added.")
	report(c.AddEmployee(2, company.PartTimeEmployee{ID: 2, Name: "Amir", HourlyRate: 2000, HoursWorked: 40}), "Part-time employee added.")
	c.ListEmployees()
	report(c.AddEmployee(1, company.FullTimeEmployee{ID: 1, Name: "Duplicate"}), "Employee added.")
}

func bankMenu(a *bank.BankAccount) {
	for {
		fmt.Printf("\n=== Bank: %s (%s) ===\n1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back\n", a.HolderName, a.AccountNumber)
		choice := read("> ")
		switch choice {
		case "0":
			return
		case "1", "2":
			amount, err := strconv.ParseFloat(read("Amount: "), 64)
			if err != nil {
				fmt.Println("Error: enter a number.")
				continue
			}
			if choice == "1" {
				report(a.Deposit(amount), "Deposit successful.")
			} else {
				report(a.Withdraw(amount), "Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())
		case "4":
			if len(a.Transactions) == 0 {
				fmt.Println("No transactions.")
			}
			for i, t := range a.Transactions {
				fmt.Printf("%d. %s %.2f | Balance: %.2f\n", i+1, t.Type, t.Amount, t.BalanceAfter)
			}
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func main() {
	l := library.NewLibrary()
	a := &bank.BankAccount{AccountNumber: "ACC001", HolderName: "Daniyar Nataliyev"}
	for {
		fmt.Println("\n=== Assignment 1 ===\n1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		switch read("> ") {
		case "0":
			return
		case "1":
			libraryMenu(l)
		case "2":
			showShapes()
		case "3":
			showCompany()
		case "4":
			bankMenu(a)
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
