package app_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// closedInBd reads the status and close reason of the Issue with id back
// through the real bd in dir, so a test sees what lazybd wrote rather than
// what it shows.
func closedInBd(t *testing.T, dir, id string) (status, reason string) {
	t.Helper()
	res, err := bdtest.IsolatedExec(dir).Run(context.Background(), "show", id, "--json")
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("reading %s back through bd: %v %s", id, err, res.Stderr)
	}
	var shown []struct {
		Status      string `json:"status"`
		CloseReason string `json:"close_reason"`
	}
	if err := json.Unmarshal(res.Stdout, &shown); err != nil || len(shown) != 1 {
		t.Fatalf("decoding bd show %s: %v\n%s", id, err, res.Stdout)
	}
	return shown[0].Status, shown[0].CloseReason
}

// closePrompt is text the close prompt shows.
const closePrompt = "Close seed-a.1"

func TestDOpensAReasonPromptAndEscIssuesNoWrite(t *testing.T) {
	replay := bdtest.SeededReplay(t)
	s := launch(t, replay)
	// seed-a.1 is not Closed.
	s.press("l")
	before := len(replay.Calls())

	s.press("d")

	if s.line(closePrompt) == "" || s.line("reason") == "" {
		t.Errorf("after d the screen shows no prompt for a reason to close seed-a.1:\n%s", s.screen())
	}

	s.press("q")
	s.pressKey(esc)

	if calls := replay.Calls()[before:]; len(calls) != 0 {
		t.Errorf("d, typing and Esc issued bd commands %q", calls)
	}
	if s.quit {
		t.Errorf("q typed into the close prompt quit lazybd")
	}
	if s.line(closePrompt) != "" {
		t.Errorf("after Esc the close prompt is still shown:\n%s", s.screen())
	}
	if got := s.selected(); !strings.Contains(got, "seed-a.1") {
		t.Errorf("after Esc the cursor is on %q, want seed-a.1\nscreen:\n%s", got, s.screen())
	}
}

func TestEnterAtTheClosePromptClosesTheIssue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, reason string
	}{
		{name: "with a reason", reason: "Merged into the payment step."},
		{name: "with no reason", reason: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := bdtest.Seed(t)
			s := launch(t, bdtest.IsolatedExec(dir))
			// seed-a.1 is the first Child of seed-a; seed-a.2 follows it.
			s.press("l")

			s.press("d")
			s.press(tt.reason)
			s.pressKey(enter)

			status, reason := closedInBd(t, dir, "seed-a.1")
			if status != "closed" {
				t.Errorf("after closing bd has seed-a.1 as %q, want closed", status)
			}
			if tt.reason != "" && reason != tt.reason {
				t.Errorf("after closing bd has the close reason of seed-a.1 as %q, want %q", reason, tt.reason)
			}
			if want := "seed-a.1 closed"; s.line(want) == "" {
				t.Errorf("after closing the screen does not say %q:\n%s", want, s.screen())
			}
			if row := s.bodyLine("Collapse address and payment steps"); row != "" {
				t.Errorf("with Closed Issues hidden the closed seed-a.1 is still listed: %q\nscreen:\n%s", row, s.screen())
			}
			if got := s.selected(); !strings.Contains(got, "seed-a.2") {
				t.Errorf("after closing the cursor is on %q, want the neighbour seed-a.2\nscreen:\n%s", got, s.screen())
			}
		})
	}
}

func TestDOnAClosedIssueReopensItWithoutAPrompt(t *testing.T) {
	t.Parallel()
	dir := bdtest.Seed(t)
	s := launch(t, bdtest.IsolatedExec(dir))
	// With Closed shown, seed-a.3 (Closed) is the third Child of seed-a.
	s.press("cljj")
	if got := s.selected(); !strings.Contains(got, "seed-a.3") {
		t.Fatalf("the cursor is on %q, want seed-a.3\nscreen:\n%s", got, s.screen())
	}

	s.press("d")

	if status, _ := closedInBd(t, dir, "seed-a.3"); status != "open" {
		t.Errorf("after d on the Closed seed-a.3 bd has it as %q, want open", status)
	}
	if want := "seed-a.3 reopened"; s.line(want) == "" {
		t.Errorf("after reopening the screen does not say %q:\n%s", want, s.screen())
	}
	if s.line("Close seed-a.3") != "" {
		t.Errorf("d on a Closed Issue opened the close prompt:\n%s", s.screen())
	}
}

func TestWhenBdRefusesToCloseItsMessageIsShown(t *testing.T) {
	t.Parallel()
	dir := bdtest.Seed(t)
	s := launch(t, bdtest.IsolatedExec(dir))
	// seed-a, a Top-level Epic under the cursor at launch, has Children that
	// are not Closed, and bd refuses to close it without --force.
	s.resize(60, 10)

	s.press("d")
	s.pressKey(enter)

	if status, _ := closedInBd(t, dir, "seed-a"); status != "open" {
		t.Errorf("after a refused close bd has seed-a as %q, want open", status)
	}
	if want := "cannot close seed-a"; s.line(want) == "" {
		t.Errorf("after a refused close the screen does not show bd's message %q:\n%s", want, s.screen())
	}
	if got := s.selected(); !strings.Contains(got, "seed-a") {
		t.Errorf("after a refused close the cursor is on %q, want seed-a\nscreen:\n%s", got, s.screen())
	}
}

func TestDOnTheNoEpicEntryDoesNothing(t *testing.T) {
	replay := bdtest.SeededReplay(t)
	s := launch(t, replay)
	s.press("j")
	before := len(replay.Calls())

	s.press("d")

	if calls := replay.Calls()[before:]; len(calls) != 0 {
		t.Errorf("d on (no epic) issued bd commands %q", calls)
	}
	if s.line("reason") != "" {
		t.Errorf("d on (no epic) opened the close prompt:\n%s", s.screen())
	}
	if got := s.selected(); !strings.Contains(got, "(no epic)") {
		t.Errorf("after d the cursor is on %q, want (no epic)\nscreen:\n%s", got, s.screen())
	}
}
