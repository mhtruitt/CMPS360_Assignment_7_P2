# Bison Up Conference Booking (Go)

A command-line ticket booking form for the Bison Up Conference. It collects a customer's name, email, and ticket quantity, validates every answer, keeps a list of bookings, and tracks how many of the 50 tickets are left. It is a console program, not a web or GUI form. All customer data in this README is fictional.

## Requirements

- [Go](https://go.dev/dl/) 1.20 or newer. Check with `go version`.
- No external packages, so there is no `go.sum` file.

## Setup

The module is already initialized (`go.mod`). To create the same setup from scratch:

```bash
mkdir bisonup
cd bisonup
go mod init bisonup
# add main.go, then format it:
go fmt ./...
```

## How to run

```bash
go run .
```

Answer each prompt and press Enter. Choose `n` at "Book another reservation?" to exit. The program also ends by itself when all tickets are sold.

## How it works

| Requirement | Where in `main.go` |
|---|---|
| Capacity of 50 tickets | `totalTickets` constant and the `remainingTickets` variable |
| Fixed array of three sessions, shown in the welcome message | `sessions` array in `run`, printed by `printWelcome` |
| `Booking` struct and a slice of bookings | `Booking` type and the `bookings` slice in `run` |
| Prompts for first name, last name, email, tickets | `readBooking` (uses `promptText` and `promptTickets`) |
| Validation | `validateName`, `validateEmail`, `parseTickets` |
| Confirmation and booking list (loops) | `printConfirmation`, `printBookings` |
| Repeat until exit or sellout, then a summary | the loop in `run`, `printFinalSummary` |

Invalid answers are rejected with a message and the same question is asked again. A booking is only added to the slice, and tickets are only subtracted, after all four answers are valid, so a rejected answer can never change the inventory or the records.

### Validation rules

| Field | Rule | Message |
|---|---|---|
| First name, last name | Not blank (spaces only counts as blank) | `first name cannot be blank` |
| Email | Looks like `name@domain.ext`: no spaces, one `@`, a dot in the domain, at least two letters after the last dot | `please enter a valid email address, such as name@example.com` |
| Tickets | A whole number | `please enter a whole number of tickets, such as 2` |
| Tickets | At least 1 | `the number of tickets must be at least 1` |
| Tickets | No more than the tickets remaining | `only 46 tickets remaining` |
| Another booking? | `y`, `yes`, `n`, or `no` (any capitalization) | `please enter y or n` |

If the input ends early (Ctrl+D, or piped input runs out), the program prints `Input ended. Closing the booking system.` and shows the final summary.

## Testing

### Automated tests

```bash
go test
```

These cover each validation rule and full sessions: a successful booking, multiple bookings, every kind of invalid input (with a check that nothing is recorded), an exact sellout, a sellout across two bookings, a request above the remaining inventory, a bad y/n answer, and input that ends early.

### Manual tests and terminal evidence

Run all twelve scenarios and save the output to `test_runs.txt`:

```bash
./run_tests.sh
```

(On Windows, use Git Bash, or run `go run .` and type the answers yourself.) You can also run any scenario by hand:

| # | Test | What to type | Expected result |
|---|---|---|---|
| 1 | Successful booking | `Alex`, `Morgan`, `alex@example.com`, `4`, `n` | Confirmation, 46 tickets remaining |
| 2 | Multiple bookings | The booking above, `y`, then `Riley`, `Chen`, `riley@example.com`, `6`, `n` | Two bookings listed, 40 remaining |
| 3 | Blank first name | Press Enter (or type spaces) at the first prompt | `first name cannot be blank`, asked again |
| 4 | Blank last name | Press Enter at the last-name prompt | `last name cannot be blank`, asked again |
| 5 | Invalid email | `alex`, `alex@`, `alex@example` | Email error each time, asked again |
| 6 | Nonnumeric tickets | `abc`, `2.5` | Whole-number error, asked again |
| 7 | Zero tickets | `0` | `must be at least 1`, asked again |
| 8 | Negative tickets | `-2` | `must be at least 1`, asked again |
| 9 | Above inventory | `51` | `only 50 tickets remaining`, asked again |
| 10 | Exact sellout | `50` tickets | `Sold out!` and the program ends without asking for another booking |
| 11 | Sellout across bookings | `30`, `y`, then a second customer with `20` | `Sold out!`, 2 bookings, 50 sold |
| 12 | Exit | `n` at "Book another reservation?" | Final summary |

### Expected output

Successful booking:

```
Welcome to the Bison Up Conference!
Sessions:
  1. Intro to Go
  2. Concurrency Basics
  3. Building Web APIs
Available tickets: 50

Enter your first name: Alex
Enter your last name: Morgan
Enter your email: alex@example.com
Enter number of tickets: 4
Thanks Alex Morgan for booking 4 tickets.
Confirmation email address: alex@example.com
46 tickets remaining for Bison Up Conference
Current bookings:
1. Alex Morgan - 4 tickets
Book another reservation? (y/n): n

Final summary
Total bookings: 1
Tickets sold: 4
Tickets remaining: 46
```

Invalid inputs (nothing is recorded until every answer is valid):

```
Welcome to the Bison Up Conference!
Sessions:
  1. Intro to Go
  2. Concurrency Basics
  3. Building Web APIs
Available tickets: 50

Enter your first name: 
Error: first name cannot be blank
Enter your first name: Alex
Enter your last name: 
Error: last name cannot be blank
Enter your last name: Morgan
Enter your email: alex
Error: please enter a valid email address, such as name@example.com
Enter your email: alex@example.com
Enter number of tickets: abc
Error: please enter a whole number of tickets, such as 2
Enter number of tickets: 0
Error: the number of tickets must be at least 1
Enter number of tickets: -2
Error: the number of tickets must be at least 1
Enter number of tickets: 51
Error: only 50 tickets remaining
Enter number of tickets: 4
Thanks Alex Morgan for booking 4 tickets.
Confirmation email address: alex@example.com
46 tickets remaining for Bison Up Conference
Current bookings:
1. Alex Morgan - 4 tickets
Book another reservation? (y/n): n

Final summary
Total bookings: 1
Tickets sold: 4
Tickets remaining: 46
```

Exact sellout:

```
Welcome to the Bison Up Conference!
Sessions:
  1. Intro to Go
  2. Concurrency Basics
  3. Building Web APIs
Available tickets: 50

Enter your first name: Alex
Enter your last name: Morgan
Enter your email: alex@example.com
Enter number of tickets: 50
Thanks Alex Morgan for booking 50 tickets.
Confirmation email address: alex@example.com
0 tickets remaining for Bison Up Conference
Current bookings:
1. Alex Morgan - 50 tickets

Sold out! All 50 tickets have been booked.

Final summary
Total bookings: 1
Tickets sold: 50
Tickets remaining: 0
```

## Files

| File | Purpose |
|---|---|
| `main.go` | The program |
| `main_test.go` | Automated tests (`go test`) |
| `go.mod` | Module definition |
| `run_tests.sh` | Runs all twelve scenarios and saves `test_runs.txt` |
