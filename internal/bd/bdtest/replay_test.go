package bdtest_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func TestReplayServesTheRecordedOutputOfARecordedCommand(t *testing.T) {
	recs := []bdtest.Recording{
		{Args: []string{"list", "--json"}, Result: bd.Result{Stdout: []byte("[]\n")}},
		{Args: []string{"show", "x-1", "--json"}, Result: bd.Result{Stderr: []byte("Error: no issue found\n"), ExitCode: 1}},
	}
	replay := bdtest.NewReplay(t, recs)

	tests := []struct {
		args []string
		want bd.Result
	}{
		{args: []string{"list", "--json"}, want: bd.Result{Stdout: []byte("[]\n"), Stderr: []byte{}}},
		{args: []string{"show", "x-1", "--json"}, want: bd.Result{Stdout: []byte{}, Stderr: []byte("Error: no issue found\n"), ExitCode: 1}},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			got, err := replay.Run(context.Background(), tt.args...)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			if !sameResult(got, tt.want) {
				t.Errorf("Run(%v) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}

func TestReplayRecordsTheCommandsIssued(t *testing.T) {
	replay := bdtest.NewReplay(t, []bdtest.Recording{{Args: []string{"ready", "--json"}, Result: bd.Result{Stdout: []byte("[]")}}})

	_, _ = replay.Run(context.Background(), "ready", "--json")
	_, _ = replay.Run(context.Background(), "ready", "--json")

	got := fmt.Sprint(replay.Calls())
	if want := "[[ready --json] [ready --json]]"; got != want {
		t.Errorf("Calls() = %s, want %s", got, want)
	}
}

func TestReplayFailsTheTestWhenACommandHasNoRecording(t *testing.T) {
	spy := &failureSpy{TB: t}
	replay := bdtest.NewReplay(spy, []bdtest.Recording{{Args: []string{"list", "--json"}}})

	_, err := replay.Run(context.Background(), "list", "--json", "--all")

	if err == nil {
		t.Error("Run of an unrecorded command returned no error")
	}
	if len(spy.failures) != 1 || !strings.Contains(spy.failures[0], "list --json --all") {
		t.Errorf("test failures = %q, want one naming the unrecorded command", spy.failures)
	}
}

func TestReplayInReversedOrderReversesEveryJSONArrayItServes(t *testing.T) {
	t.Setenv(bdtest.ReverseOrderEnv, "1")
	recs := []bdtest.Recording{
		{Args: []string{"list", "--json"}, Result: bd.Result{Stdout: []byte(`[{"id":"x-1","labels":["a","b"]},{"id":"x-2","labels":[]}]`)}},
		{Args: []string{"show", "x-9"}, Result: bd.Result{Stdout: []byte("not json [1,2]\n"), Stderr: []byte("Error: [x]\n"), ExitCode: 1}},
	}
	replay := bdtest.NewReplay(t, recs)

	tests := []struct {
		args []string
		want string
	}{
		{args: []string{"list", "--json"}, want: `[{"id":"x-2","labels":[]},{"id":"x-1","labels":["b","a"]}]`},
		{args: []string{"show", "x-9"}, want: "not json [1,2]\n"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			got, err := replay.Run(context.Background(), tt.args...)
			if err != nil {
				t.Fatalf("Run: %v", err)
			}
			if string(got.Stdout) != tt.want {
				t.Errorf("Run(%v) stdout = %s, want %s", tt.args, got.Stdout, tt.want)
			}
		})
	}
}

// sameResult reports whether two results carry the same output and exit
// status, treating nil and empty output alike.
func sameResult(a, b bd.Result) bool {
	return bytes.Equal(a.Stdout, b.Stdout) && bytes.Equal(a.Stderr, b.Stderr) && a.ExitCode == b.ExitCode
}

// failureSpy captures failures reported to a testing.TB so a test can assert
// that the replay runner fails the test using it.
type failureSpy struct {
	testing.TB
	failures []string
}

func (s *failureSpy) Errorf(format string, args ...any) {
	s.failures = append(s.failures, fmt.Sprintf(format, args...))
}
