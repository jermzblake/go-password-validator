package checkers

import (
	"testing"
)

func TestValidateSequence(t *testing.T) {
	tests := []struct {
		name           string
		password       string
		limit          int
		validationType string
		expected       bool
	}{
		{"valid mixed categories", "ab$!DE12", 3, "category", true},
		{"reject 3 consecutive lowercase", "abcde123", 3, "category", false},
		{"reject 3 consecutive uppercase", "ABCDE123", 3, "category", false},
		{"reject 3 repeating characters", "abcDEaaa", 3, "repeat", false},
		{"reject long digit run", "abcDE1234", 3, "category", false},
		{"allow 2 consecutive digits", "ab!DE12", 3, "category", true},
		{"allow mixed category sequence", "ab!DE1a", 3, "category", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			runes := []rune(test.password)
			result := ValidateSequence(runes, test.limit, test.validationType)
			if result != test.expected {
				t.Errorf("ValidateSequence(%q) = %v; want %v", test.password, result, test.expected)
			}
		})
	}
}