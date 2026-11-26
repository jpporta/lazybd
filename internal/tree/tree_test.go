package tree_test

import (
	"slices"
	"testing"

	"github.com/jpporta/lazybd/internal/beads"
	"github.com/jpporta/lazybd/internal/tree"
)

func epic(id, parent string) beads.Issue {
	return beads.Issue{ID: id, Type: "epic", Status: "open", Parent: parent}
}

func task(id, parent string) beads.Issue {
	return beads.Issue{ID: id, Type: "task", Status: "open", Parent: parent}
}

// rowIDs returns each row's id, indented two spaces per level of depth.
func rowIDs(rows []tree.Row) []string {
	var out []string
	for _, row := range rows {
		indent := ""
		for range row.Depth {
			indent += "  "
		}
		out = append(out, indent+row.Issue.ID)
	}
	return out
}

func epicIDs(entries []tree.EpicEntry) []string {
	var out []string
	for _, entry := range entries {
		if entry.NoEpic {
			out = append(out, "(no epic)")
			continue
		}
		out = append(out, entry.Epic.ID)
	}
	return out
}

func TestIdsAreOrderedByEachNumericSegment(t *testing.T) {
	// p.10 and p.2 are Top-level Epics that were once Children of p: an id
	// keeps its segments when its Issue is moved.
	snap := beads.Snapshot{Issues: []beads.Issue{
		epic("p.10", ""),
		epic("p.2", ""),
		epic("x", ""),
		task("x.10", "x"),
		task("x.2", "x"),
		task("x.2.10", "x.2"),
		task("x.2.9", "x.2"),
		task("x.1", "x"),
	}}

	epics := tree.Epics(snap)
	if got, want := epicIDs(epics), []string{"p.2", "p.10", "x"}; !slices.Equal(got, want) {
		t.Errorf("Epics pane = %q, want %q", got, want)
	}

	got := rowIDs(tree.Issues(snap, epics[2]))
	want := []string{"x.1", "x.2", "  x.2.9", "  x.2.10", "x.10"}
	if !slices.Equal(got, want) {
		t.Errorf("Issues pane = %q, want %q", got, want)
	}
}
