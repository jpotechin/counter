package counter

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/jpotechin/counter/display"
)

type Counts struct {
	Bytes int
	Lines int
	Words int
}

func (c Counts) Add(other Counts) Counts {
	c.Bytes += other.Bytes
	c.Words += other.Words
	c.Lines += other.Lines

	return c
}

func (c Counts) Print(w io.Writer, opts display.Options, suffixes ...string) {
	stats := []string{}

	if opts.ShouldShowLines() {
		stats = append(stats, strconv.Itoa(c.Lines))
	}

	if opts.ShouldShowWords() {
		stats = append(stats, strconv.Itoa(c.Words))
	}

	if opts.ShouldShowBytes() {
		stats = append(stats, strconv.Itoa(c.Bytes))
	}

	suffixStr := strings.Join(suffixes, " ")

	if suffixStr != "" {
		fmt.Fprintf(w, "%s\t %s\n", strings.Join(stats, "\t"), suffixStr)
		return
	}

	fmt.Fprintf(w, "%s\n", strings.Join(stats, "\t"))
}

func GetCounts(r io.Reader) Counts {
	bytesReader, bytesWriter := io.Pipe()
	wordsReader, wordsWriter := io.Pipe()
	linesReader, linesWriter := io.Pipe()

	w := io.MultiWriter(bytesWriter, wordsWriter, linesWriter)

	chBytes := make(chan int, 1)
	chWords := make(chan int, 1)
	chLines := make(chan int, 1)

	go func() {
		defer close(chBytes)
		chBytes <- CountBytes(bytesReader)
	}()
	go func() {
		defer close(chWords)
		chWords <- CountWords(wordsReader)
	}()
	go func() {
		defer close(chLines)
		chLines <- CountLines(linesReader)
	}()

	io.Copy(w, r)
	bytesWriter.Close()
	wordsWriter.Close()
	linesWriter.Close()

	bytesCount := <-chBytes
	linesCount := <-chLines
	wordsCount := <-chWords

	return Counts{
		Bytes: bytesCount,
		Lines: linesCount,
		Words: wordsCount,
	}
}

func GetCountsSinglePass(file io.Reader) Counts {
	res := Counts{}

	reader := bufio.NewReader(file)
	isInsideWord := false

	for {
		r, size, err := reader.ReadRune()
		if err != nil {
			break
		}

		res.Bytes += size
		if r == '\n' {
			res.Lines++
		}

		isSpace := unicode.IsSpace(r)

		if !isSpace && !isInsideWord {
			res.Words++

		}
		isInsideWord = !isSpace
	}

	return res
}

func CountFile(filename string) (Counts, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Counts{}, err
	}
	defer file.Close()

	counts := GetCounts(file)
	return counts, nil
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
