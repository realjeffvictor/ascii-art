package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <string>")
		return
	}
	input := os.Args[1]
	result := PrintASCII(input, "standard.txt")
	fmt.Print(result)
}