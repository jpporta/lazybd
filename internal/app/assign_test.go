package app_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
	"github.com/jpporta/lazybd/internal/beads"
)

// assigneeInBd reads the Assignee of the Issue with id back through the real
// bd in dir, so a test sees what lazybd wrote rather than what it shows.
func assigneeInBd(t *testing.T, dir, id string) string {
	t.Helper()
	d, err := beads.NewGateway(bdtest.IsolatedExec(dir)).LoadDetail(context.Background(), id)
	if err != nil {
		t.Fatalf("reading %s back through bd: %v", id, err)
	}
	return d.Assignee
}

func TestAAssignsTheIssueUnderTheCursorToMe(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// keys put the cursor on id.
		keys, id string
	}{
		// seed-a.2.2 has no Assignee.
		{name: "an unassigned Issue", keys: "ljlj", id: "seed-a.2.2"},
		// seed-c is assigned to the person Riley Reviewer.
		{name: "an Issue assigned to someone else", keys: "jl", id: "seed-c"},
		// seed-a is a Top-level Epic, under the cursor at launch.
		{name: "a Top-level Epic", keys: "", id: "seed-a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := bdtest.Seed(t)
			s := launch(t, bdtest.IsolatedExec(dir))
			s.press(tt.keys)

			s.press("a")

			if got := assigneeInBd(t, dir, tt.id); got != bdtest.MeName {
				t.Errorf("after a on %s bd has its Assignee as %q, want %q", tt.id, got, bdtest.MeName)
			}
			if row := s.bodyLine(tt.id + " "); !strings.Contains(row, bdtest.MeName) {
				t.Errorf("after a the row of %s is %q, want it to show %q\nscreen:\n%s", tt.id, row, bdtest.MeName, s.screen())
			}
			if want := tt.id + " assigned to " + bdtest.MeName; s.line(want) == "" {
				t.Errorf("after a the screen does not say %q:\n%s", want, s.screen())
			}
		})
	}
}

func TestAOnAnIssueAssignedToMeUnassignsIt(t *testing.T) {
	t.Parallel()
	dir := bdtest.Seed(t)
	s := launch(t, bdtest.IsolatedExec(dir))
	// seed-a.1 is assigned to Me.
	s.press("l")

	s.press("a")

	if got := assigneeInBd(t, dir, "seed-a.1"); got != "" {
		t.Errorf("after a on seed-a.1 bd has its Assignee as %q, want none", got)
	}
	if row := s.bodyLine("seed-a.1 "); !strings.Contains(row, "unassigned") || strings.Contains(row, bdtest.MeName) {
		t.Errorf("after a the row of seed-a.1 is %q, want it unassigned\nscreen:\n%s", row, s.screen())
	}
	if want := "seed-a.1 unassigned"; s.line(want) == "" {
		t.Errorf("after a the screen does not say %q:\n%s", want, s.screen())
	}
}

func TestWhenBdRefusesTheAssignmentItsMessageIsShownAndTheViewIsUnchanged(t *testing.T) {
	t.Parallel()
	dir := bdtest.Seed(t)
	s := launch(t, bdtest.IsolatedExec(dir))
	// seed-a.2.1 is held in progress by the Agent go-backend-engineer, and bd
	// refuses to hand a live claim to someone else.
	// bd's message is longer than the terminal is wide; screen() fails the
	// test unless it fits.
	s.resize(60, 10)
	s.press("ljl")
	rows := []string{s.bodyLine("seed-a.2.1 "), s.bodyLine("seed-a.2.2 ")}

	s.press("a")

	if got := assigneeInBd(t, dir, "seed-a.2.1"); got != "go-backend-engineer" {
		t.Errorf("after a refused bd has the Assignee of seed-a.2.1 as %q, want go-backend-engineer", got)
	}
	// The start of bd's own message.
	if want := "cannot reassign seed-a.2.1"; s.line(want) == "" {
		t.Errorf("after a refused the screen does not show bd's message %q:\n%s", want, s.screen())
	}
	if got := []string{s.bodyLine("seed-a.2.1 "), s.bodyLine("seed-a.2.2 ")}; !slices.Equal(got, rows) {
		t.Errorf("after a refused the listing's rows are\n%q\nwant them unchanged as\n%q", got, rows)
	}
}

func TestTheMessageGoesAtTheNextKeyPress(t *testing.T) {
	t.Parallel()
	dir := bdtest.Seed(t)
	s := launch(t, bdtest.IsolatedExec(dir))
	s.press("jl")
	s.press("a")

	s.press("j")

	if line := s.line("seed-c assigned to"); line != "" {
		t.Errorf("after the next key the message is still shown: %q\nscreen:\n%s", line, s.screen())
	}
}

func TestAOnTheNoEpicEntryIssuesNoBdCommand(t *testing.T) {
	replay := bdtest.SeededReplay(t)
	s := launch(t, replay)
	s.press("j")
	before := len(replay.Calls())

	s.press("a")

	if calls := replay.Calls()[before:]; len(calls) != 0 {
		t.Errorf("a on (no epic) issued bd commands %q", calls)
	}
	if got := s.selected(); !strings.Contains(got, "(no epic)") {
		t.Errorf("after a the cursor is on %q, want (no epic)\nscreen:\n%s", got, s.screen())
	}
}
