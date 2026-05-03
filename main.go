package main

import (
	"fmt"
	"os"
)

func main() {

	total := Counts{}
	filenames := os.Args[1:]

	didError := false

	for _, filename := range filenames {
		counts, err := CountFile(filename)

		if err != nil {
			fmt.Fprintln(os.Stderr, "counter:", err)
			didError = true
			continue
		}

		total = total.Add(counts)

		counts.Print(os.Stdout, filename)
	}

	if len(filenames) == 0 {
		GetCounts(os.Stdin).Print(os.Stdout)
	}

	if len(filenames) > 1 {
		total.Print(os.Stdout, "total")
	}
	if didError {
		os.Exit(1)
	}
}
