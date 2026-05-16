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

func main() {
	args := display.NewOptionsArgs{}

	flag.BoolVar(&args.ShowWords, "w", false, "Used to toggle whether or not to show word count")
	flag.BoolVar(&args.ShowLines, "l", false, "Used to toggle whether or not to show line count")
	flag.BoolVar(&args.ShowBytes, "c", false, "Used to toggle whether or not to show byte count")
	flag.BoolVar(&args.ShowHeader, "header", false, "Used to toggle whether or not to show header")

	flag.Parse()

	opts := display.NewOptions(args)

	tw := tabwriter.NewWriter(os.Stdout, 0, 8, 1, ' ', tabwriter.AlignRight)

	total := counter.Counts{}
	filenames := flag.Args()

	display.PrintHeader(tw, opts, len(filenames) > 0)

	didError := false

	wg := sync.WaitGroup{}
	wg.Add(len(filenames))

	l := sync.Mutex{}

	for _, filename := range filenames {
		go func() {
			defer wg.Done()
			counts, err := counter.CountFile(filename)

			if err != nil {
				fmt.Fprintln(tw, "counter:", err)
				didError = true
				return
			}
			l.Lock()
			defer l.Unlock()
			total = total.Add(counts)
			counts.Print(tw, opts, filename)

		}()
	}

	wg.Wait()

	if len(filenames) == 0 {
		counter.GetCounts(os.Stdin).Print(tw, opts)
	}

	if len(filenames) > 1 {
		total.Print(tw, opts, "total")
	}

	tw.Flush()

	if didError {
		os.Exit(1)
	}
}
