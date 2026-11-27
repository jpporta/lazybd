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

func closedTask(id, parent string) beads.Issue {
	issue := task(id, parent)
	issue.Status, issue.Closed = "closed", true
	return issue
}

// ids returns each entry's id, "(no epic)" for the No-epic Issues entry, with
// " ›" after a Drillable entry.
func ids(entries []tree.Entry) []string {
	var out []string
	for _, entry := range entries {
		id := entry.Issue.ID
		if entry.NoEpic {
			id = "(no epic)"
		}
		if entry.Drillable {
			id += " ›"
		}
		out = append(out, id)
	}
	return out
}

// find returns the entry of entries with id, failing the test when there is
// none.
func find(t *testing.T, entries []tree.Entry, id string) tree.Entry {
	t.Helper()
	for _, entry := range entries {
		if entry.Issue.ID == id || (entry.NoEpic && id == "(no epic)") {
			return entry
		}
	}
	t.Fatalf("no entry %s in %q", id, ids(entries))
	return tree.Entry{}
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

	top := tree.Top(snap, tree.Filter{})
	if got, want := ids(top), []string{"p.2", "p.10", "x ›"}; !slices.Equal(got, want) {
		t.Errorf("top level = %q, want %q", got, want)
	}
	x := tree.Children(snap, find(t, top, "x"), tree.Filter{})
	if got, want := ids(x), []string{"x.1", "x.2 ›", "x.10"}; !slices.Equal(got, want) {
		t.Errorf("x lists %q, want %q", got, want)
	}
	if got, want := ids(tree.Children(snap, find(t, x, "x.2"), tree.Filter{})), []string{"x.2.9", "x.2.10"}; !slices.Equal(got, want) {
		t.Errorf("x.2 lists %q, want %q", got, want)
	}
}

func TestTheNoEpicEntryListsTheTopLevelNoEpicIssues(t *testing.T) {
	snap := beads.Snapshot{Issues: []beads.Issue{
		epic("e", ""),
		task("e.1", "e"),
		task("e.1.1", "e.1"),
		task("n", ""),
		task("n.1", "n"),
		task("n.1.1", "n.1"),
		closedTask("n.2", "n"),
		closedTask("c", ""),
		task("c.1", "c"),
		task("m", ""),
		closedTask("z", ""),
	}}

	top := tree.Top(snap, tree.Filter{})
	if got, want := ids(top), []string{"e ›", "(no epic) ›"}; !slices.Equal(got, want) {
		t.Fatalf("top level = %q, want %q", got, want)
	}
	noEpic := find(t, top, "(no epic)")
	if noEpic.Closed != 3 || noEpic.Total != 8 {
		t.Errorf("(no epic) progress = %d/%d, want 3/8", noEpic.Closed, noEpic.Total)
	}

	// The Closed c stays because its Child is not Closed; the Closed z has no
	// such Child and is hidden. Nothing beneath the Epic e appears.
	listed := tree.Children(snap, noEpic, tree.Filter{})
	if got, want := ids(listed), []string{"c ›", "m", "n ›"}; !slices.Equal(got, want) {
		t.Errorf("(no epic) lists %q, want %q", got, want)
	}
	// The Closed leaf n.2 is hidden.
	if got, want := ids(tree.Children(snap, find(t, listed, "n"), tree.Filter{})), []string{"n.1 ›"}; !slices.Equal(got, want) {
		t.Errorf("n lists %q, want %q", got, want)
	}
}

func TestAnEntryWhoseChildrenAreAllHiddenIsNotDrillable(t *testing.T) {
	snap := beads.Snapshot{Issues: []beads.Issue{
		epic("e", ""),
		task("e.1", "e"),
		closedTask("e.1.1", "e.1"),
	}}

	e := find(t, tree.Top(snap, tree.Filter{}), "e")
	if got, want := ids(tree.Children(snap, e, tree.Filter{})), []string{"e.1"}; !slices.Equal(got, want) {
		t.Errorf("e lists %q, want %q", got, want)
	}
}

func TestReadyMineAndStatusFiltersCombine(t *testing.T) {
	with := func(issue beads.Issue, change func(*beads.Issue)) beads.Issue {
		change(&issue)
		return issue
	}
	snap := beads.Snapshot{Issues: []beads.Issue{
		epic("e", ""),
		with(task("e.1", "e"), func(i *beads.Issue) { i.Ready, i.Assignee = true, "Me" }),
		with(task("e.2", "e"), func(i *beads.Issue) { i.Ready, i.Assignee = true, "Someone" }),
		with(task("e.3", "e"), func(i *beads.Issue) { i.Assignee, i.Status = "Me", "blocked" }),
		with(task("e.4", "e"), func(i *beads.Issue) { i.Status = "blocked" }),
	}}
	e := find(t, tree.Top(snap, tree.Filter{}), "e")

	tests := []struct {
		name   string
		filter tree.Filter
		want   []string
	}{
		{name: "Ready", filter: tree.Filter{Ready: true}, want: []string{"e.1", "e.2"}},
		{name: "mine", filter: tree.Filter{Mine: true, Me: "Me"}, want: []string{"e.1", "e.3"}},
		{name: "Ready and mine", filter: tree.Filter{Ready: true, Mine: true, Me: "Me"}, want: []string{"e.1"}},
		{name: "a status", filter: tree.Filter{Status: "blocked"}, want: []string{"e.3", "e.4"}},
		{name: "a status and mine", filter: tree.Filter{Status: "blocked", Mine: true, Me: "Me"}, want: []string{"e.3"}},
		// Me unknown: nothing is assigned to Me, not even the unassigned e.4.
		{name: "mine with Me unknown", filter: tree.Filter{Mine: true}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ids(tree.Children(snap, e, tt.filter)); !slices.Equal(got, tt.want) {
				t.Errorf("e lists %q, want %q", got, tt.want)
			}
		})
	}
}
