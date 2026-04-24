package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		log.Fatalln("error: no filename provided")
	}
	total := 0
	filenames := os.Args[1:]
	for _, filename := range filenames {
		wordCount := CountWordsInFile(filename)
		total += wordCount
		fmt.Println(wordCount, filename)
	}
	if len(filenames) > 1 {
		fmt.Println(total, "total")
	}

}

func CountWordsInFile(filename string) int {

	file, err := os.Open(filename)

	log.SetFlags(0)

	if err != nil {
		log.Fatalln("failed to read file:", err)
	}

	return CountWords(file)
}

func CountWords(file io.Reader) int {
	wordCount := 0

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		wordCount++
	}

	return wordCount
}
