package main

import (
	"flag"
	"fmt"
	"os"
)

type DisplayOptions struct {
	ShowBytes bool
	ShowWords bool
	ShowLines bool
}

func (d DisplayOptions) ShouldShowBytes() bool {
	if !d.ShowBytes && !d.ShowWords && !d.ShowLines {
		return true
	}
	return d.ShowBytes
}

func (d DisplayOptions) ShouldShowWords() bool {
	if !d.ShowBytes && !d.ShowWords && !d.ShowLines {
		return true
	}
	return d.ShowWords
}

func (d DisplayOptions) ShouldShowLines() bool {
	if !d.ShowBytes && !d.ShowWords && !d.ShowLines {
		return true
	}
	return d.ShowLines
}

func main() {
	opts := DisplayOptions{}

	flag.BoolVar(&opts.ShowWords, "w", false, "Used to toggle whether or not to show word count")
	flag.BoolVar(&opts.ShowLines, "l", false, "Used to toggle whether or not to show line count")
	flag.BoolVar(&opts.ShowBytes, "c", false, "Used to toggle whether or not to show byte count")

	flag.Parse()

	total := Counts{}
	filenames := flag.Args()

	didError := false

	for _, filename := range filenames {
		counts, err := CountFile(filename)

		if err != nil {
			fmt.Fprintln(os.Stderr, "counter:", err)
			didError = true
			continue
		}

		total = total.Add(counts)

		counts.Print(os.Stdout, opts, filename)
	}

	if len(filenames) == 0 {
		GetCounts(os.Stdin).Print(os.Stdout, opts)
	}

	if len(filenames) > 1 {
		total.Print(os.Stdout, opts, "total")
	}
	if didError {
		os.Exit(1)
	}
}
