# Assignment 1 - Go Basics

Daniyar Nataliyev, SE-2536

Module: `github.com/Natalyev/assignment1`. This module path does not publish a GitHub repository.

## Run

Use Go 1.22 or newer. Open a terminal in this directory and run `go run .`.
Choose 1 Library, 2 Shapes, 3 Company, 4 Bank, or 0 Exit.
Library and Bank have repeating menus; 0 returns to the top menu.
Data stays in memory during this run. Enter decimal numbers with a dot. EOF exits.

## Sample session: Library

Choose Library, then Add. Enter B1, The Go Programming Language, Donovan.
The program prints `Book added.` Adding B1 again prints
`Error: book with ID B1 already exists`.
Borrowing B7 prints `Error: book B7 not found`.
Borrowing B1 succeeds, and it disappears from the available list.
Returning B1 succeeds, and it becomes available again.
Returning it a second time prints `Error: book B1 is not borrowed`.
Map iteration does not promise display order.

## Sample session: Shapes

Choose 2:

```text
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

## Sample session: Company

Choose 3:

```text
Full-time employee added.
Part-time employee added.
Full-time | ID: 1 | Name: Dana | Monthly salary: 300000.00
Part-time | ID: 2 | Name: Amir | Hourly rate: 2000.00 | Hours: 40.00 | Pay: 80000.00
Error: employee with ID 1 already exists
```

## Sample session: Bank

Choose 4. Deposit 0 is refused. Deposit 100 succeeds.
Withdraw 101 is refused. Withdraw 30 succeeds. Balance is 70.00.
History contains exactly:

```text
1. Deposit 100.00 | Balance: 100.00
2. Withdrawal 30.00 | Balance: 70.00
```

## Check and submit

Run `go vet ./...` and `go test ./...`. There are no test files;
`go test` currently checks compilation. Also run the console cases above.
Review the explanations in DECISIONS.md and be ready to explain the code.
Archive this folder INCLUDING the hidden .git folder as
`Assignment1_DaniyarNataliyev.zip` before 20 December 2026, 23:59.

The handout requires at least five descriptive commits across two different days.
The initial work was done on 16 December 2026. On 18 December 2026, a follow-up
review improved bank receiver names from `a` to `account` and repeated the bank
menu checks. The follow-up is recorded in a separate commit.
