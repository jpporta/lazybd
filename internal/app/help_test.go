package app_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// keyMap is lazybd's key map as the epic lists it: each key as the help
// overlay spells it, and a word or phrase its help line must contain.
var keyMap = []struct {
	key  string
	says string
}{
	{key: "l", says: "drill into"},
	{key: "h", says: "up"},
	{key: "-", says: "up"},
	{key: "j", says: "down"},
	{key: "k", says: "up"},
	{key: "gg", says: "first"},
	{key: "G", says: "last"},
	{key: "ctrl-d", says: "half a page"},
	{key: "ctrl-u", says: "half a page"},
	{key: "Enter", says: "detail"},
	{key: "Esc", says: "close"},
	{key: "a", says: "assign to Me"},
	{key: "A", says: "Assignee"},
	{key: "t", says: "status"},
	{key: "p", says: "priority"},
	{key: "d", says: "reopen"},
	{key: "/", says: "filter"},
	{key: "R", says: "Ready"},
	{key: "m", says: "Me"},
	{key: "f", says: "status"},
	{key: "c", says: "Closed"},
	{key: "r", says: "refresh"},
	{key: "?", says: "help"},
	{key: "q", says: "quit"},
}

// esc is the Esc key, which press cannot spell.
var esc = tea.KeyPressMsg{Code: tea.KeyEscape}

func TestQuestionMarkOpensHelpListingEveryBinding(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	s.press("?")

	for _, b := range keyMap {
		if line := s.bindingLine(b.key); !strings.Contains(line, b.says) {
			t.Errorf("help line for %s is %q, want one saying %q\nscreen:\n%s", b.key, line, b.says, s.screen())
		}
	}
}

func TestHelpMentionsNoPaneFocusOrZoom(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	s.press("?")

	help := strings.ToLower(s.screen())
	for _, gone := range []string{"pane", "focus", "zoom"} {
		if strings.Contains(help, gone) {
			t.Errorf("help mentions %q:\n%s", gone, s.screen())
		}
	}
}

// bindingLine returns the screen line that starts with key, ignoring borders
// and indentation, or "" when there is none.
func (s *session) bindingLine(key string) string {
	for l := range strings.Lines(s.screen()) {
		fields := strings.Fields(strings.Trim(l, " │┃\n"))
		if len(fields) > 0 && fields[0] == key {
			return strings.TrimRight(l, "\n")
		}
	}
	return ""
}

func TestClosingHelpReturnsToTheListingWithTheCursorUnchanged(t *testing.T) {
	tests := []struct {
		name  string
		close tea.KeyPressMsg
	}{
		{name: "Esc", close: esc},
		{name: "?", close: tea.KeyPressMsg{Code: '?', Text: "?"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.press("lj")
			before := s.screen()

			s.press("?")
			if s.screen() == before {
				t.Fatalf("? did not open help:\n%s", s.screen())
			}
			s.pressKey(tt.close)

			if got := s.screen(); got != before {
				t.Errorf("after closing help with %s the screen is:\n%s\nwant the screen from before help:\n%s", tt.name, got, before)
			}
		})
	}
}

func TestKeysOtherThanEscAndQuestionMarkDoNotActWhileHelpIsOpen(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.overflows = "lazybd-dl6.6" // help runs past the bottom of a 7-row terminal
	s.resize(120, 7)
	s.press("ljl")
	before := s.screen()

	s.press("?")
	inHelp := s.screen()
	s.press("hjkGgg-lq")
	s.pressKey(tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
	s.pressKey(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	s.pressKey(enter)

	if s.quit {
		t.Fatal("q quit lazybd while help was open")
	}
	if got := s.screen(); got != inHelp {
		t.Errorf("keys changed the help screen to:\n%s\nwant:\n%s", got, inHelp)
	}
	s.pressKey(esc)
	if got := s.screen(); got != before {
		t.Errorf("keys pressed in help acted on the listing; after Esc the screen is:\n%s\nwant:\n%s", got, before)
	}
}

func TestCtrlCQuitsWhileHelpIsOpen(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press("?")

	s.pressKey(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})

	if !s.quit {
		t.Errorf("lazybd did not quit on ctrl+c with help open:\n%s", s.screen())
	}
}
