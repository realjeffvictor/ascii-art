package main

import (
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")

	chars := make(map[rune][]string)

	ascii := 32

	for i := 1; i < len(lines); i += 9 {
		if i+8 <= len(lines) {
			chars[rune(ascii)] = lines[i : i+8]
			ascii++
		}
	}

	return chars, nil
}