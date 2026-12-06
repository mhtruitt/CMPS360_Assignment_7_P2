// main_test.go
// Automated tests. Run them with: go test

package main

import (
	"bytes"
	"strings"
	"testing"
)

// runSession feeds the given input to the program and returns everything
// it printed.
func runSession(t *testing.T, input string) string {
	t.Helper()

	var out bytes.Buffer
	if err := run(strings.NewReader(input), &out, false); err != nil {
		t.Fatalf("run returned an unexpected error: %v", err)
	}
	return out.String()
}

// assertContains fails the test if the output is missing the text.
func assertContains(t *testing.T, output, want string) {
	t.Helper()
	if !strings.Contains(output, want) {
		t.Errorf("output is missing %q\nfull output:\n%s", want, output)
	}
}

func TestValidateName(t *testing.T) {
	for _, bad := range []string{"", "   ", "\t"} {
		if err := validateName("first name", bad); err == nil {
			t.Errorf("validateName(%q) returned no error, want an error", bad)
		}
	}
	if err := validateName("first name", "Alex"); err != nil {
		t.Errorf("validateName(\"Alex\") returned error: %v", err)
	}
}

func TestValidateEmail(t *testing.T) {
	good := []string{"alex@example.com", "a.b+c@mail.example.org", "x_y@sub.domain.io"}
	bad := []string{"", "alex", "alex@", "@example.com", "alex@example", "alex@.com", "alex@example.", "alex example@x.com", "alex@@example.com", "alex@exa mple.com"}

	for _, email := range good {
		if err := validateEmail(email); err != nil {
			t.Errorf("validateEmail(%q) returned error: %v", email, err)
		}
	}
	for _, email := range bad {
		if err := validateEmail(email); err == nil {
			t.Errorf("validateEmail(%q) returned no error, want an error", email)
		}
	}
}

func TestParseTickets(t *testing.T) {
	tests := []struct {
		input     string
		remaining int
		want      int
		wantErr   bool
	}{
		{"4", 50, 4, false},
		{"1", 1, 1, false},
		{"50", 50, 50, false},
		{"0", 50, 0, true},
		{"-3", 50, 0, true},
		{"abc", 50, 0, true},
		{"2.5", 50, 0, true},
		{"", 50, 0, true},
		{"51", 50, 0, true},
		{"5", 4, 0, true},
	}

	for _, test := range tests {
		got, err := parseTickets(test.input, test.remaining)
		if (err != nil) != test.wantErr {
			t.Errorf("parseTickets(%q, %d) error = %v, wantErr %v", test.input, test.remaining, err, test.wantErr)
		}
		if got != test.want {
			t.Errorf("parseTickets(%q, %d) = %d, want %d", test.input, test.remaining, got, test.want)
		}
	}
}

func TestSuccessfulBooking(t *testing.T) {
	output := runSession(t, "Alex\nMorgan\nalex@example.com\n4\nn\n")

	assertContains(t, output, "Welcome to the Bison Up Conference!")
	assertContains(t, output, "Intro to Go")
	assertContains(t, output, "Available tickets: 50")
	assertContains(t, output, "Thanks Alex Morgan for booking 4 tickets.")
	assertContains(t, output, "Confirmation email address: alex@example.com")
	assertContains(t, output, "46 tickets remaining for Bison Up Conference")
	assertContains(t, output, "1. Alex Morgan - 4 tickets")
	assertContains(t, output, "Total bookings: 1")
	assertContains(t, output, "Tickets sold: 4")
	assertContains(t, output, "Tickets remaining: 46")
}

func TestMultipleBookings(t *testing.T) {
	output := runSession(t, "Alex\nMorgan\nalex@example.com\n4\ny\nRiley\nChen\nriley@example.com\n6\nn\n")

	assertContains(t, output, "1. Alex Morgan - 4 tickets")
	assertContains(t, output, "2. Riley Chen - 6 tickets")
	assertContains(t, output, "Total bookings: 2")
	assertContains(t, output, "Tickets sold: 10")
	assertContains(t, output, "Tickets remaining: 40")
}

func TestInvalidInputDoesNotChangeRecords(t *testing.T) {
	// Every bad answer comes first; the booking only succeeds with the
	// last valid answer in each group.
	input := "\n   \nAlex\n" + // blank first name (twice), then valid
		"\nMorgan\n" + // blank last name, then valid
		"alex\nalex@\nalex@example\nalex@example.com\n" + // bad emails, then valid
		"abc\n2.5\n0\n-2\n51\n4\n" + // bad quantities, then valid
		"n\n"

	output := runSession(t, input)

	assertContains(t, output, "Error: first name cannot be blank")
	assertContains(t, output, "Error: last name cannot be blank")
	assertContains(t, output, "Error: please enter a valid email address")
	assertContains(t, output, "Error: please enter a whole number of tickets")
	assertContains(t, output, "Error: the number of tickets must be at least 1")
	assertContains(t, output, "Error: only 50 tickets remaining")

	// Only one booking was recorded, for 4 tickets.
	assertContains(t, output, "Total bookings: 1")
	assertContains(t, output, "Tickets sold: 4")
	assertContains(t, output, "Tickets remaining: 46")
}

func TestExactSellout(t *testing.T) {
	output := runSession(t, "Alex\nMorgan\nalex@example.com\n50\n")

	assertContains(t, output, "0 tickets remaining for Bison Up Conference")
	assertContains(t, output, "Sold out! All 50 tickets have been booked.")
	assertContains(t, output, "Tickets remaining: 0")

	// The program must not ask to book another reservation after a sellout.
	if strings.Contains(output, "Book another reservation?") {
		t.Errorf("program asked for another booking after selling out\nfull output:\n%s", output)
	}
}

func TestSelloutAcrossTwoBookings(t *testing.T) {
	output := runSession(t, "Alex\nMorgan\nalex@example.com\n30\ny\nRiley\nChen\nriley@example.com\n20\n")

	assertContains(t, output, "Sold out!")
	assertContains(t, output, "Total bookings: 2")
	assertContains(t, output, "Tickets sold: 50")
	assertContains(t, output, "Tickets remaining: 0")
}

func TestRequestAboveInventoryAfterBooking(t *testing.T) {
	// After 46 tickets are booked, 4 remain, so a request for 5 is rejected.
	output := runSession(t, "Alex\nMorgan\nalex@example.com\n46\ny\nRiley\nChen\nriley@example.com\n5\n4\nn\n")

	assertContains(t, output, "Error: only 4 tickets remaining")
	assertContains(t, output, "Total bookings: 2")
	assertContains(t, output, "Tickets remaining: 0")
}

func TestInvalidYesNoAnswerIsRepeated(t *testing.T) {
	output := runSession(t, "Alex\nMorgan\nalex@example.com\n4\nmaybe\nn\n")

	assertContains(t, output, "Error: please enter y or n")
	assertContains(t, output, "Total bookings: 1")
}

func TestInputEndsEarly(t *testing.T) {
	output := runSession(t, "Alex\n")

	assertContains(t, output, "Input ended. Closing the booking system.")
	assertContains(t, output, "Total bookings: 0")
	assertContains(t, output, "Tickets remaining: 50")
}
