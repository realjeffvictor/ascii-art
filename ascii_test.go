package main

import (
"testing"
"strings"
)

func TestEmptyString(t *testing.T) {
	result := PrintASCII("", "standard.txt")
	if result != "" && result != "\n" {
		t.Errorf("Expected empty output, got: %q", result)
	}
}

func TestNewline(t *testing.T) {
	result := PrintASCII("\\n", "standard.txt")
	if result != "\n" {
		t.Errorf("Expected single newline, got: %q", result)
	}
}

func TestHello(t *testing.T) {
	result := PrintASCII("hello", "standard.txt")
	if result == "" {
		t.Errorf("Expected non-empty output for 'hello'")
	}

	lines := strings.Split(strings.TrimRight(result, "\n"), "\n")
	if len(lines) != 8 {
		t.Errorf("Expected 8 lines, got %d", len(lines))
	}
}