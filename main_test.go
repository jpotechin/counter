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
			result, _ := CountWords(r)
			wants := tc.wants
			if result != wants {
				t.Logf("expected: %d got: %d", wants, result)
				t.Fail()
			}

		})
	}
}
