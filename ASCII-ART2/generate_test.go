package main

import "testing"

func TestValidateInput(t *testing.T) {

	chars := map[rune][]string{
		'A': {"A"},
		'B': {"B"},
		' ': {" "},
	}

	tests := []struct {
		name     string
		input    rune
		expected bool // true = valid, false = invalid
	}{
		{"Valid letter A", 'A', true},
		{"Valid space", ' ', true},
		{"Invalid non-ASCII", 'é', false},
		{"Missing in banner", 'Z', false},
	}

	for _, test := range tests {

		err := ValidateInput(test.input, chars)

		if test.expected && err != nil {
			t.Errorf("%s: expected valid but got error %v", test.name, err)
		}

		if !test.expected && err == nil {
			t.Errorf("%s: expected error but got none (%s)", test.name, string(test.input))
		}
	}
}

func TestSplitInput(t *testing.T) {

	input := "Hello\\nWorld"
	expected := []string{"Hello", "World"}

	result := SplitInput(input)

	if len(result) != len(expected) {
		t.Fatalf("expected %d lines but got %d", len(expected), len(result))
	}

	for i := range expected {
		if result[i] != expected[i] {
			t.Errorf("expected %s but got %s", expected[i], result[i])
		}
	}
}

func TestRenderLine(t *testing.T) {

	chars := map[rune][]string{
		'A': {
			"A1",
			"A2",
			"A3",
			"A4",
			"A5",
			"A6",
			"A7",
			"A8",
		},
	}

	result, err := RenderLine("A", chars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected :=
		"A1\n" +
			"A2\n" +
			"A3\n" +
			"A4\n" +
			"A5\n" +
			"A6\n" +
			"A7\n" +
			"A8\n"

	if result != expected {
		t.Errorf("RenderLine output mismatch")
	}
}

func TestGenerateArt(t *testing.T) {

	// This assumes you have standard.txt available
	result := GenerateArt("A", "standard.txt")

	if result == "" {
		t.Errorf("expected output but got empty string")
	}
}