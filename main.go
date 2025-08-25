package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("Word count: %d\n", 0);
		return
	}

	text := os.Args[1]
	wordCount := CountWords(text)
	fmt.Printf("Word count: %d\n", wordCount)
}
