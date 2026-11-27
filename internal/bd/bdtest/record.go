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
var RecordedCommands = append([][]string{
	{"create", "--dry-run", "--json", "lazybd: who is Me"},
	{"list", "--all", "--json", "-n", "0"},
	{"ready", "--json", "-n", "0"},
	{"statuses", "--json"},
	{"where", "--json"},
}, showCommands(append(slices.Clone(seededIDs), "seed-nope"))...)

// NoDatabaseCommands are the bd commands whose output in a directory with no
// beads database is recorded for NoDatabaseReplay: the reads lazybd makes at
// launch. Like RecordedCommands, they are regenerated, never edited by hand.
var NoDatabaseCommands = [][]string{
	{"create", "--dry-run", "--json", "lazybd: who is Me"},
	{"list", "--all", "--json", "-n", "0"},
	{"statuses", "--json"},
	{"where", "--json"},
}

// seededIDs are the ids of every Issue in the seeded database, in the order
// scripts/seed-db.sh creates them.
var seededIDs = []string{
	"seed-a", "seed-a.1", "seed-a.2", "seed-a.2.1", "seed-a.2.2", "seed-a.3", "seed-a.4", "seed-a.4.1",
	"seed-b", "seed-b.1", "seed-b.2",
	"seed-c", "seed-d",
}

func showCommands(ids []string) [][]string {
	cmds := make([][]string, 0, len(ids))
	for _, id := range ids {
		cmds = append(cmds, []string{"show", id, "--json", "--include-comments", "--include-dependents", "--brief-deps"})
	}
	return cmds
}

// seededRecordingsPath is where the recordings of RecordedCommands live,
// relative to this package's directory.
const seededRecordingsPath = "recordings/seeded.json"

//go:embed recordings/seeded.json
var seededRecordings []byte

// noDatabaseRecordingsPath is where the recordings of NoDatabaseCommands
// live, relative to this package's directory.
const noDatabaseRecordingsPath = "recordings/no-database.json"

//go:embed recordings/no-database.json
var noDatabaseRecordings []byte

// Record runs each command through runner and returns what it produced, with
// the JSON on standard output normalised so that recording the same seed twice
// gives the same recordings (see normaliser). Commands that exit non-zero are
// recorded too; only a runner error aborts.
func Record(ctx context.Context, runner bd.Runner, commands [][]string) ([]Recording, error) {
	norm := newNormaliser()
	recs := make([]Recording, 0, len(commands))
	for _, args := range commands {
		res, err := runner.Run(ctx, args...)
		if err != nil {
			return nil, fmt.Errorf("recording bd %v: %w", args, err)
		}
		if res.Stdout, err = norm.output(res.Stdout); err != nil {
			return nil, fmt.Errorf("recording bd %v: %w", args, err)
		}
		recs = append(recs, Recording{Args: slices.Clone(args), Result: res})
	}
	return recs, nil
}

// SeededReplay returns a Replay serving the committed recordings taken from
// the seeded database.
func SeededReplay(t testing.TB) *Replay {
	t.Helper()
	return committedReplay(t, seededRecordings, seededRecordingsPath)
}

// NoDatabaseReplay returns a Replay serving the committed recordings taken in
// a directory with no beads database.
func NoDatabaseReplay(t testing.TB) *Replay {
	t.Helper()
	return committedReplay(t, noDatabaseRecordings, noDatabaseRecordingsPath)
}

// committedReplay returns a Replay serving the recordings in data, read from
// the committed file at path.
func committedReplay(t testing.TB, data []byte, path string) *Replay {
	t.Helper()
	var recs []Recording
	if err := json.Unmarshal(data, &recs); err != nil {
		t.Fatalf("decoding %s: %v", path, err)
	}
	return NewReplay(t, recs)
}
