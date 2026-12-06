// main.go
//
// Bison Up Conference ticket booking: a command-line form that collects a
// customer's name, email, and ticket quantity, validates every answer,
// keeps a list of bookings, and tracks how many tickets are left.

package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const conferenceName = "Bison Up Conference"

// The number of tickets available when the program starts.
const totalTickets = 50

// The number of sessions in the fixed array below.
const sessionCount = 3

// Booking holds one customer's reservation.
type Booking struct {
	FirstName string
	LastName  string
	Email     string
	Tickets   int
}

// terminal bundles the input reader and output writer so they can be
// passed around together. When echo is true, each line of input is also
// printed, which makes piped-in test input read like a typed session.
type terminal struct {
	in   *bufio.Reader
	out  io.Writer
	echo bool
}

// errInputEnded is returned when the input runs out (for example, the
// user presses Ctrl+D or piped input finishes).
var errInputEnded = errors.New("input ended")

// emailPattern describes a simple, valid-looking email address:
// name@domain.ext with no spaces and at least two letters after the
// last dot.
var emailPattern = regexp.MustCompile(`^[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)*\.[A-Za-z]{2,}$`)

func main() {
	// If input is piped in (not typed at the keyboard), echo each line so
	// the output still reads like a normal session.
	info, statErr := os.Stdin.Stat()
	echo := statErr == nil && info.Mode()&os.ModeCharDevice == 0

	if err := run(os.Stdin, os.Stdout, echo); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// run holds the program's main flow. Taking the input and output as
// parameters lets the tests feed it fake input and capture its output.
func run(in io.Reader, out io.Writer, echo bool) error {
	t := &terminal{in: bufio.NewReader(in), out: out, echo: echo}

	// A fixed-size ARRAY of the three conference sessions.
	sessions := [sessionCount]string{
		"Intro to Go",
		"Concurrency Basics",
		"Building Web APIs",
	}

	remainingTickets := totalTickets
	// A SLICE of Booking structs that grows as bookings are made.
	var bookings []Booking

	printWelcome(out, sessions, remainingTickets)

	for remainingTickets > 0 {
		booking, err := readBooking(t, remainingTickets)
		if errors.Is(err, errInputEnded) {
			fmt.Fprintln(out, "\nInput ended. Closing the booking system.")
			break
		}
		if err != nil {
			return err
		}

		// Only a fully valid booking reaches this point, so the slice and
		// the ticket count are only ever changed together.
		bookings = append(bookings, booking)
		remainingTickets -= booking.Tickets

		printConfirmation(out, booking, remainingTickets)
		printBookings(out, bookings)

		if remainingTickets == 0 {
			fmt.Fprintf(out, "\nSold out! All %d tickets have been booked.\n", totalTickets)
			break
		}

		another, err := askYesNo(t, "Book another reservation? (y/n): ")
		if errors.Is(err, errInputEnded) {
			fmt.Fprintln(out, "\nInput ended. Closing the booking system.")
			break
		}
		if err != nil {
			return err
		}
		if !another {
			break
		}
		fmt.Fprintln(out)
	}

	printFinalSummary(out, bookings, remainingTickets)
	return nil
}

// ---------- Input functions ----------

// readLine prints a prompt and returns the next line of input with
// surrounding spaces removed.
func readLine(t *terminal, prompt string) (string, error) {
	fmt.Fprint(t.out, prompt)

	line, err := t.in.ReadString('\n')
	text := strings.TrimSpace(line)

	if err != nil {
		if !errors.Is(err, io.EOF) {
			return "", err
		}
		// The last line of piped input may have no newline. Use it if it
		// has text; otherwise the input is over.
		if text == "" {
			return "", errInputEnded
		}
	}

	if t.echo {
		fmt.Fprintln(t.out, text)
	}
	return text, nil
}

// promptText asks the same question until the answer passes validate.
func promptText(t *terminal, prompt string, validate func(string) error) (string, error) {
	for {
		value, err := readLine(t, prompt)
		if err != nil {
			return "", err
		}

		if validationErr := validate(value); validationErr != nil {
			fmt.Fprintln(t.out, "Error:", validationErr)
			continue
		}
		return value, nil
	}
}

// promptTickets asks for a ticket quantity until it is valid.
func promptTickets(t *terminal, remaining int) (int, error) {
	for {
		input, err := readLine(t, "Enter number of tickets: ")
		if err != nil {
			return 0, err
		}

		tickets, parseErr := parseTickets(input, remaining)
		if parseErr != nil {
			fmt.Fprintln(t.out, "Error:", parseErr)
			continue
		}
		return tickets, nil
	}
}

// askYesNo asks a yes/no question until the answer is y, yes, n, or no.
func askYesNo(t *terminal, prompt string) (bool, error) {
	for {
		answer, err := readLine(t, prompt)
		if err != nil {
			return false, err
		}

		switch strings.ToLower(answer) {
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
		fmt.Fprintln(t.out, "Error: please enter y or n")
	}
}

// readBooking collects all four answers and returns a complete Booking.
// Nothing is saved here; the caller adds the booking to the slice.
func readBooking(t *terminal, remaining int) (Booking, error) {
	firstName, err := promptText(t, "Enter your first name: ", func(value string) error {
		return validateName("first name", value)
	})
	if err != nil {
		return Booking{}, err
	}

	lastName, err := promptText(t, "Enter your last name: ", func(value string) error {
		return validateName("last name", value)
	})
	if err != nil {
		return Booking{}, err
	}

	email, err := promptText(t, "Enter your email: ", validateEmail)
	if err != nil {
		return Booking{}, err
	}

	tickets, err := promptTickets(t, remaining)
	if err != nil {
		return Booking{}, err
	}

	return Booking{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Tickets:   tickets,
	}, nil
}

// ---------- Validation functions ----------

// validateName rejects blank names. The label ("first name" or
// "last name") is used in the error message.
func validateName(label, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s cannot be blank", label)
	}
	return nil
}

// validateEmail rejects anything that doesn't look like name@domain.ext.
func validateEmail(email string) error {
	if !emailPattern.MatchString(email) {
		return errors.New("please enter a valid email address, such as name@example.com")
	}
	return nil
}

// parseTickets converts the typed text to a number and checks that it is
// a whole number, at least 1, and no more than the tickets remaining.
func parseTickets(input string, remaining int) (int, error) {
	tickets, err := strconv.Atoi(input)
	if err != nil {
		return 0, errors.New("please enter a whole number of tickets, such as 2")
	}
	if tickets <= 0 {
		return 0, errors.New("the number of tickets must be at least 1")
	}
	if tickets > remaining {
		return 0, fmt.Errorf("only %s remaining", ticketCount(remaining))
	}
	return tickets, nil
}

// ---------- Reporting functions ----------

// ticketCount returns "1 ticket" or "4 tickets" with the right ending.
func ticketCount(n int) string {
	if n == 1 {
		return "1 ticket"
	}
	return fmt.Sprintf("%d tickets", n)
}

// printWelcome shows the greeting, the three sessions, and the tickets
// available.
func printWelcome(out io.Writer, sessions [sessionCount]string, remaining int) {
	fmt.Fprintf(out, "Welcome to the %s!\n", conferenceName)
	fmt.Fprintln(out, "Sessions:")
	for i, session := range sessions {
		fmt.Fprintf(out, "  %d. %s\n", i+1, session)
	}
	fmt.Fprintf(out, "Available tickets: %d\n\n", remaining)
}

// printConfirmation thanks the customer and shows where the (pretend)
// confirmation email goes. No real email is sent.
func printConfirmation(out io.Writer, booking Booking, remaining int) {
	fmt.Fprintf(out, "Thanks %s %s for booking %s.\n", booking.FirstName, booking.LastName, ticketCount(booking.Tickets))
	fmt.Fprintf(out, "Confirmation email address: %s\n", booking.Email)
	fmt.Fprintf(out, "%s remaining for %s\n", ticketCount(remaining), conferenceName)
}

// printBookings lists every booking made so far, using a loop.
func printBookings(out io.Writer, bookings []Booking) {
	fmt.Fprintln(out, "Current bookings:")
	for i, booking := range bookings {
		fmt.Fprintf(out, "%d. %s %s - %s\n", i+1, booking.FirstName, booking.LastName, ticketCount(booking.Tickets))
	}
}

// printFinalSummary shows the totals when the program ends.
func printFinalSummary(out io.Writer, bookings []Booking, remaining int) {
	ticketsSold := 0
	for _, booking := range bookings {
		ticketsSold += booking.Tickets
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, "Final summary")
	fmt.Fprintf(out, "Total bookings: %d\n", len(bookings))
	fmt.Fprintf(out, "Tickets sold: %d\n", ticketsSold)
	fmt.Fprintf(out, "Tickets remaining: %d\n", remaining)
}
