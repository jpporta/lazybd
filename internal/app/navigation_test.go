package app_test

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// At launch the cursor is on seed-a, whose listing is seed-a.1, seed-a.2 and
// seed-a.4; "(no epic)" lists seed-c then seed-d.

func TestMovingTheCursorInAListing(t *testing.T) {
	tests := []struct {
		name     string
		keys     string
		selected string
	}{
		{name: "the first row is under the cursor at launch", keys: "", selected: "seed-a "},
		{name: "j moves down", keys: "j", selected: "(no epic)"},
		{name: "j stops at the last row", keys: "jj", selected: "(no epic)"},
		{name: "k moves up", keys: "jk", selected: "seed-a "},
		{name: "k stops at the first row", keys: "k", selected: "seed-a "},
		{name: "a drilled-into listing starts on its first row", keys: "l", selected: "seed-a.1 "},
		{name: "j moves down a drilled-into listing", keys: "ljj", selected: "seed-a.4 "},
		{name: "j stops at its last row", keys: "ljjj", selected: "seed-a.4 "},
		{name: "k moves up a drilled-into listing", keys: "ljjk", selected: "seed-a.2 "},
		{name: "G moves to the last row", keys: "lG", selected: "seed-a.4 "},
		{name: "gg moves to the first row", keys: "ljjgg", selected: "seed-a.1 "},
		{name: "a single g does nothing", keys: "lGg", selected: "seed-a.4 "},
		{name: "g then another key then g is not gg", keys: "lGgkg", selected: "seed-a.2 "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.press(tt.keys)

			if line := s.selected(); !strings.Contains(line, tt.selected) {
				t.Errorf("after %q the row under the cursor is %q, want the one with %q\nscreen:\n%s", tt.keys, line, tt.selected, s.screen())
			}
		})
	}
}

func TestCtrlDAndCtrlUMoveTheCursorHalfAPage(t *testing.T) {
	tests := []struct {
		name string
		// height is the terminal's height. A listing shows height-2 rows
		// between its header and the status line.
		height   int
		keys     string
		ctrl     string
		selected string
	}{
		{name: "ctrl-d moves down half of a 2-row page", height: 4, keys: "l", ctrl: "d", selected: "seed-a.2 "},
		{name: "ctrl-d moves down half of a 4-row page", height: 6, keys: "l", ctrl: "d", selected: "seed-a.4 "},
		{name: "ctrl-d again moves down another half page", height: 4, keys: "l", ctrl: "dd", selected: "seed-a.4 "},
		{name: "ctrl-d stops at the last row", height: 4, keys: "l", ctrl: "ddd", selected: "seed-a.4 "},
		{name: "ctrl-u moves up half a page", height: 4, keys: "lG", ctrl: "u", selected: "seed-a.2 "},
		{name: "ctrl-u stops at the first row", height: 4, keys: "lj", ctrl: "uu", selected: "seed-a.1 "},
		{name: "ctrl-d moves in the top-level listing", height: 4, keys: "", ctrl: "d", selected: "(no epic)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(120, tt.height)

			s.press(tt.keys)
			for _, r := range tt.ctrl {
				s.pressKey(ctrl(r))
			}

			if line := s.selected(); !strings.Contains(line, tt.selected) {
				t.Errorf("after %q and ctrl %q the row under the cursor is %q, want the one with %q\nscreen:\n%s", tt.keys, tt.ctrl, line, tt.selected, s.screen())
			}
		})
	}
}

func TestAListingTallerThanTheTerminalKeepsTheCursorInView(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	// Two rows of seed-a's three fit between the header and the status line.
	s.resize(120, 4)

	s.press("lG")
	if got, want := s.listed(), []string{"seed-a.2 ›", "seed-a.4 ›"}; !slices.Equal(got, want) {
		t.Errorf("after G the listing shows %q, want %q\nscreen:\n%s", got, want, s.screen())
	}

	s.press("gg")
	if got, want := s.listed(), []string{"seed-a.1", "seed-a.2 ›"}; !slices.Equal(got, want) {
		t.Errorf("after gg the listing shows %q, want %q\nscreen:\n%s", got, want, s.screen())
	}
}

func TestJBeforeTheSnapshotLoadsLeavesTheFirstRowUnderTheCursor(t *testing.T) {
	s, startup := start(t, bdtest.SeededReplay(t))

	s.press("j")
	s.run(startup)

	if line := s.selected(); !strings.Contains(line, "seed-a ") {
		t.Errorf("after j before loading the row under the cursor is %q, want seed-a's\nscreen:\n%s", line, s.screen())
	}
}

func TestLOnARowWithoutChildrenDoesNothing(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press("l") // the cursor is on seed-a.1, which has no Children
	before := s.screen()

	s.press("l")

	if got := s.screen(); got != before {
		t.Errorf("l on seed-a.1 changed the screen to:\n%s\nwant:\n%s", got, before)
	}
}

func TestGoingUpReturnsToTheParentListingWithTheCursorOnTheNodeDrilledOutOf(t *testing.T) {
	tests := []struct {
		name     string
		keys     string
		header   string
		selected string
	}{
		{name: "- from a Top-level Epic", keys: "l-", header: "/", selected: "seed-a "},
		{name: "h from a Top-level Epic", keys: "lh", header: "/", selected: "seed-a "},
		{name: "- from (no epic)", keys: "jlj-", header: "/", selected: "(no epic)"},
		{name: "- from an Epic inside an Epic", keys: "ljlj-", header: "/seed-a", selected: "seed-a.2 "},
		{name: "h from the last row", keys: "lGlh", header: "/seed-a", selected: "seed-a.4 "},
		{name: "h twice reaches the top level", keys: "ljlhh", header: "/", selected: "seed-a "},
		{name: "drilling in again starts on the first row", keys: "jlj-l", header: "/(no epic)", selected: "seed-c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.press(tt.keys)

			if got := s.header(); got != tt.header {
				t.Errorf("after %q the header is %q, want %q\nscreen:\n%s", tt.keys, got, tt.header, s.screen())
			}
			if line := s.selected(); !strings.Contains(line, tt.selected) {
				t.Errorf("after %q the row under the cursor is %q, want the one with %q\nscreen:\n%s", tt.keys, line, tt.selected, s.screen())
			}
		})
	}
}

func TestGoingUpAtTheTopLevelDoesNothing(t *testing.T) {
	for _, key := range []string{"-", "h"} {
		t.Run(key, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.press("j")
			before := s.screen()

			s.press(key)

			if got := s.screen(); got != before {
				t.Errorf("%s at the top level changed the screen to:\n%s\nwant:\n%s", key, got, before)
			}
			if s.quit {
				t.Errorf("%s at the top level quit lazybd", key)
			}
		})
	}
}

func TestEscInAListingDoesNothing(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press("lj")
	before := s.screen()

	s.pressKey(esc)

	if got := s.screen(); got != before {
		t.Errorf("Esc in a listing changed the screen to:\n%s\nwant:\n%s", got, before)
	}
}

// resize tells lazybd the terminal is now width by height cells. From then
// on, screen checks that every screen fits in that terminal.
func (s *session) resize(width, height int) {
	s.width, s.height = width, height
	s.run(func() tea.Msg { return tea.WindowSizeMsg{Width: width, Height: height} })
}
