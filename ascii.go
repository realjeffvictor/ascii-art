package main

import (
	"os"
	"strings"
)

func LoadBanner(filename string) ([][]string, error) {
data, err := os.ReadFile(filename)
if err != nil {
	return nil, err
}

lines := strings.Split(string(data), "\n")

var chars [][]string

for i := 1; i < len(lines); i += 9 {
	if i+8 <= len(lines) {
		chars = append(chars, lines[i:i+8])
	}
}
return chars, nil

}

func PrintASCII(input string, bannerFile string) string {
	chars, err := LoadBanner(bannerFile)
	if err != nil {
		return "Error: could not load banner file\n"
	}

	var result strings.Builder

	lines := strings.Split(input, "\\n")

	for lineIndex, line := range lines {
		if line == "" {

			if lineIndex < len(lines)-1 {
				result.WriteString("\n")
			}
			continue
		}

		for row := 0;row < 8; row++ {
			for _, ch := range line {
				asciiIndex := int(ch) - 32
				if asciiIndex >= 0 && asciiIndex < len(chars) {
					result.WriteString(chars[asciiIndex][row])
				}
			}
			result.WriteString("\n")
		}
	}
	return result.String()
}