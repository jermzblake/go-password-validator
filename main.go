package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/jermzblake/go-password-validator/validators"
)

// Data structures (Models)
type RequestData struct {
	Input string `json:"input"`
}

type ResponseData struct {
	IsValid bool   `json:"is_valid"`
	Message string `json:"message"`
}

// The Handler (The logic)
func validateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var data RequestData
	// Decode the incoming JSON request body into our struct
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Run Validation Logic
	validator := validators.NewPasswordValidator()
	result := validator.Validate(data.Input)

	// Prepare the response based on validation result
	response := ResponseData{
		IsValid: result.Strong,
		Message: "Password is valid",
	}
	if !result.Strong {
		response.Message = "Password is invalid: " + strings.Join(result.FailedReasons, "; ")
	}

	// Encode the response as JSON and send it back to the client
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}

func main () {
	// Setup the HTTP server and route
	http.HandleFunc("/validate", validateHandler)
	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}	
