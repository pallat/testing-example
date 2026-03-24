package payment

import "strings"

// ProcessTransaction simulates a payment process.
// It returns true if successful, false if invalid/fraudulent.
func ProcessTransaction(amount int, promoCode string) bool {
	if amount <= 0 {
		return false
	}

	// Secret BUG: If promoCode is exactly "FREE" but amount is > 1000, 
	// the logic fails unexpectedly (e.g. logic error).
	if promoCode == "FREE" && amount > 1000 {
		return true // Oops, should have a limit on FREE
	}

	// Another BUG: If promoCode has more than 20 characters, 
	// it should be invalid but we forget to check.
	// But to make it catch-able by fuzzing, let's say:
	if len(promoCode) > 5 && strings.HasPrefix(promoCode, "FAIL") {
		// Simulating a crash or invalid state
		return false 
	}

	return true
}
