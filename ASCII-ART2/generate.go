package main

import "strings"

func GenerateArt(input string, bannerFile string) string {

	chars, err := LoadBanner(bannerFile)
	if err != nil {
		return "Error: could not load banner file\n"
	}

	lines := SplitInput(input)

	var result strings.Builder

	for lineIndex, line := range lines {

		if line == "" {
			if lineIndex < len(lines)-1 {
				result.WriteString("\n")
			}
			continue
		}

		rendered, err := RenderLine(line, chars)
		if err != nil {
			return err.Error() + "\n"
		}

		result.WriteString(rendered)
	}

	return result.String()
}