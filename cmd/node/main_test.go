package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if got := run([]string{"--version"}, &stdout, &stderr); got != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", got, stderr.String())
	}
	if got, want := stdout.String(), version+"\n"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Errorf("unexpected stderr: %q", stderr.String())
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if got := run([]string{"--help"}, &stdout, &stderr); got != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", got, stderr.String())
	}
	if got := stdout.String(); !strings.Contains(got, "Usage:") || !strings.Contains(got, "--version") {
		t.Errorf("help does not document usage and --version: %q", got)
	}
	if stderr.Len() != 0 {
		t.Errorf("unexpected stderr: %q", stderr.String())
	}
}

func TestRunRejectsInvalidArgs(t *testing.T) {
	for _, tt := range []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "missing", args: []string{}, wantErr: "use --version"},
		{name: "unknown", args: []string{"--unknown"}, wantErr: "unknown flag: --unknown"},
		{name: "extra", args: []string{"--version", "extra"}, wantErr: `unknown command "extra"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != 2 {
				t.Errorf("exit code = %d, want 2", got)
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %q", stdout.String())
			}
			if got := stderr.String(); !strings.Contains(got, tt.wantErr) {
				t.Errorf("stderr = %q, want it to contain %q", got, tt.wantErr)
			}
		})
	}
}

func TestRunVersionWriteError(t *testing.T) {
	reader, writer := io.Pipe()
	defer writer.Close()
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	if got := run([]string{"--version"}, writer, &stderr); got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}
	if got := stderr.String(); !strings.Contains(got, io.ErrClosedPipe.Error()) {
		t.Errorf("stderr = %q, want the write error", got)
	}
}
