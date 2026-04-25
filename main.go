package main

import (
	"bufio"
	"fmt"
	"io"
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
		wordCount, _ := CountWords(os.Stdin)
		fmt.Println(wordCount)
	}

	if len(filenames) > 1 {
		fmt.Println(total, "total")
	}
	if didError {
		os.Exit(1)
	}
}

func CountWordsInFile(filename string) (int, error) {

	file, err := os.Open(filename)

	if err != nil {
		return 0, err
	}

	defer file.Close()

	count, err := CountWords(file)

	return count, err
}

func CountWords(file io.Reader) (int, error) {
	wordCount := 0

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		wordCount++
	}

	return wordCount, nil
}
