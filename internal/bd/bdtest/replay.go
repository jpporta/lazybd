package bdtest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jpporta/lazybd/internal/bd"
)

// Recording is the output bd produced for one command.
type Recording struct {
	Args     []string `json:"args"`
	Stdout   string   `json:"stdout"`
	Stderr   string   `json:"stderr"`
	ExitCode int      `json:"exit_code"`
}

// ErrNotRecorded is returned by Replay for a command it has no recording of.
var ErrNotRecorded = errors.New("no recording for bd command")

// Replay is a bd.Runner serving recorded output. A command with no recording
// fails the test that owns the Replay, so tests cannot silently depend on bd
// output that was never captured from the real bd.
type Replay struct {
	t    testing.TB
	recs []Recording

	mu    sync.Mutex
	calls [][]string
}

var _ bd.Runner = (*Replay)(nil)

// NewReplay returns a Replay serving recs and reporting unrecorded commands
// to t.
func NewReplay(t testing.TB, recs []Recording) *Replay {
	return &Replay{t: t, recs: recs}
}

// Run returns the recording whose arguments equal args exactly.
//
// Outcomes:
//
//	recorded command   -> recorded Result, nil
//	unrecorded command -> zero Result, error wrapping ErrNotRecorded; the test fails
func (r *Replay) Run(_ context.Context, args ...string) (bd.Result, error) {
	r.mu.Lock()
	r.calls = append(r.calls, slices.Clone(args))
	r.mu.Unlock()

	for _, rec := range r.recs {
		if slices.Equal(rec.Args, args) {
			return bd.Result{Stdout: []byte(rec.Stdout), Stderr: []byte(rec.Stderr), ExitCode: rec.ExitCode}, nil
		}
	}
	cmd := strings.Join(args, " ")
	r.t.Errorf("bd %s: no recording; add it to bdtest.RecordedCommands and regenerate the recordings (see AGENTS.md, Build & Test)", cmd)
	return bd.Result{}, fmt.Errorf("bd %s: %w", cmd, ErrNotRecorded)
}

// Calls returns the argument lists of every command issued, in order.
func (r *Replay) Calls() [][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.calls)
}
