package main

import (
	"strings"
	"testing"
)

func TestGenerateArt(t *testing.T) {
	// We must provide exactly 8 strings per character to match 
	// the 'row < 8' loop in your GenerateArt function.
	mockBanner := map[rune][]string{
		'A': {
			" line 1 ",
			" line 2 ",
			" line 3 ",
			" line 4 ",
			" line 5 ",
			" line 6 ",
			" line 7 ",
			" line 8 ",
		},
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:  "Single character check",
			input: "A",
		},
		{
			name:  "Newline split check",
			input: "A\\nA",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GenerateArt(tt.input, mockBanner)

			// Validation logic
			if tt.input == "A" {
				if !strings.Contains(result, "line 1") || !strings.Contains(result, "line 8") {
					t.Errorf("Test %s: Output does not contain expected banner rows", tt.name)
				}
			}

			if tt.input == "A\\nA" {
				// Count occurrences of "line 1" to ensure it printed twice (for two 'A's)
				count := strings.Count(result, "line 1")
				if count != 2 {
					t.Errorf("Test %s: Expected 2 instances of 'A' output, got %d", tt.name, count)
				}
			}
		})
	}
}