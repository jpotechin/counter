package main

import (
	"fmt"
	"os"
)

func main() {
	data, _ := os.ReadFile("./words.txt")
	wordCount := CountWords(data)
	fmt.Println(wordCount)
}

func CountWords(data []byte) int {

	if len(data) < 1 {
		return 0
	}

	wordCount := 0

	for _, x := range data {
		if x == ' ' {
			wordCount += 1
		}
	}

	wordCount++

	return wordCount
}
