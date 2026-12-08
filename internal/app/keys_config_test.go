package app_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
	"github.com/jpporta/lazybd/internal/config"
)

// TestEveryNamedKeyIsSpelledAsBubbleTeaSpellsIt pins the named keys the
// config module accepts, which it copies because it knows nothing about
// Bubble Tea, to the names Bubble Tea gives those key presses: each one
// bound to down must move the cursor when pressed.
func TestEveryNamedKeyIsSpelledAsBubbleTeaSpellsIt(t *testing.T) {
	t.Parallel()
	codes := map[string]rune{
		"enter": tea.KeyEnter, "tab": tea.KeyTab, "backspace": tea.KeyBackspace, "esc": tea.KeyEscape, "space": tea.KeySpace,
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
		"home": tea.KeyHome, "end": tea.KeyEnd, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown, "insert": tea.KeyInsert, "delete": tea.KeyDelete,
		"f1": tea.KeyF1, "f2": tea.KeyF2, "f3": tea.KeyF3, "f4": tea.KeyF4, "f5": tea.KeyF5, "f6": tea.KeyF6,
		"f7": tea.KeyF7, "f8": tea.KeyF8, "f9": tea.KeyF9, "f10": tea.KeyF10, "f11": tea.KeyF11, "f12": tea.KeyF12,
	}
	for _, name := range config.NamedKeys() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			code, ok := codes[name]
			if !ok {
				t.Fatalf("the test has no key code for %q", name)
			}
			s := launchWithConfig(t, bdtest.SeededReplay(t), "[keys]\ndown = [\""+name+"\"]\n")

			s.pressKey(tea.KeyPressMsg{Code: code})

			if line := s.selected(); !strings.Contains(line, "(no epic)") {
				t.Errorf("%s bound to down did not move the cursor down:\n%s", name, s.screen())
			}
		})
	}
}

// At launch the top-level listing is seed-a, then "(no epic)"; seed-a lists
// seed-a.1, seed-a.2 and seed-a.4.

func TestKeysConfiguredForAnActionReplaceItsDefaults(t *testing.T) {
	t.Parallel()
	config := "[keys]\ndown = [\"n\", \"ctrl+n\"]\n"
	tests := []struct {
		name     string
		press    func(s *session)
		selected string
	}{
		{name: "the first configured key moves down", press: func(s *session) { s.press("n") }, selected: "(no epic)"},
		{name: "a second configured key moves down", press: func(s *session) { s.pressKey(ctrl('n')) }, selected: "(no epic)"},
		{name: "the default key no longer moves down", press: func(s *session) { s.press("j") }, selected: "seed-a "},
		{name: "an action left out keeps its default keys", press: func(s *session) { s.press("nk") }, selected: "seed-a "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), config)

			tt.press(s)

			if line := s.selected(); !strings.Contains(line, tt.selected) {
				t.Errorf("with the config\n%s\nthe row under the cursor is %q, want the one with %q\nscreen:\n%s", config, line, tt.selected, s.screen())
			}
		})
	}
}

func TestTopAcceptsADoubledKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		keys     string
		selected string
	}{
		{name: "the doubled key moves to the first row", keys: "lGzz", selected: "seed-a.1 "},
		{name: "one press of it does nothing", keys: "lGz", selected: "seed-a.4 "},
		{name: "gg no longer moves to the first row", keys: "lGgg", selected: "seed-a.4 "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), "[keys]\ntop = [\"zz\"]\n")

			s.press(tt.keys)

			if line := s.selected(); !strings.Contains(line, tt.selected) {
				t.Errorf("after %q the row under the cursor is %q, want the one with %q\nscreen:\n%s", tt.keys, line, tt.selected, s.screen())
			}
		})
	}
}

func TestAConfiguredKeyTakesOverFromADefaultAction(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), "[keys]\nhelp = [\"q\"]\n")
	s.resize(120, 50)

	s.press("q")

	if s.quit {
		t.Fatal("q quit lazybd although help was configured on it")
	}
	if line := s.bindingLine("q"); !strings.Contains(line, "help") {
		t.Errorf("q did not open help listing q as help, its line is %q:\n%s", line, s.screen())
	}
	if line := s.line("quit"); line != "" {
		t.Errorf("help still lists quit, which lost its only key: %q\n%s", line, s.screen())
	}
}

func TestADoubledKeyTakesOverTheSingleKeyItRepeats(t *testing.T) {
	t.Parallel()
	// d closes an Issue by default; top configured on dd takes d from it.
	s := launchWithConfig(t, bdtest.SeededReplay(t), "[keys]\ntop = [\"dd\"]\n")

	s.press("lGdd")

	if line := s.selected(); !strings.Contains(line, "seed-a.1 ") {
		t.Errorf("after lGdd the row under the cursor is %q, want seed-a.1\nscreen:\n%s", line, s.screen())
	}
}

func TestTwoConfiguredActionsClaimingOneKeyBothKeepTheirDefaults(t *testing.T) {
	t.Parallel()
	config := "[keys]\nhelp = [\"x\"]\n\nquit = [\"x\"]\n"
	s := launchWithConfig(t, bdtest.SeededReplay(t), config)
	s.resize(200, 50)

	want := `config.toml:4: actions "help" and "quit" both use key "x", so both keep their default keys`
	if s.line(want) == "" {
		t.Errorf("with the config\n%s\nthe screen does not say %q:\n%s", config, want, s.screen())
	}
	s.press("x")
	if s.quit || s.line("show or close this help") != "" {
		t.Fatalf("x still acts:\n%s", s.screen())
	}
	s.press("?")
	if s.line("show or close this help") == "" {
		t.Errorf("? did not open help:\n%s", s.screen())
	}
	s.pressKey(esc)
	s.press("q")
	if !s.quit {
		t.Errorf("q did not quit")
	}
}

// go_up and back share - by default, but a key the file gives both is a
// clash like any other.
func TestActionsSharingADefaultKeyClashOnAConfiguredKey(t *testing.T) {
	t.Parallel()
	config := "[keys]\ngo_up = [\"b\"]\nback = [\"b\"]\n"
	s := launchWithConfig(t, bdtest.SeededReplay(t), config)
	s.resize(200, 50)

	want := `config.toml:3: actions "go_up" and "back" both use key "b", so both keep their default keys`
	if s.line(want) == "" {
		t.Errorf("with the config\n%s\nthe screen does not say %q:\n%s", config, want, s.screen())
	}
	s.press("?")
	if line := s.line("go up one level"); !strings.Contains(line, "h") || strings.Contains(line, "b") {
		t.Errorf("help lists go_up as %q, want its default keys h and -:\n%s", line, s.screen())
	}
}

func TestAMistakeInTheKeysTableIsShownAndThatEntryIgnored(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		says   string
		// keys, pressed after the warning, must leave the cursor on the row
		// with selected.
		keys, selected string
	}{
		{
			name:   "an unknown action",
			config: "[keys]\n\nasign = [\"a\"]\n",
			says:   `config.toml:3: unknown action "asign"`,
			keys:   "j", selected: "(no epic)",
		},
		{
			name:   "a string that is not a key",
			config: "[keys]\ndown = [\"n\", \"ctrl+\"]\n",
			says:   `config.toml:2: keys.down: "ctrl+" is not a key`,
			keys:   "j", selected: "(no epic)",
		},
		{
			// Bubble Tea reports Shift+M as the character it types, M.
			name:   "shift with a character",
			config: "[keys]\ndown = [\"shift+n\"]\n",
			says:   `config.toml:2: keys.down: "shift+n" is not a key`,
			keys:   "j", selected: "(no epic)",
		},
		{
			// Bubble Tea reports Alt+Shift+G as alt+shift+g.
			name:   "a modifier with an upper-case letter",
			config: "[keys]\ndown = [\"alt+N\"]\n",
			says:   `config.toml:2: keys.down: "alt+N" is not a key`,
			keys:   "j", selected: "(no epic)",
		},
		{
			name:   "ctrl with an upper-case letter",
			config: "[keys]\ndown = [\"ctrl+N\"]\n",
			says:   `config.toml:2: keys.down: "ctrl+N" is not a key`,
			keys:   "j", selected: "(no epic)",
		},
		{
			name:   "a misspelt named key",
			config: "[keys]\ndown = [\"enterr\"]\n",
			says:   `config.toml:2: keys.down: "enterr" is not a key`,
			keys:   "j", selected: "(no epic)",
		},
		{
			name:   "a doubled key for an action other than top",
			config: "[keys]\n\ndown = [\"nn\"]\n",
			says:   `config.toml:3: keys.down: "nn" is not a key; only top accepts a doubled key such as "gg"`,
			keys:   "j", selected: "(no epic)",
		},
		{
			name:   "keys that are not an array of strings",
			config: "[keys]\ndown = \"n\"\n",
			says:   `config.toml:2: keys.down must be an array of keys such as ["j"]`,
			keys:   "j", selected: "(no epic)",
		},
		{
			name:   "a keys setting that is not a table",
			config: "keys = 1\n",
			says:   `config.toml:1: keys must be a table`,
			keys:   "j", selected: "(no epic)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), tt.config)
			s.resize(200, 20)

			if s.line(tt.says) == "" {
				t.Errorf("with the config\n%s\nthe screen does not say %q:\n%s", tt.config, tt.says, s.screen())
			}
			s.press(tt.keys)
			if line := s.selected(); !strings.Contains(line, tt.selected) {
				t.Errorf("after %q the row under the cursor is %q, want the one with %q\nscreen:\n%s", tt.keys, line, tt.selected, s.screen())
			}
		})
	}
}

func TestModifiedAndNamedKeysCanBeBound(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		bind string
		key  tea.KeyPressMsg
	}{
		{name: "ctrl", bind: "ctrl+a", key: ctrl('a')},
		{name: "alt", bind: "alt+j", key: tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt}},
		{name: "modifiers in any order", bind: "alt+ctrl+j", key: tea.KeyPressMsg{Code: 'j', Mod: tea.ModCtrl | tea.ModAlt}},
		{name: "ctrl and shift", bind: "ctrl+shift+a", key: tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl | tea.ModShift}},
		{name: "alt and shift", bind: "alt+shift+g", key: tea.KeyPressMsg{Code: 'g', Mod: tea.ModAlt | tea.ModShift}},
		{name: "shift with a named key", bind: "shift+tab", key: tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}},
		{name: "tab", bind: "tab", key: tea.KeyPressMsg{Code: tea.KeyTab}},
		{name: "space", bind: "space", key: tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}},
		{name: "an arrow", bind: "down", key: tea.KeyPressMsg{Code: tea.KeyDown}},
		{name: "enter", bind: "enter", key: enter},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			config := "[keys]\ndown = [\"" + tt.bind + "\"]\n"
			s := launchWithConfig(t, bdtest.SeededReplay(t), config)

			s.pressKey(tt.key)

			if line := s.selected(); !strings.Contains(line, "(no epic)") {
				t.Errorf("with the config\n%s\n%s did not move down; the row under the cursor is %q\nscreen:\n%s", config, tt.bind, line, s.screen())
			}
			if strings.Contains(s.screen(), "config.toml") {
				t.Errorf("with the config\n%s\nlazybd warns:\n%s", config, s.screen())
			}
		})
	}
}

func TestUpAndDownInOverlaysFollowTheirBindings(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// open opens the overlay, and move presses the configured down key.
		open, move func(s *session)
		selected   string
	}{
		{
			name:     "the status menu",
			open:     func(s *session) { s.press("f") },
			move:     func(s *session) { s.press("n") },
			selected: "open",
		},
		{
			name:     "the Assignee picker",
			open:     func(s *session) { s.press("lA") },
			move:     func(s *session) { s.pressKey(ctrl('j')) },
			selected: "Dana Seed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), "[keys]\ndown = [\"n\", \"ctrl+j\"]\n")
			s.resize(100, 30)
			tt.open(s)

			tt.move(s)

			if line := s.selected(); !strings.Contains(line, tt.selected) {
				t.Errorf("the configured down key left the cursor on %q, want %q\nscreen:\n%s", line, tt.selected, s.screen())
			}
		})
	}
}

func TestHelpScrollsWithTheConfiguredDownAndUpKeys(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), "[keys]\ndown = [\"n\"]\nup = [\"e\"]\n")
	s.resize(120, 10)

	s.press("?")
	if !strings.Contains(s.screen(), "Help · n/e scroll") {
		t.Errorf("help's title does not name the configured scroll keys:\n%s", s.screen())
	}
	// Help opens on a blank line, then the Navigation heading, then n.
	s.press("nnn")
	if s.bindingLine("n") != "" {
		t.Errorf("n did not scroll help down a line at a time:\n%s", s.screen())
	}
	s.press("e")
	if s.bindingLine("n") == "" {
		t.Errorf("e did not scroll help back up:\n%s", s.screen())
	}
}

// fixedKeys moves every action off Enter and Esc, and quit off q, so that
// what still works on those keys and on ctrl+c is fixed rather than bound.
const fixedKeys = "[keys]\nopen_detail = [\"o\"]\nclose_overlay = [\"x\"]\nquit = [\"Q\"]\n"

func TestEnterAndEscStayFixedInOverlaysAndTheTextFilter(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		keys   func(s *session)
		status string
	}{
		{name: "Enter picks in the status menu", keys: func(s *session) { s.press("fj"); s.pressKey(enter) }, status: "status open"},
		{name: "Esc closes the status menu", keys: func(s *session) { s.press("fj"); s.pressKey(esc) }, status: "Closed hidden"},
		{name: "Enter keeps the text filter", keys: func(s *session) { s.press("/seed-c"); s.pressKey(enter) }, status: "/seed-c"},
		{name: "Esc clears the text filter", keys: func(s *session) { s.press("/seed-c"); s.pressKey(esc) }, status: "Closed hidden"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), fixedKeys)
			s.resize(100, 20)

			tt.keys(s)

			if strings.Contains(s.screen(), "Show only one status") {
				t.Fatalf("the status menu is still open:\n%s", s.screen())
			}
			if got := s.statusLine(); !strings.Contains(got, tt.status) || strings.Contains(got, "seed-c█") {
				t.Errorf("the status line is %q, want it to show %q with the text filter closed\nscreen:\n%s", got, tt.status, s.screen())
			}
		})
	}
}

func TestAPrintableCloseOverlayKeyIsTypedIntoThePicker(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), fixedKeys)
	s.resize(100, 20)

	s.press("lAx")

	if !strings.Contains(s.screen(), "> x") {
		t.Errorf("x was not typed into the picker:\n%s", s.screen())
	}
	s.pressKey(esc)
	s.press("fx")
	if strings.Contains(s.screen(), "Show only one status") {
		t.Errorf("x, bound to close_overlay, did not close the status menu:\n%s", s.screen())
	}
}

func TestCtrlCQuitsWhateverQuitIsBoundTo(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), fixedKeys)

	s.press("q")
	if s.quit {
		t.Fatal("q quit lazybd although quit was bound to Q")
	}
	s.pressKey(ctrl('c'))
	if !s.quit {
		t.Error("ctrl+c did not quit lazybd")
	}
}

func TestTheNoDatabaseScreenNamesTheKeyQuitIsBoundTo(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.NoDatabaseReplay(t), fixedKeys)

	if s.line("Q quit") == "" || s.line("q quit") != "" {
		t.Errorf("the screen does not name Q, which quit is bound to:\n%s", s.screen())
	}
}

func TestHelpListsEveryConfiguredKey(t *testing.T) {
	t.Parallel()
	config := "[keys]\nassign_to_me = [\"a\", \"ctrl+a\"]\nclose_overlay = [\"esc\", \"x\"]\nhelp = [\"?\", \"f1\"]\n"
	s := launchWithConfig(t, bdtest.SeededReplay(t), config)
	s.resize(120, 50)

	s.press("?")

	for _, key := range []string{"a", "ctrl-a"} {
		if line := s.bindingLine(key); !strings.Contains(line, "assign to Me") {
			t.Errorf("help line for %s is %q, want one saying assign to Me\nscreen:\n%s", key, line, s.screen())
		}
	}
	for _, key := range []string{"Esc", "x"} {
		if line := s.bindingLine(key); !strings.Contains(line, "close what is open") {
			t.Errorf("help line for %s is %q, want one saying close what is open\nscreen:\n%s", key, line, s.screen())
		}
	}
	if line := s.bindingLine("F1"); !strings.Contains(line, "show or close this help") {
		t.Errorf("help line for F1 is %q, want one saying show or close this help\nscreen:\n%s", line, s.screen())
	}
	if want := "Esc or x or ? or F1 closes help"; s.line(want) == "" {
		t.Errorf("help does not say %q:\n%s", want, s.screen())
	}
}

func TestEnterAndBackspaceStayFixedInThePickerWhenDownAndUpAreBoundToThem(t *testing.T) {
	t.Parallel()
	dir := bdtest.Seed(t)
	s := launchWithConfig(t, bdtest.IsolatedExec(dir), "[keys]\ndown = [\"enter\"]\nup = [\"backspace\"]\n")
	// down is no longer on j, so l lands on seed-a.1, assigned to Me.
	s.press("l")
	s.press("AQuinn Qx")

	s.pressKey(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if !strings.Contains(s.screen(), "> Quinn Q█") {
		t.Errorf("Backspace did not delete the last typed character:\n%s", s.screen())
	}
	s.pressKey(enter)

	if got := assigneeInBd(t, dir, "seed-a.1"); got != "Quinn Q" {
		t.Errorf("bd has the Assignee of seed-a.1 as %q, want %q\nscreen:\n%s", got, "Quinn Q", s.screen())
	}
}
