package app_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// views are the screens a resize must re-lay out, each opened from launch.
// fills says whether the view fills the terminal, putting the status line on
// its last row; help is drawn only as tall as it needs.
var views = []struct {
	name  string
	open  func(s *session)
	fills bool
}{
	{name: "the top-level listing", open: func(s *session) {}, fills: true},
	{name: "a nested listing", open: func(s *session) { s.press("ljl") }, fills: true},
	// seed-a has the longest description of the seeded Issues.
	{name: "a detail page", open: func(s *session) { s.open(atSeedA) }, fills: true},
	{name: "help", open: func(s *session) { s.press("?") }},
}

func TestAResizeReLaysOutEveryViewToFitTheTerminal(t *testing.T) {
	// From wide to a tmux side pane and below: screen fails the test when a
	// line is wider or the screen taller than the terminal.
	sizes := []struct{ width, height int }{{200, 50}, {60, 20}, {40, 12}, {24, 6}, {12, 3}}
	for _, v := range views {
		for _, size := range sizes {
			t.Run(fmt.Sprintf("%s at %dx%d", v.name, size.width, size.height), func(t *testing.T) {
				s := launch(t, bdtest.SeededReplay(t))
				s.resize(120, 30)
				v.open(s)

				s.resize(size.width, size.height)

				if lines := strings.Split(s.screen(), "\n"); v.fills && len(lines) != size.height {
					t.Errorf("the screen is %d lines tall, want it to fill the %d-row terminal:\n%s", len(lines), size.height, s.screen())
				}
			})
		}
	}
}

func TestAtANarrowWidthEachRowKeepsItsIdPriorityAssigneeAndMarker(t *testing.T) {
	tests := []struct {
		id   string
		keys string
		want []string
	}{
		{id: "seed-a ", keys: "", want: []string{"2/7", drillableMarker}},
		{id: "seed-a.1 ", keys: "l", want: []string{"P2", bdtest.MeName}},
		{id: "seed-a.2 ", keys: "l", want: []string{drillableMarker}},
		{id: "seed-a.2.1 ", keys: "ljl", want: []string{"P2", "go-backend-engineer"}},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(40, 12)
			s.press(tt.keys)

			line := s.bodyLine(tt.id)
			if line == "" {
				t.Fatalf("no row shows %q at 40 columns:\n%s", tt.id, s.screen())
			}
			for _, want := range tt.want {
				if !strings.Contains(line, want) {
					t.Errorf("row %q does not contain %q at 40 columns", line, want)
				}
			}
		})
	}
}

func TestAtANarrowWidthTheDetailPageWrapsRatherThanCutsItsText(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(40, 40)

	s.open(atSeedA21)

	page := s.page()
	for _, want := range []string{"Add card provider", "seed-a.2.1", "go-backend-engineer"} {
		if !strings.Contains(page, want) {
			t.Errorf("the detail page at 40 columns does not show %q:\n%s", want, s.screen())
		}
	}
	if strings.Contains(page, "…") {
		t.Errorf("the detail page at 40 columns cuts a line:\n%s", s.screen())
	}
}

func TestTheListingAndCursorSurviveAResize(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(120, 30)
	s.press("lj")

	for _, size := range []struct{ width, height int }{{40, 12}, {200, 50}} {
		s.resize(size.width, size.height)

		if got := s.header(); got != "/seed-a" {
			t.Errorf("after a resize to %dx%d the header is %q, want /seed-a", size.width, size.height, got)
		}
		if got := s.selected(); !strings.Contains(got, "seed-a.2 ") {
			t.Errorf("after a resize to %dx%d the row under the cursor is %q, want seed-a.2", size.width, size.height, got)
		}
	}
}

func TestAShorterTerminalKeepsTheCursorInView(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(120, 30)
	s.press("lG")

	// One row fits between the header and the status line.
	s.resize(120, 3)

	if got := s.listed(); len(got) != 1 || got[0] != "seed-a.4 "+drillableMarker {
		t.Errorf("after shrinking the terminal the listing shows %q, want the row under the cursor, seed-a.4\n%s", got, s.screen())
	}
}

func TestTheDetailScrollPositionSurvivesAResize(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(120, 12)
	s.open(atSeedA)
	s.press("jjj")
	first := s.body()[0]

	// seed-a's detail is still longer than the taller terminal.
	s.resize(120, 14)

	if got := s.body()[0]; got != first {
		t.Errorf("after a resize the detail page starts at %q, want %q where it was scrolled to\n%s", got, first, s.screen())
	}
}
