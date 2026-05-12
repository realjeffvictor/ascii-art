package main

func RenderLine(text string, banner map[rune][]string) []string {
	result := make([]string, 8)
	if text == "" {
		return result
	}
	for row := 0; row < 8; row++ {
		for _, char := range text {
			result[row] += banner[char][row]
		}
	}
	return result
}