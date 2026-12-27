package main

import (
	"bytes"
	"errors"
	"io"
	"regexp"
	"testing"
)

func TestVersionOutput(t *testing.T) {
	var out bytes.Buffer
	cmd := versionCmd()
	cmd.SetArgs([]string{})
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	// A checkout with VCS metadata can report a module version instead of dev.
	if got := out.String(); !regexp.MustCompile(`^gorm-cli version \S+\n$`).MatchString(got) {
		t.Fatalf("unexpected version output: %q", got)
	}
}

func TestVersionWriteError(t *testing.T) {
	r, w := io.Pipe()
	r.Close()
	defer w.Close()

	cmd := versionCmd()
	cmd.SetArgs([]string{})
	cmd.SetOut(w)
	cmd.SetErr(io.Discard)
	if err := cmd.Execute(); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("version error = %v, want %v", err, io.ErrClosedPipe)
	}
}
