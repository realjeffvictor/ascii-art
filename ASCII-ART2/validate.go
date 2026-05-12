package main

import "fmt"

func ValidateInput(ch rune, chars map[rune][]string) error {

	if ch < 32 || ch > 126 {
		return fmt.Errorf("Error: non-ASCII character detected: %q", ch)
	}

	_, exists := chars[ch]

	if !exists {
		return fmt.Errorf("Error: character not found in banner: %q", ch)
	}

	return nil
}