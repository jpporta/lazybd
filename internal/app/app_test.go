package app_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/app"
	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// session drives lazybd the way a user does: it runs the application's
// commands synchronously, feeds their messages back, and sends key presses.
// Tests observe only the rendered screen and the bd commands issued, with one
// exception: quitting. Bubble Tea ends the program when the model returns
// tea.Quit, which leaves the screen unchanged and issues no bd command, so
// quit records that the application asked to stop.
type session struct {
	t     *testing.T
	model tea.Model
	quit  bool
}

// launch constructs the whole application around runner and runs its start-up
// commands to completion.
func launch(t *testing.T, runner bd.Runner) *session {
	t.Helper()
	s, startup := start(t, runner)
	s.run(startup)
	return s
}

// start constructs the whole application around runner and returns its
// start-up commands without running them, so a test can press keys before
// the snapshot has loaded.
func start(t *testing.T, runner bd.Runner) (*session, tea.Cmd) {
	t.Helper()
	s := &session{t: t, model: app.New(context.Background(), runner)}
	return s, s.model.Init()
}

// run executes cmd and every command that follows from it.
func (s *session) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil:
	case tea.BatchMsg:
		for _, c := range msg {
			s.run(c)
		}
	case tea.QuitMsg:
		s.quit = true
	default:
		var next tea.Cmd
		s.model, next = s.model.Update(msg)
		s.run(next)
	}
}

// press sends each key in keys, one key per rune.
func (s *session) press(keys string) {
	for _, r := range keys {
		s.pressKey(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

// pressKey sends one key press, for keys press cannot spell such as ctrl+c.
func (s *session) pressKey(key tea.KeyPressMsg) {
	s.run(func() tea.Msg { return key })
}

// screen returns the rendered screen as plain text.
func (s *session) screen() string {
	return ansi.Strip(s.model.View().Content)
}

// line returns the screen line containing text, or "" when there is none.
func (s *session) line(text string) string {
	for l := range strings.Lines(s.screen()) {
		if strings.Contains(l, text) {
			return strings.TrimRight(l, "\n")
		}
	}
	return ""
}

func TestTheEpicsPaneListsEachTopLevelEpicWithItsStatusAndProgress(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-a has seven descendants at every depth, of which seed-a.3 and
	// seed-a.4 are Closed; seed-a.2.1 and seed-a.2.2 sit under the nested Epic.
	line := s.line("Checkout redesign")
	for _, want := range []string{"Checkout redesign", "open", "2/7"} {
		if !strings.Contains(line, want) {
			t.Errorf("Epic line %q does not contain %q\nscreen:\n%s", line, want, s.screen())
		}
	}
}

func TestANoEpicEntryIsListedAfterTheEpicsWhenNoEpicIssuesExist(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-c and seed-d are No-epic Issues, neither of them Closed.
	screen := s.screen()
	epic, noEpic := strings.Index(screen, "Checkout redesign"), strings.Index(screen, "(no epic)")
	if noEpic < 0 || noEpic < epic {
		t.Errorf("screen does not list \"(no epic)\" after the Epics:\n%s", screen)
	}
}

func TestJAndKMoveTheSelectionThroughTheEpicsPane(t *testing.T) {
	tests := []struct {
		name     string
		keys     string
		selected string
	}{
		{name: "the first entry is selected at launch", keys: "", selected: "Checkout redesign"},
		{name: "j selects the next entry", keys: "j", selected: "(no epic)"},
		{name: "j stops at the last entry", keys: "jj", selected: "(no epic)"},
		{name: "k selects the previous entry", keys: "jk", selected: "Checkout redesign"},
		{name: "k stops at the first entry", keys: "k", selected: "Checkout redesign"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.press(tt.keys)

			if line := s.line(selectionMarker); !strings.Contains(line, tt.selected) {
				t.Errorf("after %q the selected line is %q, want the one with %q\nscreen:\n%s", tt.keys, line, tt.selected, s.screen())
			}
		})
	}
}

func TestJBeforeTheSnapshotLoadsLeavesTheFirstEntrySelected(t *testing.T) {
	s, startup := start(t, bdtest.SeededReplay(t))

	s.press("j")
	s.run(startup)

	if line := s.line(selectionMarker); !strings.Contains(line, "Checkout redesign") {
		t.Errorf("after j before loading the selected line is %q, want the one with %q\nscreen:\n%s", line, "Checkout redesign", s.screen())
	}
}

func TestANestedEpicIsNotListedAsItsOwnEntry(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-a.2 is an Epic, but a Child of seed-a, so it is not Top-level.
	if line := s.line("Payment providers"); line != "" {
		t.Errorf("nested Epic is listed: %q\nscreen:\n%s", line, s.screen())
	}
}

// selectionMarker is how the screen marks the selected entry.
const selectionMarker = "▸"

func TestQAndCtrlCQuit(t *testing.T) {
	tests := []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{name: "q", key: tea.KeyPressMsg{Code: 'q', Text: "q"}},
		{name: "ctrl+c", key: tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.pressKey(tt.key)

			if !s.quit {
				t.Errorf("lazybd did not quit on %s", tt.name)
			}
		})
	}
}

func TestTheSnapshotIsLoadedWithOneUnlimitedListCallIncludingClosedIssues(t *testing.T) {
	replay := bdtest.SeededReplay(t)
	launch(t, replay)

	var lists []string
	for _, call := range replay.Calls() {
		if len(call) > 0 && call[0] == "list" {
			lists = append(lists, strings.Join(call, " "))
		}
	}
	// --all includes Closed Issues; -n 0 lifts bd's default limit of 50.
	if want := []string{"list --all --json -n 0"}; !slices.Equal(lists, want) {
		t.Errorf("list calls = %q, want %q", lists, want)
	}
}

func TestLaunchingFromASubdirectoryShowsTheSameRepository(t *testing.T) {
	sub := filepath.Join(bdtest.Seed(t), "docs", "guides")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	// The real bd runs in the launch directory, as it does for the lazybd
	// binary; t.Chdir keeps this test from running in parallel.
	t.Chdir(sub)

	s := launch(t, bdtest.SeededExec(""))

	for _, want := range []string{"Checkout redesign", "(no epic)"} {
		if s.line(want) == "" {
			t.Errorf("screen launched from %s does not show %q:\n%s", sub, want, s.screen())
		}
	}
}

func TestAnEpicWhoseDescendantsAreAllClosedIsNotListed(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-b and both its Children are Closed.
	if line := s.line("Onboarding tour"); line != "" {
		t.Errorf("all-Closed Epic is listed: %q\nscreen:\n%s", line, s.screen())
	}
}

// missingBd returns a runner whose bd binary does not exist, so bd cannot be
// started, as when it is not installed.
func missingBd(t *testing.T) bd.Runner {
	return bd.Exec{Path: filepath.Join(t.TempDir(), "bd")}
}

// errorScreens are the two ways lazybd can have nothing to show, each with
// the runner that produces it and what its screen must say, headline first.
var errorScreens = []struct {
	name   string
	runner func(t *testing.T) bd.Runner
	says   []string
}{
	{
		name:   "bd cannot be run",
		runner: missingBd,
		says:   []string{"lazybd could not run bd", "Install beads", "bd is on your PATH"},
	},
	{
		name:   "there is no beads database",
		runner: func(t *testing.T) bd.Runner { return bdtest.NoDatabaseReplay(t) },
		says:   []string{"No beads database found", "Run bd init"},
	},
}

func TestAnErrorScreenSaysWhyNothingIsShownAndHowToFixIt(t *testing.T) {
	for i, tt := range errorScreens {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, tt.runner(t))

			for _, want := range tt.says {
				if s.line(want) == "" {
					t.Errorf("screen does not say %q:\n%s", want, s.screen())
				}
			}
			// Each screen gives its own reason, not the other one's.
			for j, other := range errorScreens {
				if j != i && s.line(other.says[0]) != "" {
					t.Errorf("screen also says %q:\n%s", other.says[0], s.screen())
				}
			}
			if s.line("Epics") != "" {
				t.Errorf("screen shows the Epics pane:\n%s", s.screen())
			}
		})
	}
}

func TestQQuitsFromAnErrorScreen(t *testing.T) {
	for _, tt := range errorScreens {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, tt.runner(t))

			s.press("q")

			if !s.quit {
				t.Errorf("lazybd did not quit on q from this screen:\n%s", s.screen())
			}
		})
	}
}
