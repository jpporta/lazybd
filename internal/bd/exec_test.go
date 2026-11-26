package bd_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func TestExecRunsBdInTheGivenDirectory(t *testing.T) {
	dir := bdtest.Seed(t)
	runner := bdtest.SeededExec(dir)

	tests := []struct {
		name         string
		args         []string
		wantExitZero bool
		wantOutput   string
	}{
		{
			name:         "a successful command returns its standard output",
			args:         []string{"where"},
			wantExitZero: true,
			wantOutput:   dir + "/.beads",
		},
		{
			name:         "a failing command returns its exit status and error text",
			args:         []string{"show", "seed-nope", "--json"},
			wantExitZero: false,
			wantOutput:   "seed-nope",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := runner.Run(context.Background(), tt.args...)
			if err != nil {
				t.Fatalf("Run(%v): %v", tt.args, err)
			}
			if (res.ExitCode == 0) != tt.wantExitZero {
				t.Errorf("exit code = %d, want zero: %v (stderr %q)", res.ExitCode, tt.wantExitZero, res.Stderr)
			}
			if out := string(res.Stdout) + string(res.Stderr); !strings.Contains(out, tt.wantOutput) {
				t.Errorf("output %q does not contain %q", out, tt.wantOutput)
			}
		})
	}
}

func TestExecReportsABinaryThatCannotBeRun(t *testing.T) {
	runner := bd.Exec{Dir: t.TempDir(), Path: "/nonexistent/bd"}

	_, err := runner.Run(context.Background(), "version")
	if !errors.Is(err, bd.ErrNotRunnable) {
		t.Errorf("error = %v, want it to wrap bd.ErrNotRunnable", err)
	}
}
