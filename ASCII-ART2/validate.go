package main

import (
	"fmt"
	"os"
)

func ValidateInput(input string) (rune, error) {
	for _, char := range input {
		// Checks if the character is outside the printable ASCII range (32 to 126)
		if char < ' ' || char > '~' {
			// Print the error message directly to the terminal
			fmt.Fprintf(os.Stderr, "Error: input contains non-ASCII character: %q\n", char)
			
			// Return the specific character and an error for the controller to handle
			return char, fmt.Errorf("invalid character: %v", char)
		}
	}
	// Return 0 and nil if every character is valid
	return 0, nil
}