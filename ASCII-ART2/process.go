package main

import (
	"fmt"
)

func Process(input string, bannerName string) {
	// 1. Load the banner
	bannerMap, err := LoadBanner(bannerName)
	if err != nil {
		// If banner fails, we could print "errors" or a specific message
		return
	}

	// 2. Validate the input characters
	_, valErr := ValidateInput(input)
	if valErr != nil {
		// Matches the behavior in your screenshots
		return
	}

	// 3. Generate the ASCII art
	output := GenerateArt(input, bannerMap)

	// 4. Final Output
	fmt.Print(output)
}