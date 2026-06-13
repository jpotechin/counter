package e2e

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func TestStd(t *testing.T) {
	if binPath == "" {
		t.Fatal("test binary path was not initialized")
	}

	cmd := exec.Command(binPath)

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
