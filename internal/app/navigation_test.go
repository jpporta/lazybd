package app_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func TestGgAndGJumpToTheFirstAndLastEntryOfTheFocusedPane(t *testing.T) {
	tests := []struct {
		name          string
		keys          string
		selectedIssue string
		selectedEpic  string
	}{
		{name: "G selects the last Issues row", keys: "lG", selectedIssue: "seed-a.4.1", selectedEpic: "Checkout redesign"},
		{name: "gg selects the first Issues row", keys: "ljjjgg", selectedIssue: "seed-a.1 ", selectedEpic: "Checkout redesign"},
		{name: "G selects the last Epics entry", keys: "G", selectedIssue: "seed-c", selectedEpic: "(no epic)"},
		{name: "gg selects the first Epics entry", keys: "jgg", selectedIssue: "seed-a.1 ", selectedEpic: "Checkout redesign"},
		{name: "a single g does nothing", keys: "lGg", selectedIssue: "seed-a.4.1", selectedEpic: "Checkout redesign"},
		{name: "g then another key then g is not gg", keys: "ljjjgkg", selectedIssue: "seed-a.2.1", selectedEpic: "Checkout redesign"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.press(tt.keys)

			if line := s.paneLine("Issues", selectionMarker); !strings.Contains(line, tt.selectedIssue) {
				t.Errorf("after %q the selected Issues row is %q, want the one with %q\nscreen:\n%s", tt.keys, line, tt.selectedIssue, s.screen())
			}
			if line := s.paneLine("Epics", selectionMarker); !strings.Contains(line, tt.selectedEpic) {
				t.Errorf("after %q the selected Epics entry is %q, want the one with %q\nscreen:\n%s", tt.keys, line, tt.selectedEpic, s.screen())
			}
		})
	}
}

func TestCtrlDAndCtrlUMoveTheSelectionHalfAPage(t *testing.T) {
	tests := []struct {
		name string
		// height is the terminal's height. Each pane shows height-3 rows
		// below its top border and heading and above its bottom border.
		height        int
		keys          string
		ctrl          string
		selectedIssue string
		selectedEpic  string
	}{
		{name: "ctrl-d moves down half of a 4-row page", height: 7, keys: "l", ctrl: "d", selectedIssue: "seed-a.2.1", selectedEpic: "Checkout redesign"},
		{name: "ctrl-d moves down half of a 6-row page", height: 9, keys: "l", ctrl: "d", selectedIssue: "seed-a.2.2", selectedEpic: "Checkout redesign"},
		{name: "ctrl-d again moves down another half page", height: 7, keys: "l", ctrl: "dd", selectedIssue: "seed-a.4 ", selectedEpic: "Checkout redesign"},
		{name: "ctrl-d stops at the last row", height: 7, keys: "l", ctrl: "ddd", selectedIssue: "seed-a.4.1", selectedEpic: "Checkout redesign"},
		{name: "ctrl-u moves up half a page", height: 7, keys: "lG", ctrl: "u", selectedIssue: "seed-a.2.2", selectedEpic: "Checkout redesign"},
		{name: "ctrl-u stops at the first row", height: 7, keys: "lj", ctrl: "u", selectedIssue: "seed-a.1 ", selectedEpic: "Checkout redesign"},
		{name: "ctrl-d moves the Epics selection", height: 7, keys: "", ctrl: "d", selectedIssue: "seed-c", selectedEpic: "(no epic)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(120, tt.height)

			s.press(tt.keys)
			for _, r := range tt.ctrl {
				s.pressKey(tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl})
			}

			if line := s.paneLine("Issues", selectionMarker); !strings.Contains(line, tt.selectedIssue) {
				t.Errorf("after %q and ctrl %q the selected Issues row is %q, want the one with %q\nscreen:\n%s", tt.keys, tt.ctrl, line, tt.selectedIssue, s.screen())
			}
			if line := s.paneLine("Epics", selectionMarker); !strings.Contains(line, tt.selectedEpic) {
				t.Errorf("after %q and ctrl %q the selected Epics entry is %q, want the one with %q\nscreen:\n%s", tt.keys, tt.ctrl, line, tt.selectedEpic, s.screen())
			}
		})
	}
}

// resize tells lazybd the terminal is now width by height cells.
func (s *session) resize(width, height int) {
	s.run(func() tea.Msg { return tea.WindowSizeMsg{Width: width, Height: height} })
}
