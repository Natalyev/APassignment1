# Decisions - assistant draft for student review

Review these answers and rewrite them in your own words before submission.

## 1. Collections

In library/library.go, Library.books is a map[string]Book, so BorrowBook and ReturnBook find a book directly by ID. AddBook also uses this lookup to reject duplicate IDs. In bank/bank.go, BankAccount.Transactions is a slice because each successful operation must be appended and displayed in order. A book slice would require a linear search, while a transaction map would need extra keys and ordering logic.

## 2. Pointer receiver

Deposit in bank/bank.go uses *BankAccount because it changes Balance and Transactions. A value receiver would change a copy of the balance and slice header, leaving the original balance and history length unchanged. The console check deposits 100 and withdraws 30, then verifies a balance of 70 and two transactions on the same account. A deliberate value-receiver mutation has not been tested. GetBalance can use a value receiver because it only reads data.

## 3. Employee interface

In company/company.go the employees map stores Employee interface values. FullTimeEmployee and PartTimeEmployee both implement GetDetails() string and therefore satisfy Employee implicitly. ListEmployees calls GetDetails through the interface, and Go selects the method belonging to the concrete stored value. Each employee type formats its own fields, so ListEmployees does not need a type switch. Sorting IDs before printing makes the display predictable.

## 4. Proposed insertion-order change (not implemented)

I would add an order []string field to Library alongside its books map. NewLibrary would initialize it, and AddBook would append the ID after successfully checking for duplicates. ListAvailableBooks would iterate over order, look up each book, and include it only when IsBorrowed is false. BorrowBook and ReturnBook would still update the map without moving the ID. This preserves fast lookup and gives insertion-order listing.

## 5. Checkpoint

On 16 December 2026 the assistant ran a scripted console self-check; no classmate review has been recorded. It checked duplicate book IDs, missing books, repeated borrowing and returning, the 3-4-5 triangle, duplicate employee IDs, zero deposits and withdrawals above the balance. Only successful bank operations should appear in history. The student must still record a peer review or personal self-check, identify the clearest and least clear names and explain why, and document any resulting improvement in a real commit. This paragraph is a progress record, not a completed student checkpoint answer.
