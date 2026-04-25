package main

import (
	"fmt"
	"os"
)

func main() {

	total := 0
	filenames := os.Args[1:]

	didError := false

	for _, filename := range filenames {
		wordCount, err := CountWordsInFile(filename)

		if err != nil {
			fmt.Fprintln(os.Stderr, "counter:", err)
			didError = true
			continue
		}

		total += wordCount
		fmt.Println(wordCount, filename)
	}

	if len(filenames) == 0 {
		wordCount := CountWords(os.Stdin)
		fmt.Println(wordCount)
	}

	if len(filenames) > 1 {
		fmt.Println(total, "total")
	}
	if didError {
		os.Exit(1)
	}
}
