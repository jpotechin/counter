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
		counts, err := CountFile(filename)

		if err != nil {
			fmt.Fprintln(os.Stderr, "counter:", err)
			didError = true
			continue
		}

		total = total + counts.Words
		fmt.Println(counts.Lines, counts.Words, counts.Bytes, filename)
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
