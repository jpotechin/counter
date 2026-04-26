package main

import (
	"strings"
	"testing"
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
			result := GetCounts(r).Words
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

			res := GetCounts(r).Lines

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

			res := GetCounts(r).Bytes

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
		wants Counts
	}{
		{
			name:  "Simple five words",
			input: "One Two Three Four Five\n",
			wants: Counts{Lines: 1, Words: 5, Bytes: 24},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.input)

			res := GetCounts(r)

			if res != tc.wants {
				t.Logf("expected: %d got: %d", tc.wants, res)
				t.Fail()
			}
		})
	}
}
