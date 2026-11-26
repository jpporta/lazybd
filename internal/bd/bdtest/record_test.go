package bdtest_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// The real bd on a freshly seeded database and the replay of the committed
// recordings must give the same output for every recorded command, once the
// real output is normalised the way recordings are.
func TestEveryRecordedReadGivesTheSameOutputThroughBothRunners(t *testing.T) {
	tests := []struct {
		name     string
		runner   func(t *testing.T) bd.Runner
		commands [][]string
		replay   func(t testing.TB) *bdtest.Replay
	}{
		{
			name:     "seeded database",
			runner:   func(t *testing.T) bd.Runner { return bdtest.IsolatedExec(bdtest.Seed(t)) },
			commands: bdtest.RecordedCommands,
			replay:   bdtest.SeededReplay,
		},
		{
			name:     "no database",
			runner:   func(t *testing.T) bd.Runner { return bdtest.IsolatedExec(bdtest.NoDatabase(t)) },
			commands: bdtest.NoDatabaseCommands,
			replay:   bdtest.NoDatabaseReplay,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertSameOutputThroughBothRunners(t, tt.runner(t), tt.commands, tt.replay(t))
		})
	}
}

// assertSameOutputThroughBothRunners records commands through the real bd
// runner and checks each against the committed recording replay serves.
func assertSameOutputThroughBothRunners(t *testing.T, real bd.Runner, commands [][]string, replay *bdtest.Replay) {
	t.Helper()
	fresh, err := bdtest.Record(context.Background(), real, commands)
	if err != nil {
		t.Fatalf("Record: %v", err)
	}

	for _, rec := range fresh {
		t.Run(strings.Join(rec.Args, " "), func(t *testing.T) {
			committed, err := replay.Run(context.Background(), rec.Args...)
			if err != nil {
				t.Fatalf("replay Run: %v", err)
			}
			if !sameResult(rec.Result, committed) {
				t.Errorf("real bd and the committed recording differ; if bd or the seed changed, rerun rerecord\nreal:\n%s%s\nrecorded:\n%s%s",
					rec.Stdout, rec.Stderr, committed.Stdout, committed.Stderr)
			}
		})
	}
}

func TestSeededRecordingsCoverEveryRecordedCommand(t *testing.T) {
	replay := bdtest.SeededReplay(t)
	for _, args := range bdtest.RecordedCommands {
		// A missing recording fails this test through the replay runner.
		_, _ = replay.Run(context.Background(), args...)
	}
}

func TestNoDatabaseRecordingsCoverEveryNoDatabaseCommand(t *testing.T) {
	replay := bdtest.NoDatabaseReplay(t)
	for _, args := range bdtest.NoDatabaseCommands {
		// A missing recording fails this test through the replay runner.
		_, _ = replay.Run(context.Background(), args...)
	}
}

// issueShape is the part of bd's list JSON this test needs to recognise each
// shape the seeded database must contain.
type issueShape struct {
	ID           string `json:"id"`
	Type         string `json:"issue_type"`
	Status       string `json:"status"`
	Assignee     string `json:"assignee"`
	Parent       string `json:"parent"`
	CommentCount int    `json:"comment_count"`
	Dependencies []struct {
		DependsOn string `json:"depends_on_id"`
		Type      string `json:"type"`
	} `json:"dependencies"`
}

// doneStatuses returns the statuses in beads' done category, from the
// recorded statuses: an Issue is Closed when its status is one of them.
func doneStatuses(t *testing.T) map[string]bool {
	t.Helper()
	res, err := bdtest.SeededReplay(t).Run(context.Background(), "statuses", "--json")
	if err != nil {
		t.Fatal(err)
	}
	type status struct {
		Name     string `json:"name"`
		Category string `json:"category"`
	}
	var statuses struct {
		BuiltIn []status `json:"built_in_statuses"`
		Custom  []status `json:"custom_statuses"`
	}
	if err := json.Unmarshal(res.Stdout, &statuses); err != nil {
		t.Fatalf("decoding statuses: %v", err)
	}
	done := map[string]bool{}
	for _, s := range append(statuses.BuiltIn, statuses.Custom...) {
		if s.Category == "done" {
			done[s.Name] = true
		}
	}
	return done
}

func TestSeededRecordingsContainEveryShapeTheTestsNeed(t *testing.T) {
	res, err := bdtest.SeededReplay(t).Run(context.Background(), "list", "--all", "--json", "-n", "0")
	if err != nil {
		t.Fatal(err)
	}
	var list []issueShape
	if err := json.Unmarshal(res.Stdout, &list); err != nil {
		t.Fatalf("decoding list: %v", err)
	}
	byID := map[string]issueShape{}
	for _, issue := range list {
		byID[issue.ID] = issue
	}
	// A Child's parent is the target of its parent-child dependency; the
	// top-level parent field is only a cross-check.
	parentOf := func(id string) string {
		for _, d := range byID[id].Dependencies {
			if d.Type == "parent-child" {
				return d.DependsOn
			}
		}
		return ""
	}
	parentFieldAgrees := func() bool {
		for id, issue := range byID {
			if issue.Parent != parentOf(id) {
				return false
			}
		}
		return true
	}
	done := doneStatuses(t)
	isClosed := func(id string) bool { return done[byID[id].Status] }
	blockedBy := func(id, blocker string) bool {
		for _, d := range byID[id].Dependencies {
			if d.Type == "blocks" && d.DependsOn == blocker {
				return true
			}
		}
		return false
	}

	tests := []struct {
		shape string
		ok    bool
	}{
		{"a Top-level Epic", byID["seed-a"].Type == "epic" && parentOf("seed-a") == ""},
		{"an Epic inside an Epic", byID["seed-a.2"].Type == "epic" && parentOf("seed-a.2") == "seed-a"},
		{"a grandchild of a Top-level Epic", parentOf("seed-a.2.1") == "seed-a.2"},
		{"a parent field agreeing with the parent-child dependency on every Issue", parentFieldAgrees()},
		{"No-epic Issues", parentOf("seed-c") == "" && byID["seed-c"].Type != "epic" && parentOf("seed-d") == "" && byID["seed-d"].Type != "epic"},
		{"a blocking dependency", blockedBy("seed-a.2.2", "seed-a.2.1") && blockedBy("seed-d", "seed-c")},
		{"comments", byID["seed-a.2.1"].CommentCount > 0 && byID["seed-c"].CommentCount > 0},
		{"a Closed Issue", isClosed("seed-a.3")},
		{"a Closed parent of an open Child", isClosed("seed-a.4") && parentOf("seed-a.4.1") == "seed-a.4" && !isClosed("seed-a.4.1")},
		{"an all-Closed Epic", byID["seed-b"].Type == "epic" && isClosed("seed-b") && isClosed("seed-b.1") && isClosed("seed-b.2")},
		{"an Issue assigned to Me", byID["seed-a.1"].Assignee == bdtest.MeName},
		{"an Issue assigned to another person", byID["seed-c"].Assignee == "Riley Reviewer"},
		{"an Issue assigned to an Agent name", byID["seed-a.2.1"].Assignee == "go-backend-engineer"},
		{"an unassigned Issue", byID["seed-d"].Assignee == "" && byID["seed-d"].ID != ""},
	}
	for _, tt := range tests {
		if !tt.ok {
			t.Errorf("seeded database lacks %s", tt.shape)
		}
	}
}
