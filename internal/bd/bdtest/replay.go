package bdtest

import (
	"bytes"
	"context"
	"encoding/json"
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
	Args []string
	bd.Result
}

// recordingJSON is how a Recording is stored: output as text, so the
// recordings file stays readable and diffable.
type recordingJSON struct {
	Args     []string `json:"args"`
	Stdout   string   `json:"stdout"`
	Stderr   string   `json:"stderr"`
	ExitCode int      `json:"exit_code"`
}

// MarshalJSON stores r with its output as text.
func (r Recording) MarshalJSON() ([]byte, error) {
	return json.Marshal(recordingJSON{
		Args:     r.Args,
		Stdout:   string(r.Stdout),
		Stderr:   string(r.Stderr),
		ExitCode: r.ExitCode,
	})
}

// UnmarshalJSON reads a Recording stored by MarshalJSON.
func (r *Recording) UnmarshalJSON(data []byte) error {
	var stored recordingJSON
	if err := json.Unmarshal(data, &stored); err != nil {
		return err
	}
	*r = Recording{
		Args:   stored.Args,
		Result: bd.Result{Stdout: []byte(stored.Stdout), Stderr: []byte(stored.Stderr), ExitCode: stored.ExitCode},
	}
	return nil
}

// errNotRecorded is returned by Replay for a command it has no recording of.
var errNotRecorded = errors.New("no recording for bd command")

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
//	unrecorded command -> zero Result, error; the test fails
func (r *Replay) Run(_ context.Context, args ...string) (bd.Result, error) {
	r.mu.Lock()
	r.calls = append(r.calls, slices.Clone(args))
	r.mu.Unlock()

	for _, rec := range r.recs {
		if slices.Equal(rec.Args, args) {
			// Copies, so a caller changing its output cannot change the recording.
			return bd.Result{Stdout: bytes.Clone(rec.Stdout), Stderr: bytes.Clone(rec.Stderr), ExitCode: rec.ExitCode}, nil
		}
	}
	cmd := strings.Join(args, " ")
	r.t.Errorf("bd %s: no recording; add it to bdtest.RecordedCommands and regenerate the recordings (see AGENTS.md, Build & Test)", cmd)
	return bd.Result{}, fmt.Errorf("bd %s: %w", cmd, errNotRecorded)
}

// Calls returns the argument lists of every command issued, in order.
func (r *Replay) Calls() [][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.calls)
}
