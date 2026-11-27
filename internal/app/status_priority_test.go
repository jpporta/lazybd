package app_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
	"github.com/jpporta/lazybd/internal/beads"
)

// detailInBd reads the Issue with id back through the real bd in dir, so a
// test sees what lazybd wrote rather than what it shows.
func detailInBd(t *testing.T, dir, id string) beads.Detail {
	t.Helper()
	d, err := beads.NewGateway(bdtest.IsolatedExec(dir)).LoadDetail(context.Background(), id)
	if err != nil {
		t.Fatalf("reading %s back through bd: %v", id, err)
	}
	return d
}

// setStatus opens the status menu with t, moves its cursor from the first
// entry down to the one containing name, and picks it with Enter. It does not
// rely on the order the menu lists statuses in.
func (s *session) setStatus(name string) {
	s.t.Helper()
	s.press("tgg")
	for range 20 {
		if strings.Contains(s.selected(), " "+name) {
			s.pressKey(enter)
			return
		}
		s.press("j")
	}
	s.t.Fatalf("the status menu has no entry %q\nscreen:\n%s", name, s.screen())
}

func TestTListsTheStatusesBeadsReportsForThisRepository(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 20)

	s.press("t")

	// The built-in statuses and the seeded custom status "shipped".
	for _, status := range []string{"open", "in_progress", "blocked", "deferred", "closed", "pinned", "hooked", "shipped"} {
		if s.line(" "+status) == "" {
			t.Errorf("the status menu does not list %q\nscreen:\n%s", status, s.screen())
		}
	}
	if s.line("any status") != "" {
		t.Errorf("the status menu t opens offers \"any status\", which is no status to set\nscreen:\n%s", s.screen())
	}
	if s.line("seed-a") == "" {
		t.Errorf("the status menu does not name the Issue it sets the status of\nscreen:\n%s", s.screen())
	}
}

func TestPickingAStatusSetsItOnTheIssueUnderTheCursor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// keys put the cursor on id.
		keys, id, status string
	}{
		// seed-c is open, and first under (no epic), listed after the Closed seed-b.
		{name: "a built-in status", keys: "jjl", id: "seed-c", status: "blocked"},
		// The custom status is set like any other.
		{name: "a custom status", keys: "jjl", id: "seed-c", status: "shipped"},
		// seed-a is a Top-level Epic, under the cursor at launch.
		{name: "on a Top-level Epic", keys: "", id: "seed-a", status: "deferred"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := bdtest.Seed(t)
			s := launch(t, bdtest.IsolatedExec(dir))
			// Closed Issues stay listed, so a done status keeps the row.
			s.press("c" + tt.keys)

			s.setStatus(tt.status)

			if got := detailInBd(t, dir, tt.id).Status; got != tt.status {
				t.Errorf("after setting %s on %s bd has its status as %q", tt.status, tt.id, got)
			}
			if want := tt.id + " status set to " + tt.status; s.line(want) == "" {
				t.Errorf("after t the screen does not say %q:\n%s", want, s.screen())
			}
			s.press("t")
			if got := s.selected(); !strings.Contains(got, " "+tt.status) {
				t.Errorf("reopened, the status menu has its cursor on %q, want the refreshed status %s\nscreen:\n%s", got, tt.status, s.screen())
			}
		})
	}
}

func TestPAndADigitSetThePriority(t *testing.T) {
	t.Parallel()
	dir := bdtest.Seed(t)
	s := launch(t, bdtest.IsolatedExec(dir))
	// seed-c has priority 0.
	s.press("jl")

	s.press("p3")

	if got := detailInBd(t, dir, "seed-c").Priority; got != 3 {
		t.Errorf("after p3 on seed-c bd has its priority as %d, want 3", got)
	}
	if row := s.bodyLine("seed-c "); !strings.Contains(row, "P3") {
		t.Errorf("after p3 the row of seed-c is %q, want it to show P3\nscreen:\n%s", row, s.screen())
	}
	if want := "seed-c priority set to P3"; s.line(want) == "" {
		t.Errorf("after p3 the screen does not say %q:\n%s", want, s.screen())
	}
}

func TestPAsksForThePriority(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(60, 10)

	s.press("p")

	if s.line("seed-a") == "" || s.line("0-4") == "" {
		t.Errorf("after p the screen does not ask for seed-a's priority from 0 to 4:\n%s", s.screen())
	}
}

func TestClosingTheStatusMenuOrPriorityPromptIssuesNoWrite(t *testing.T) {
	tests := []struct {
		name string
		keys string
		last tea.KeyPressMsg
	}{
		{name: "Esc at the status menu", keys: "tj", last: esc},
		{name: "Esc at the priority prompt", keys: "p", last: esc},
		{name: "a key outside 0-4 at the priority prompt", keys: "p", last: tea.KeyPressMsg{Code: '5', Text: "5"}},
		{name: "a letter at the priority prompt", keys: "p", last: tea.KeyPressMsg{Code: 'x', Text: "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replay := bdtest.SeededReplay(t)
			s := launch(t, replay)
			s.press("jl")
			listing := s.screen()
			before := len(replay.Calls())

			s.press(tt.keys)
			s.pressKey(tt.last)

			if calls := replay.Calls()[before:]; len(calls) != 0 {
				t.Errorf("after %s bd ran %q, want no command", tt.name, calls)
			}
			if got := s.screen(); got != listing {
				t.Errorf("after %s the screen is\n%s\nwant the listing back as\n%s", tt.name, got, listing)
			}
		})
	}
}

func TestWhenBdRefusesTheStatusItsMessageIsShownAndTheViewIsUnchanged(t *testing.T) {
	t.Parallel()
	dir := bdtest.Seed(t)
	s := launch(t, bdtest.IsolatedExec(dir))
	// bd refuses to close seed-a, a Top-level Epic with open Children.
	s.resize(80, 12)
	rows := []string{s.bodyLine("seed-a "), s.bodyLine("(no epic)")}

	s.setStatus("closed")

	if got := detailInBd(t, dir, "seed-a").Status; got != "open" {
		t.Errorf("after closing refused bd has the status of seed-a as %q, want open", got)
	}
	// The start of bd's own message.
	if want := "cannot close seed-a"; s.line(want) == "" {
		t.Errorf("after closing refused the screen does not show bd's message %q:\n%s", want, s.screen())
	}
	if got := []string{s.bodyLine("seed-a "), s.bodyLine("(no epic)")}; !slices.Equal(got, rows) {
		t.Errorf("after closing refused the listing's rows are\n%q\nwant them unchanged as\n%q", got, rows)
	}
}

func TestTAndPOnTheNoEpicEntryDoNothing(t *testing.T) {
	for _, keys := range []string{"t", "p", "p1"} {
		t.Run(keys, func(t *testing.T) {
			replay := bdtest.SeededReplay(t)
			s := launch(t, replay)
			s.press("j")
			listing := s.screen()
			before := len(replay.Calls())

			s.press(keys)

			if calls := replay.Calls()[before:]; len(calls) != 0 {
				t.Errorf("%s on (no epic) issued bd commands %q", keys, calls)
			}
			if got := s.screen(); got != listing {
				t.Errorf("after %s on (no epic) the screen is\n%s\nwant it unchanged as\n%s", keys, got, listing)
			}
		})
	}
}
