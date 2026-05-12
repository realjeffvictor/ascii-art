package main

import "strings"

func RenderLine(line string, chars map[rune][]string) (string, error) {
	var result strings.Builder

	for row := 0; row < 8; row++ {

		for _, ch := range line {

			if err := ValidateInput(ch, chars); err != nil {
				return "", err
			}

			result.WriteString(chars[ch][row])
		}

		result.WriteString("\n")
	}

	return result.String(), nil
}