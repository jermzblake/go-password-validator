package main

import (
	"fmt"

	"github.com/jermzblake/go-password-validator/validators"
)

func main () {
	validator := validators.NewPasswordValidator()

	passwords := []string{
		"password",
		"123456",
		"abc123",
		"letmein",
		"welcome",
		"ab$!DE12",
		"abcde123",
		"ABCDE123",
		"abcDEaaa",
	}

	for _, pwd := range passwords {
		result := validator.Validate(pwd)
		fmt.Printf("Password: %q, Strong: %v, Reasons: %v\n", pwd, result.Strong, result.FailedReasons)
	}
}	
