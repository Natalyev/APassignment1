# Decisions

## 1. Why I use a map and a slice

In `library/library.go`, `Library.books` uses a map, so I can find a book by its ID. It also helps `AddBook` check if the same ID already exists. In `bank/bank.go`, `Transactions` uses a slice, so new transactions go at the end and stay in order. With a slice for books, I would need to check the books one by one to find an ID. With a map for transactions, I would need extra code to show them in the correct order.

## 2. Why Deposit uses a pointer

`Deposit` in `bank/bank.go` uses `*BankAccount` because it changes the real account. It updates `Balance` and adds a transaction to `Transactions`. With a value receiver, these changes would happen on a copy, so the original balance and history length would not update. I checked the current code by depositing 100 and withdrawing 30, and the balance was 70 with two transactions. This shows that the changes were saved in the same account.

## 3. How the employee interface works

In `company/company.go`, the map can store both `FullTimeEmployee` and `PartTimeEmployee` as `Employee` values. Both types have the `GetDetails() string` method that the interface needs. `ListEmployees` calls this method for each employee. Go uses the method from the actual employee type, so the correct details are printed. This means `ListEmployees` does not need to check which type of employee it has.

## 4. How I would show books in the order they were added

I would add an `order []string` slice to `Library` and keep the books map too. `NewLibrary` would create this slice, and `AddBook` would add the ID to it after checking for duplicates. Then `ListAvailableBooks` would go through the IDs in the slice and get each book from the map. It would only show a book when `IsBorrowed` is false. `BorrowBook` and `ReturnBook` would still change the book in the map, and its place in the order would stay the same. This is only a plan, and I have not added it to the code.

## 5. My self-check

On 16 December 2026, I ran the program and checked it myself, so this was a self-check. Borrowing a book removed it from the available list, and returning it made it available again. Shapes showed the expected numbers, including area 6.00 and perimeter 12.00 for the triangle, and Company showed both employees and the duplicate ID error. Bank refused a deposit of 0 and a withdrawal of 101 after a deposit of 100; after withdrawing 30, it showed a balance of 70 and only two successful transactions. `GetBalance` is a clear name because it says what the method returns, but the old receiver name `a` in the bank methods was less clear because it did not say that it meant an account. On 18 December 2026, I followed up on this naming issue: the receiver in the bank methods was changed from `a` to `account`, and the assistant reran the bank menu checks with the same expected results.
