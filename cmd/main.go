package main

import (
	"flag"
	"fmt"
	"os"
	"sync"
	"text/tabwriter"

	"github.com/jpotechin/counter"
	"github.com/jpotechin/counter/display"
)

type FileCountsResult struct {
	counts   counter.Counts
	filename string
}

func main() {
	args := display.NewOptionsArgs{}

	flag.BoolVar(&args.ShowWords, "w", false, "Used to toggle whether or not to show word count")
	flag.BoolVar(&args.ShowLines, "l", false, "Used to toggle whether or not to show line count")
	flag.BoolVar(&args.ShowBytes, "c", false, "Used to toggle whether or not to show byte count")
	flag.BoolVar(&args.ShowHeader, "header", false, "Used to toggle whether or not to show header")

	flag.Parse()

	opts := display.NewOptions(args)

	tw := tabwriter.NewWriter(os.Stdout, 0, 8, 1, ' ', tabwriter.AlignRight)

	totals := counter.Counts{}
	filenames := flag.Args()

	display.PrintHeader(tw, opts, len(filenames) > 0)

	didError := false

	wg := sync.WaitGroup{}
	wg.Add(len(filenames))
	ch := make(chan FileCountsResult)

	for _, filename := range filenames {
		go func() {
			defer wg.Done()
			counts, err := counter.CountFile(filename)

			if err != nil {
				fmt.Fprintln(tw, "counter:", err)
				didError = true
				return
			}

			ch <- FileCountsResult{counts: counts, filename: filename}
		}()
	}

	go func() {
		wg.Wait()
		close(ch)
	}()
	for res := range ch {
		totals = totals.Add(res.counts)
		res.counts.Print(tw, opts, res.filename)
	}

	if len(filenames) == 0 {
		counter.GetCounts(os.Stdin).Print(tw, opts)
	}

	if len(filenames) > 1 {
		totals.Print(tw, opts, "total")
	}

	tw.Flush()

	if didError {
		os.Exit(1)
	}
}
