package main

import (
	"errors"
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	fontMap := make(map[rune][]string)
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return fontMap, errors.New("default")
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) < 855 {
		return fontMap, errors.New("default")
	}

	for char := ' '; char <= '~'; char++ {
		begin := (int(char) - 32) * 9
		fontMap[char] = lines[begin+1 : begin+9]
	}
	return fontMap, nil
}