package validators

import (
	"strings"
	"unicode"

	"github.com/jermzblake/go-password-validator/checkers"
)

// PasswordValidator validates passwords against a configurable set of rules.
//
// The zero value is not intended for use directly. Use NewPasswordValidator to
// create a validator with sensible defaults.
type PasswordValidator struct {
	MinLength          int
	MaxLength          int
	CommonPasswords    []string
	RecognizedPatterns []string
}

// ValidationResult captures the outcome of a password validation attempt.
type ValidationResult struct {
	Strong        bool
	FailedReasons []string
}

// NewPasswordValidator returns a validator configured with the default rules
// from the specification.
func NewPasswordValidator() PasswordValidator {
	return PasswordValidator{
		MinLength: 6,
		MaxLength: 20,
		CommonPasswords: []string{
			"password",
			"123456",
			"123456789",
			"12345678",
			"12345",
			"1234567",
			"qwerty",
			"abc123",
			"111111",
			"123123",
			"admin",
			"letmein",
			"welcome",
		},
		RecognizedPatterns: []string{
			"123456",
			"abcdef",
			"654321",
			"fedcba",
		},
	}
}

// IsStrong reports whether the password satisfies every configured rule.
func (validator PasswordValidator) IsStrong(password string) bool {
	return validator.Validate(password).Strong
}

// Validate evaluates the password and returns both the status and the reasons
// for failure. Checks are rune-aware so the validator behaves consistently with
// Unicode input.
func (validator PasswordValidator) Validate(password string) ValidationResult {
	runes := []rune(password)
	failedReasons := make([]string, 0, 8)
	lowerPassword := normalizeForComparison(password)

	if !validator.hasValidLength(runes) {
		failedReasons = append(failedReasons, "password length must be between 6 and 20 characters")
	}

	if !hasRequiredCharacterClasses(runes) {
		failedReasons = append(failedReasons, "password must contain lowercase, uppercase, digit, and special characters")
	}

	if hasTripleRepeat(runes) {
		failedReasons = append(failedReasons, "password must not contain three repeating characters in a row")
	}

	if hasLongCategoryRun(runes) {
		failedReasons = append(failedReasons, "password must not contain more than two consecutive lowercase, uppercase, or digit characters")
	}

	if containsAny(lowerPassword, validator.CommonPasswords) {
		failedReasons = append(failedReasons, "password must not contain common password sequences")
	}

	if isPalindromeRunes(runes) {
		failedReasons = append(failedReasons, "password must not be a palindrome")
	}

	if containsAny(lowerPassword, validator.RecognizedPatterns) {
		failedReasons = append(failedReasons, "password must not contain recognizable patterns")
	}

	return ValidationResult{
		Strong:        len(failedReasons) == 0,
		FailedReasons: failedReasons,
	}
}

func (validator PasswordValidator) hasValidLength(runes []rune) bool {
	return len(runes) >= validator.MinLength && len(runes) <= validator.MaxLength
}

func hasRequiredCharacterClasses(runes []rune) bool {
	hasLower := false
	hasUpper := false
	hasDigit := false
	hasSpecial := false

	for _, char := range runes {
		switch {
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsDigit(char):
			hasDigit = true
		default:
			hasSpecial = true
		}
	}

	return hasLower && hasUpper && hasDigit && hasSpecial
}

func hasTripleRepeat(runes []rune) bool {
	return !checkers.ValidateSequence(runes, 3, "repeat")
}

func hasLongCategoryRun(runes []rune) bool {
	return !checkers.ValidateSequence(runes, 3, "category")
}

func isPalindromeRunes(runes []rune) bool {
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		if runes[left] != runes[right] {
			return false
		}
	}

	return len(runes) > 0
}

func containsAny(password string, blockedValues []string) bool {
	for _, blockedValue := range blockedValues {
		if blockedValue == "" {
			continue
		}

		if strings.Contains(password, blockedValue) {
			return true
		}
	}

	return false
}

func normalizeForComparison(value string) string {
	runes := []rune(value)
	for index, char := range runes {
		runes[index] = unicode.ToLower(char)
	}
	return string(runes)
}
