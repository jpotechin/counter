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
	err      error
	idx      int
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

	ch := CountFiles(filenames)

	results := make([]FileCountsResult, len(filenames))

	for res := range ch {
		results[res.idx] = res
	}

	for _, res := range results {
		if res.err != nil {
			didError = true
			fmt.Fprintln(os.Stderr, "counter:", res.err)
			continue
		}
		totals = totals.Add(res.counts)
		res.counts.Print(tw, opts, res.filename)
	}

	if len(filenames) == 0 {
		counter.GetCounts(os.Stdin).Print(tw, opts)
	}

	if len(filenames) > 1 {
		totals.Print(tw, opts, "totals")
	}

	tw.Flush()

	if didError {
		os.Exit(1)
	}
}

func CountFiles(filenames []string) <-chan FileCountsResult {
	ch := make(chan FileCountsResult)

	wg := sync.WaitGroup{}
	wg.Add(len(filenames))

	for i, filename := range filenames {
		go func(filename string) {
			defer wg.Done()
			res, err := counter.CountFile(filename)

			ch <- FileCountsResult{
				counts:   res,
				filename: filename,
				err:      err,
				idx:      i,
			}
		}(filename)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	return ch
}
