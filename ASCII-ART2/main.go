package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	bannerFile := "standard.txt"
	if len(os.Args) == 3 {
		bannerFile = os.Args[2] + ".txt"
	}

	// Loading the banner map
	bannerMap, err := LoadBanner(bannerFile)
	if err != nil {
		return
	}

	// Validating input
	input := os.Args[1]
	_, valErr := ValidateInput(input)
	if valErr != nil {
		return
	}

	// Generating and printing the art
	fmt.Print(GenerateArt(input, bannerMap))
}