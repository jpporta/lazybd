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
	{key: "J", says: "scroll the detail"},
	{key: "K", says: "scroll the detail"},
	{key: "Enter", says: "detail"},
	{key: "Esc", says: "close"},
	{key: "a", says: "assign to Me"},
	{key: "A", says: "Assignee"},
	{key: "t", says: "status"},
	{key: "p", says: "priority"},
	{key: "d", says: "reopen"},
	{key: "y", says: `copy "seed-a"`},
	{key: "Y", says: `copy "/implement-spec seed-a"`},
	{key: "/", says: "filter"},
	{key: "e", says: "Ready"},
	{key: "m", says: "Me"},
	{key: "f", says: "status"},
	{key: "c", says: "Closed"},
	{key: "r", says: "refresh"},
	{key: "R", says: "reload the config"},
	{key: "?", says: "help"},
	{key: "q", says: "quit"},
}

// esc is the Esc key, which press cannot spell.
var esc = tea.KeyPressMsg{Code: tea.KeyEscape}

func TestQuestionMarkOpensHelpListingEveryBinding(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	// Tall enough for every binding without scrolling.
	s.resize(120, 50)

	s.press("?")

	for _, b := range keyMap {
		if line := s.bindingLine(b.key); !strings.Contains(line, b.says) {
			t.Errorf("help line for %s is %q, want one saying %q\nscreen:\n%s", b.key, line, b.says, s.screen())
		}
	}
}

// TestHelpListsEveryKeyOfEachActionInTheBuiltInOrder pins the whole help
// screen, so that changing where its lines come from leaves it as it was. An
// action bound to several keys, such as go up on h and -, has a line for each
// key, and a key that does something else on the detail page, as - does,
// says both on its one line.
func TestHelpListsEveryKeyOfEachActionInTheBuiltInOrder(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(120, 50)

	s.press("?")

	want := `╭──────────────────────────────────────────────────────────────────╮
│ Help                                                             │
│                                                                  │
│ Navigation                                                       │
│   j       move the cursor down, or scroll the detail page down   │
│   k       move the cursor up, or scroll the detail page up       │
│   gg      move to the first row, or the top of the detail page   │
│   G       move to the last row, or the bottom of the detail page │
│   ctrl-d  move down half a page                                  │
│   ctrl-u  move up half a page                                    │
│   J       scroll the detail beside the listing down              │
│   K       scroll the detail beside the listing up                │
│   l       drill into the row under the cursor                    │
│   h       go up one level                                        │
│   -       go up one level, or back from the detail page          │
│   Enter   open the detail page of the row under the cursor       │
│   Esc     close what is open on top, or clear the text filter    │
│                                                                  │
│ Actions                                                          │
│   a       assign to Me, or unassign when assigned to Me          │
│   A       pick an Assignee                                       │
│   t       set the status                                         │
│   p       set the priority                                       │
│   d       close, or reopen a Closed Issue                        │
│   y       copy "seed-a"                                          │
│   Y       copy "/implement-spec seed-a"                          │
│                                                                  │
│ Filters                                                          │
│   /       filter by id and title; Enter keeps it, Esc clears it  │
│   e       show only Ready Issues                                 │
│   m       show only Issues assigned to Me                        │
│   f       show only one status, or any status again              │
│   c       show or hide Closed Issues                             │
│                                                                  │
│ General                                                          │
│   r       refresh now                                            │
│   R       reload the config file                                 │
│   ?       show or close this help                                │
│   q       quit                                                   │
│                                                                  │
│ Esc or ? closes help                                             │
╰──────────────────────────────────────────────────────────────────╯`
	if got := s.screen(); got != want {
		t.Errorf("help screen is:\n%s\nwant:\n%s", got, want)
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

func TestKeysPressedInHelpDoNotActOnTheViewUnderneath(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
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

func TestHelpTallerThanTheTerminalScrolls(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	// Help lists far more bindings than fit in a 10-row terminal.
	s.resize(120, 10)

	s.press("?")
	if s.bindingLine("j") == "" || s.bindingLine("q") != "" {
		t.Fatalf("want help to open at its top, showing j but not q:\n%s", s.screen())
	}

	tests := []struct {
		name  string
		press func()
		shows string
		hides string
	}{
		{name: "G scrolls to the bottom", press: func() { s.press("G") }, shows: "q", hides: "j"},
		{name: "k scrolls up a line", press: func() { s.press("k") }, shows: "q", hides: "j"},
		{name: "gg scrolls to the top", press: func() { s.press("gg") }, shows: "j", hides: "q"},
		{name: "ctrl-d scrolls down half a page", press: func() { s.pressKey(ctrl('d')) }, shows: "ctrl-d", hides: "j"},
		{name: "ctrl-u scrolls up half a page", press: func() { s.pressKey(ctrl('u')) }, shows: "j", hides: "q"},
	}
	for _, tt := range tests {
		tt.press()
		if s.bindingLine(tt.shows) == "" || s.bindingLine(tt.hides) != "" {
			t.Errorf("after %s want help to show %s and not %s:\n%s", tt.name, tt.shows, tt.hides, s.screen())
		}
	}
}

func TestHelpThatFitsTheTerminalDoesNotScroll(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(120, 50)
	s.press("?")
	before := s.screen()

	s.press("jG")

	if got := s.screen(); got != before {
		t.Errorf("help that fits scrolled to:\n%s\nwant:\n%s", got, before)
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
