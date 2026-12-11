package main

import (
	"os"
	"os/exec"
	"testing"
)

// TestClosedStdoutDoesNotKillRita runs rita with its stdout connected to a pipe
// whose read end has already been closed, as happens when a downstream command
// in a pipeline (e.g. `head`) exits early.
func TestClosedStdoutDoesNotKillRita(t *testing.T) {
	if os.Getenv("RITA_TEST_CLOSED_STDOUT") == "1" {
		os.Args = []string{"rita", "help"}
		main()
		return
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
	defer w.Close()

	cmd := exec.Command(os.Args[0], "-test.run=^TestClosedStdoutDoesNotKillRita$")
	cmd.Env = append(os.Environ(), "RITA_TEST_CLOSED_STDOUT=1")
	cmd.Stdout = w

	if err := cmd.Run(); err != nil {
		t.Fatalf("rita exited with an error when stdout was closed: %v", err)
	}
}
