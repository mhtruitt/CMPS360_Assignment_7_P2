#!/usr/bin/env bash
# run_tests.sh
# Runs every test scenario through the program and saves the combined
# output to test_runs.txt (use it as your terminal-output evidence).
# Windows: run it in Git Bash, or type the answers by hand as described
# in the README.

run_case() {
  local title="$1"
  local input="$2"
  echo "=============================================="
  echo "TEST: ${title}"
  echo "=============================================="
  # %b turns "\n" inside the text into a real new line. The program echoes
  # each line it reads, so the output looks like a typed session.
  printf '%b\n' "${input}" | go run .
  echo "(exit code: $?)"
  echo
}

{
  run_case "1. Successful booking" \
    "Alex\nMorgan\nalex@example.com\n4\nn"

  run_case "2. Multiple bookings" \
    "Alex\nMorgan\nalex@example.com\n4\ny\nRiley\nChen\nriley@example.com\n6\nn"

  run_case "3. Blank first name (blank, then spaces, then valid)" \
    "\n   \nAlex\nMorgan\nalex@example.com\n4\nn"

  run_case "4. Blank last name" \
    "Alex\n\nMorgan\nalex@example.com\n4\nn"

  run_case "5. Invalid email formats" \
    "Alex\nMorgan\nalex\nalex@\nalex@example\nalex@example.com\n4\nn"

  run_case "6. Nonnumeric ticket quantity" \
    "Alex\nMorgan\nalex@example.com\nabc\n2.5\n4\nn"

  run_case "7. Zero tickets" \
    "Alex\nMorgan\nalex@example.com\n0\n4\nn"

  run_case "8. Negative tickets" \
    "Alex\nMorgan\nalex@example.com\n-2\n4\nn"

  run_case "9. Request above inventory" \
    "Alex\nMorgan\nalex@example.com\n51\n4\nn"

  run_case "10. Exact sellout in one booking (50 tickets)" \
    "Alex\nMorgan\nalex@example.com\n50"

  run_case "11. Sellout across two bookings (30 + 20)" \
    "Alex\nMorgan\nalex@example.com\n30\ny\nRiley\nChen\nriley@example.com\n20"

  run_case "12. User exit after an invalid y/n answer" \
    "Alex\nMorgan\nalex@example.com\n4\nmaybe\nn"
} 2>&1 | tee test_runs.txt
