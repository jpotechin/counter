package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/jpotechin/counter"
	"github.com/jpotechin/counter/display"
)

func main() {
	args := display.NewOptionsArgs{}

	flag.BoolVar(&args.ShowWords, "w", false, "Used to toggle whether or not to show word count")
	flag.BoolVar(&args.ShowLines, "l", false, "Used to toggle whether or not to show line count")
	flag.BoolVar(&args.ShowBytes, "c", false, "Used to toggle whether or not to show byte count")
	flag.BoolVar(&args.ShowHeader, "header", false, "Used to toggle whether or not to show header")

	flag.Parse()

	opts := display.NewOptions(args)

	wr := tabwriter.NewWriter(os.Stdout, 0, 8, 1, ' ', tabwriter.AlignRight)

	total := counter.Counts{}
	filenames := flag.Args()

	if opts.ShouldShowHeader() {
		headers := []string{}

		if opts.ShouldShowLines() {
			headers = append(headers, "lines")
		}

		if opts.ShouldShowWords() {
			headers = append(headers, "words")
		}

		if opts.ShouldShowBytes() {
			headers = append(headers, "bytes")
		}

		if len(filenames) > 0 {
			headers = append(headers, " file")
		}

		fmt.Fprintln(wr, strings.Join(headers, "\t"))
	}

	didError := false

	for _, filename := range filenames {
		counts, err := counter.CountFile(filename)

		if err != nil {
			fmt.Fprintln(wr, "counter:", err)
			didError = true
			continue
		}

		total = total.Add(counts)

		counts.Print(wr, opts, filename)
	}

	if len(filenames) == 0 {
		counter.GetCounts(os.Stdin).Print(wr, opts)
	}

	if len(filenames) > 1 {
		total.Print(wr, opts, "total")
	}

	wr.Flush()

	if didError {
		os.Exit(1)
	}
}
