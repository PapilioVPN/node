package main

import (
	"bytes"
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

func TestRunRejectsInvalidArgs(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
	}{
		{name: "missing"},
		{name: "unknown", args: []string{"--unknown"}},
		{name: "extra", args: []string{"--version", "extra"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(tt.args, &stdout, &stderr); got != 2 {
				t.Errorf("exit code = %d, want 2", got)
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %q", stdout.String())
			}
			if got, want := stderr.String(), "Usage: node --version\n"; got != want {
				t.Errorf("stderr = %q, want %q", got, want)
			}
		})
	}
}
