package counter_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jpotechin/counter"
	"github.com/jpotechin/counter/display"
)

func TestCountWords(t *testing.T) {

	testCases := []struct {
		name  string
		input string
		wants int
	}{
		{name: "5 words", input: "one two three four five", wants: 5},
		{name: "empty input", input: "", wants: 0},
		{name: "single space", input: " ", wants: 0},
		{name: "new line", input: "one two three\nfour five", wants: 5},
		{name: "extra space", input: "This is a sentence.  This is another", wants: 7},
		{name: "Prefix multiple space", input: "  Hello", wants: 1},
		{name: "Postfix multiple space", input: "Hello  ", wants: 1},
		{name: "tab character in code", input: "Hello\tWorld\n", wants: 2},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.input)
			result := counter.GetCounts(r).Words
			wants := tc.wants
			if result != wants {
				t.Logf("expected: %d got: %d", wants, result)
				t.Fail()
			}

		})
	}
}

func TestCountLines(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		wants int
	}{
		{
			name:  "Simple five words, 1 new line",
			input: "One Two Three Four Five\n",
			wants: 1,
		},
		{
			name:  "empty file",
			input: "",
			wants: 0,
		},
		{
			name:  "No new line",
			input: "One Two Three Four Five",
			wants: 0,
		},
		{
			name:  "No new line at end",
			input: "One Two Three Four Five\nSix",
			wants: 1,
		},
		{
			name:  "Multi newline string",
			input: "\n\n\n\n",
			wants: 4,
		},
		{
			name:  "Multi word line string",
			input: "One\nTwo\nThree\nFour\nFive\nSix\n",
			wants: 6,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.input)

			res := counter.GetCounts(r).Lines

			if res != tc.wants {
				t.Logf("expected: %d got: %d", tc.wants, res)
				t.Fail()
			}
		})
	}
}

func TestCountBytes(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		wants int
	}{
		{
			name:  "Simple five words",
			input: "One Two Three Four Five",
			wants: 23,
		},
		{
			name:  "empty file",
			input: "",
			wants: 0,
		},
		{
			name:  "all spaces",
			input: "       ",
			wants: 7,
		},
		{
			name:  "Multi newline string",
			input: "\n\n\n\n",
			wants: 4,
		},
		{
			name:  "Multi word line string",
			input: "One\nTwo\nThree\nFour\nFive\tSix\n",
			wants: 28,
		},
		{
			name:  "Unicode",
			input: "®©",
			wants: 4,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.input)

			res := counter.GetCounts(r).Bytes

			if res != tc.wants {
				t.Logf("expected: %d got: %d", tc.wants, res)
				t.Fail()
			}
		})
	}
}

func TestGetCounts(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		wants counter.Counts
	}{
		{
			name:  "Simple five words",
			input: "One Two Three Four Five\n",
			wants: counter.Counts{Lines: 1, Words: 5, Bytes: 24},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.input)

			res := counter.GetCounts(r)

			if res != tc.wants {
				t.Logf("expected: %d got: %d", tc.wants, res)
				t.Fail()
			}
		})
	}
}

func TestPrintCounts(t *testing.T) {
	type input struct {
		counts   counter.Counts
		opt      display.NewOptionsArgs
		filename []string
	}
	testCases := []struct {
		name  string
		input input
		wants string
	}{
		{
			name:  "Simple five words",
			input: input{counts: counter.Counts{Lines: 1, Words: 5, Bytes: 24}, filename: []string{"words.txt"}, opt: display.NewOptionsArgs{ShowBytes: true, ShowWords: true, ShowLines: true}},
			wants: "1\t5\t24\t words.txt\n",
		},
		{
			name:  "No file name",
			input: input{counts: counter.Counts{Lines: 1, Words: 4, Bytes: 20}, opt: display.NewOptionsArgs{ShowBytes: true, ShowWords: true, ShowLines: true}},
			wants: "1\t4\t20\n",
		},
		{
			name:  "Simple five words no option",
			input: input{counts: counter.Counts{Lines: 1, Words: 5, Bytes: 24}, filename: []string{"words.txt"}},
			wants: "1\t5\t24\t words.txt\n",
		},
		{
			name:  "Simple five words show lines",
			input: input{counts: counter.Counts{Lines: 1, Words: 5, Bytes: 24}, filename: []string{"words.txt"}, opt: display.NewOptionsArgs{ShowLines: true}},
			wants: "1\t words.txt\n",
		},
		{
			name:  "Simple five words show words",
			input: input{counts: counter.Counts{Lines: 1, Words: 5, Bytes: 24}, filename: []string{"words.txt"}, opt: display.NewOptionsArgs{ShowWords: true}},
			wants: "5\t words.txt\n",
		},
		{
			name:  "Simple five words show bytes",
			input: input{counts: counter.Counts{Lines: 1, Words: 5, Bytes: 24}, filename: []string{"words.txt"}, opt: display.NewOptionsArgs{ShowBytes: true}},
			wants: "24\t words.txt\n",
		},
		{
			name:  "Simple five words show bytes and line",
			input: input{counts: counter.Counts{Lines: 1, Words: 5, Bytes: 24}, filename: []string{"words.txt"}, opt: display.NewOptionsArgs{ShowBytes: true, ShowLines: true}},
			wants: "1\t24\t words.txt\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			buffer := &bytes.Buffer{}

			tc.input.counts.Print(buffer, display.NewOptions(tc.input.opt), tc.input.filename...)

			if buffer.String() != tc.wants {
				t.Logf("expected: %s got: %s", tc.wants, buffer.String())
				t.Fail()
			}
		})
	}
}

func TestAddCounts(t *testing.T) {
	type input struct {
		counts counter.Counts
		other  counter.Counts
	}
	testCases := []struct {
		name  string
		input input
		wants counter.Counts
	}{
		{
			name:  "Simple add by one",
			input: input{counts: counter.Counts{Lines: 1, Words: 5, Bytes: 24}, other: counter.Counts{Lines: 1, Words: 1, Bytes: 1}},
			wants: counter.Counts{Lines: 2, Words: 6, Bytes: 25},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			totals := tc.input.counts
			res := totals.Add(tc.input.other)

			if res != tc.wants {
				t.Logf("expected: %v got: %v", tc.wants, res)
				t.Fail()
			}
		})
	}
}

var benchData = []string{
	"This is a test data string\nthat spans across\nmultiple lines\n",
	"one two three\nfour five\nsix\nseven\neight\n",
	"this is a weird\n\n\n\n\n\n\n             string\n",
}

func BenchmarkGetCounts(b *testing.B) {
	for i := range b.N {
		data := benchData[i%len(benchData)]

		r := strings.NewReader(data)
		counter.GetCounts(r)
	}

}

func BenchmarkGetCountsSinglePass(b *testing.B) {
	for i := range b.N {
		data := benchData[i%len(benchData)]

		r := strings.NewReader(data)
		counter.GetCountsSinglePass(r)
	}
}
