package e2e

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestStd(t *testing.T) {
	cmd, err := getCommand()
	if err != nil {
		t.Fatal("Failed to create command", err)
	}

	output := &bytes.Buffer{}

	cmd.Stdin = strings.NewReader("one two three\n")
	cmd.Stdout = output

	if err := cmd.Run(); err != nil {
		t.Fatal("Failed to run command", err)
	}
	wants := "1 3 14\n"
	if wants != output.String() {
		t.Fatalf("stdout is not correct, wanted %q got %q", wants, output.String())
	}

}

func TestSingleFile(t *testing.T) {

	file, err := os.CreateTemp("", "counter-test-*")

	if err != nil {
		t.Fatal("couldn't create temp file")
	}

	defer os.Remove(file.Name())

	_, err = file.WriteString("foo bar baz\nbaz bar foo\none two three")

	if err != nil {
		t.Fatal("could not write to temp file")
	}

	err = file.Close()

	if err != nil {
		t.Fatal("could not close file")
	}

	cmd, err := getCommand(file.Name())
	if err != nil {
		t.Fatal("Failed to create command", err)
	}

	output := &bytes.Buffer{}
	cmd.Stdout = output

	if err := cmd.Run(); err != nil {
		t.Fatal("failed to run command")
	}

	wants := fmt.Sprintf(" 2 9 37 %s\n", file.Name())

	if output.String() != wants {
		t.Fatalf("stdout is not correct, wanted %q got %q", wants, output.String())
	}
}

func TestNoExist(t *testing.T) {
	cmd, err := getCommand("noexist.txt")

	if err != nil {
		t.Fatal("could not create command")
	}

	stderr := &bytes.Buffer{}
	stdout := &bytes.Buffer{}
	cmd.Stderr = stderr
	cmd.Stdout = stdout

	wantsStderr := "counter: open noexist.txt: no such file or directory\n"
	wantsStdout := ""

	err = cmd.Run()

	if err == nil {
		t.Log("failed to run command:", err)
		t.Fail()
	}

	if err.Error() != "exit status 1" {
		t.Log("expected error of exit status 1. got:", err.Error())
		t.Fail()
	}

	if stderr.String() != wantsStderr {
		t.Fatalf("Stderr is not correct, wanted %q got %q", wantsStderr, stderr.String())
	}

	if stdout.String() != wantsStdout {
		t.Fatalf("Stderr is not correct, wanted %q got %q", wantsStdout, stdout.String())
	}
}

func TestFlags(t *testing.T) {
	file, err := createFile("one two three four file\none two three\n")

	if err != nil {
		t.Fatal("could not create file")
	}
	defer os.Remove(file.Name())

	testCases := []struct {
		name  string
		wants string
		flags []string
	}{
		{
			name:  "line flag",
			wants: fmt.Sprintf(" 2 %s\n", file.Name()),
			flags: []string{"-l"},
		},
		{
			name:  "bytes flag",
			wants: fmt.Sprintf(" 38 %s\n", file.Name()),
			flags: []string{"-c"},
		},
		{
			name:  "words flag",
			wants: fmt.Sprintf(" 8 %s\n", file.Name()),
			flags: []string{"-w"},
		},
	}

	for _, tc := range testCases {

		t.Run(tc.name, func(t *testing.T) {
			inputs := append(tc.flags, file.Name())
			cmd, err := getCommand(inputs...)
			if err != nil {
				t.Log("failed to get command:", err)
				t.Fail()
			}

			stdout := &bytes.Buffer{}
			cmd.Stdout = stdout
			if err := cmd.Run(); err != nil {
				t.Log("failed to run command:", err)
				t.Fail()
			}

			output := stdout.String()

			if output != tc.wants {
				t.Fatalf("output did not match expectation: got %q wanted %q", output, tc.wants)
			}
		})
	}
}
