package app_test

import (
	"context"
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
// Tests observe only the rendered screen and the bd commands issued.
type session struct {
	t      *testing.T
	model  tea.Model
	quit   bool
}

// launch constructs the whole application around runner and runs its start-up
// commands to completion.
func launch(t *testing.T, runner bd.Runner) *session {
	t.Helper()
	s := &session{t: t, model: app.New(context.Background(), runner)}
	s.run(s.model.Init())
	return s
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
		s.run(func() tea.Msg { return tea.KeyPressMsg{Code: r, Text: string(r)} })
	}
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

func TestAnEpicWhoseDescendantsAreAllClosedIsNotListed(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-b and both its Children are Closed.
	if line := s.line("Onboarding tour"); line != "" {
		t.Errorf("all-Closed Epic is listed: %q\nscreen:\n%s", line, s.screen())
	}
}
