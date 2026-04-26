package main

import (
	"bufio"
	"io"
	"os"
)

type Counts struct {
	Bytes int
	Lines int
	Words int
}

func CountFile(filename string) (Counts, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Counts{}, err
	}
	defer file.Close()

	lineCount := CountLines(file)
	wordCount := CountWords(file)
	byteCount := CountBytes(file)

	return Counts{
		Bytes: byteCount,
		Lines: lineCount,
		Words: wordCount,
	}, nil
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

func CountLines(r io.Reader) int {
	linesCount := 0

	reader := bufio.NewReader(r)

	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			break
		}

		if r == '\n' {
			linesCount++
		}
	}

	return linesCount
}

func CountBytes(r io.Reader) int {

	byteCount, _ := io.Copy(io.Discard, r)

	return int(byteCount)
}
