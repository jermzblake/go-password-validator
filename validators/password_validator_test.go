package validators

import (
	"reflect"
	"testing"
)

func TestPasswordValidator_Validate(t *testing.T) {
	validator := NewPasswordValidator()

	tests := []struct {
		name     string
		password string
		expected ValidationResult
	}{
		{
			name:     "too short",
			password: "ab@1F",
			expected: ValidationResult{
				Strong: false,
				FailedReasons: []string{
					"password length must be between 6 and 20 characters",

				},
			},
		},
		{
			name:     "too long",
			password: "ThIs,isVerYLonGpa$$WorDThaTExcEedSTheL1m1t",
			expected: ValidationResult{
				Strong: false,
				FailedReasons: []string{
					"password length must be between 6 and 20 characters",
				},
			},
		},
		{
			name:     "common password",
			password: "password",
			expected: ValidationResult{
				Strong: false,
				FailedReasons: []string{
					"password must contain lowercase, uppercase, digit, and special characters",
					"password must not contain more than two consecutive lowercase, uppercase, or digit characters",
					"password must not contain common password sequences",
				},
			},
		},
		{
			name:     "recognized pattern",
			password: "123456",
			expected: ValidationResult{
				Strong: false,
				FailedReasons: []string{
					"password must contain lowercase, uppercase, digit, and special characters",
					"password must not contain more than two consecutive lowercase, uppercase, or digit characters",
					"password must not contain common password sequences",
					"password must not contain recognizable patterns",
				},
			},
		},
		{
			name:     "empty password",
			password: "",
			expected: ValidationResult{
				Strong: false,
				FailedReasons: []string{
					"password length must be between 6 and 20 characters",
					"password must contain lowercase, uppercase, digit, and special characters",
				},
			},
		},
		{
			name:     "all whitespace password",
			password: "      ",
			expected: ValidationResult{
				Strong: false,
				FailedReasons: []string{
					"password must contain lowercase, uppercase, digit, and special characters",
					"password must not contain three repeating characters in a row",
					"password must not be a palindrome",
				},
			},
		},
		{
			name:     "valid password",
			password: "aB$1cD",
			expected: ValidationResult{
				Strong:        true,
				FailedReasons: []string{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.Validate(tt.password)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}
