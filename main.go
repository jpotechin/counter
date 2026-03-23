package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"unicode"
)

func main() {
	file, err := os.Open("./words.txt")

	log.SetFlags(0)

	if err != nil {
		log.Fatalln("failed to read file:", err)
	}

	wordCount := CountWordsInFile(file)

	fmt.Println(wordCount)
}

func CountWordsInFile(file *os.File) int {
	wordCount := 0
	const bufferSize = 2
	isInsideWord := false

	buffer := make([]byte, bufferSize)

	for {
		size, err := file.Read(buffer)
		if err != nil {
			break
		}

		isInsideWord = !unicode.IsSpace(rune(buffer[0])) && isInsideWord

		bufferCount := CountWords(buffer[:size])
		if isInsideWord {
			bufferCount -= 1
		}
		isInsideWord = !unicode.IsSpace(rune(buffer[size-1]))
		wordCount += bufferCount
	}
	return wordCount
}

func CountWords(data []byte) int {
	words := strings.Fields(string(data))
	return len(words)
}
