package main

import (
	"fmt"
	"os"
)

func Process() {
	args := os.Args

	if len(args) != 3 {
		fmt.Println("Usage: go run . [STRING] [BANNER]")
		return
	}

	input := args[1]
	banner := args[2] + ".txt"

	result := GenerateArt(input, banner)

	fmt.Print(result)
}