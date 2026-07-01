package display

import (
	"fmt"
	"io"
	"strings"
)

type NewOptionsArgs struct {
	ShowBytes  bool
	ShowWords  bool
	ShowLines  bool
	ShowHeader bool
}

type Options struct {
	args NewOptionsArgs
}

func NewOptions(args NewOptionsArgs) Options {
	return Options{args}
}

func (d Options) ShouldShowBytes() bool {
	if !d.args.ShowBytes && !d.args.ShowWords && !d.args.ShowLines {
		return true
	}
	return d.args.ShowBytes
}

func (d Options) ShouldShowWords() bool {
	if !d.args.ShowBytes && !d.args.ShowWords && !d.args.ShowLines {
		return true
	}
	return d.args.ShowWords
}

func (d Options) ShouldShowLines() bool {
	if !d.args.ShowBytes && !d.args.ShowWords && !d.args.ShowLines {
		return true
	}
	return d.args.ShowLines
}

func (d Options) ShouldShowHeader() bool {
	return d.args.ShowHeader
}

func PrintHeader(w io.Writer, opts Options, showFile bool) {
	if !opts.ShouldShowHeader() {
		return
	}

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

	if showFile {
		headers = append(headers, "file")
	}

	fmt.Fprintln(w, strings.Join(headers, "\t"))
}
