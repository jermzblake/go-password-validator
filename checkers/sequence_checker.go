package checkers

import (
	"unicode"
)

func ValidateSequence(password []rune, limit int, validationType string) bool {
	var window []rune

	for _, char := range password {
		// 1. Add current rune to our window
		window = append(window, char)

		// 2. Keep the window size at exactly 'limit'
		if len(window) > limit {
			window = window[1:] // Remove the oldest rune
		}

		// 3. Only check once we have enough characters
		switch validationType {
			case "category":
				// Check for consecutive characters of the same category (lower, upper, digit)
				if len(window) == limit {
					if allLower(window) || allUpper(window) || allDigit(window) {
						return false
					}
				}
			case "repeat":
				// Check for repeating characters
				if len(window) == limit {
					if allSame(window) {
						return false
					}
				}
			default:
				panic("Invalid validation type")
		}
	}
	return true
}

// Helper to check if all runes in the window meet a condition
func allLower(runes []rune) bool {
	for _, r := range runes {
		if !unicode.IsLower(r) { return false }
	}
	return true
}

func allUpper(runes []rune) bool {
	for _, r := range runes {
		if !unicode.IsUpper(r) { return false }
	}
	return true
}

func allDigit(runes []rune) bool {
	for _, r := range runes {
		if !unicode.IsDigit(r) { return false }
	}
	return true
}

func allSame(runes []rune) bool {
	for i := 1; i < len(runes); i++ {
		if runes[i] != runes[0] {
			return false
		}
	}
	return true
}