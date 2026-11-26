package bdtest

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/jpporta/lazybd/internal/bd"
)

// RecordedCommands are the bd commands whose output from the seeded database
// is recorded for SeededReplay. A test that needs another command adds it here
// and regenerates the recordings; recordings are never edited by hand.
var RecordedCommands = [][]string{
	{"list", "--all", "--json", "-n", "0"},
	{"ready", "--json", "-n", "0"},
	{"statuses", "--json"},
	{"show", "seed-a", "--json", "--include-comments"},
	{"show", "seed-a.1", "--json", "--include-comments"},
	{"show", "seed-a.2", "--json", "--include-comments"},
	{"show", "seed-a.2.1", "--json", "--include-comments"},
	{"show", "seed-a.2.2", "--json", "--include-comments"},
	{"show", "seed-a.3", "--json", "--include-comments"},
	{"show", "seed-a.4", "--json", "--include-comments"},
	{"show", "seed-a.4.1", "--json", "--include-comments"},
	{"show", "seed-b", "--json", "--include-comments"},
	{"show", "seed-b.1", "--json", "--include-comments"},
	{"show", "seed-b.2", "--json", "--include-comments"},
	{"show", "seed-c", "--json", "--include-comments"},
	{"show", "seed-d", "--json", "--include-comments"},
	{"show", "seed-nope", "--json", "--include-comments"},
}

// SeededRecordingsPath is where the recordings of RecordedCommands live,
// relative to this package's directory.
const SeededRecordingsPath = "recordings/seeded.json"

//go:embed recordings/seeded.json
var seededRecordings []byte

// Record runs each command through runner and returns what it produced.
// Commands that exit non-zero are recorded too; only a runner error aborts.
func Record(ctx context.Context, runner bd.Runner, commands [][]string) ([]Recording, error) {
	recs := make([]Recording, 0, len(commands))
	for _, args := range commands {
		res, err := runner.Run(ctx, args...)
		if err != nil {
			return nil, fmt.Errorf("recording bd %v: %w", args, err)
		}
		recs = append(recs, Recording{
			Args:     slices.Clone(args),
			Stdout:   string(res.Stdout),
			Stderr:   string(res.Stderr),
			ExitCode: res.ExitCode,
		})
	}
	return recs, nil
}

// SeededReplay returns a Replay serving the committed recordings taken from
// the seeded database.
func SeededReplay(t testing.TB) *Replay {
	t.Helper()
	var recs []Recording
	if err := json.Unmarshal(seededRecordings, &recs); err != nil {
		t.Fatalf("decoding %s: %v", SeededRecordingsPath, err)
	}
	return NewReplay(t, recs)
}
