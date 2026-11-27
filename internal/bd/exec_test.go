package bd_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func TestMain(m *testing.M) {
	code := m.Run()
	bdtest.RemoveSeedTemplate()
	os.Exit(code)
}

func TestExecRunsBdInTheGivenDirectory(t *testing.T) {
	dir := bdtest.Seed(t)
	runner := bdtest.IsolatedExec(dir)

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

func TestExecReportsTheContextErrorOnlyWhenTheRunWasCutShort(t *testing.T) {
	timedOut, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	tests := []struct {
		name    string
		ctx     context.Context
		script  string
		wantErr error
	}{
		{
			name:    "a run the context cuts short returns the context error",
			ctx:     timedOut,
			script:  "sleep 10",
			wantErr: context.DeadlineExceeded,
		},
		{
			name:    "a run that finished before the context expired keeps its result",
			ctx:     expiredAfterRun{},
			script:  "echo done",
			wantErr: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// sh stands in for bd so the run's length is under the test's control.
			runner := bd.Exec{Dir: t.TempDir(), Path: "sh"}

			res, err := runner.Run(tt.ctx, "-c", tt.script)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Run error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && string(res.Stdout) != "done\n" {
				t.Errorf("Run stdout = %q, want %q", res.Stdout, "done\n")
			}
		})
	}
}

// expiredAfterRun is a context that never interrupts a command but reports
// itself expired, as a context does when its deadline passes between the
// command exiting and Run checking it.
type expiredAfterRun struct{ context.Context }

func (expiredAfterRun) Deadline() (time.Time, bool) { return time.Time{}, false }
func (expiredAfterRun) Done() <-chan struct{}       { return nil }
func (expiredAfterRun) Err() error                  { return context.DeadlineExceeded }
func (expiredAfterRun) Value(any) any               { return nil }

func TestExecReportsABinaryThatCannotBeRun(t *testing.T) {
	runner := bd.Exec{Dir: t.TempDir(), Path: "/nonexistent/bd"}

	_, err := runner.Run(context.Background(), "version")
	if !errors.Is(err, bd.ErrNotRunnable) {
		t.Errorf("error = %v, want it to wrap bd.ErrNotRunnable", err)
	}
}
