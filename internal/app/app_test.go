package app_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/app"
	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func TestMain(m *testing.M) {
	code := m.Run()
	bdtest.RemoveSeedTemplate()
	os.Exit(code)
}

// session drives lazybd the way a user does: it runs the application's
// commands synchronously, feeds their messages back, and sends key presses.
// Tests observe only the rendered screen and the bd commands issued, with two
// exceptions: what is copied to the clipboard, and quitting. Bubble Tea ends
// the program when the model returns tea.Quit, which leaves the screen
// unchanged and issues no bd command, so quit records that the application
// asked to stop.
type session struct {
	t     *testing.T
	model tea.Model
	quit  bool
	// width and height are the terminal size last sent by resize; 0 until then.
	width, height int
	// clock is the time the application reads; it starts at launchedAt.
	clock time.Time
	// copied is every text the application put on the clipboard, in order.
	// A copy is observed here, as quitting is, because it leaves no trace
	// in bd. clipboardCommands is the clipboard command each copy ran, in
	// the same order. clipboardErr, when set, makes every copy fail with it.
	copied            []string
	clipboardCommands [][]string
	clipboardErr      error
	// clipboard, when set, replaces the session's clipboard writer, for a
	// test that runs a real clipboard command.
	clipboard app.Clipboard
	// config is the config file's text the application reads, or nil when
	// there is no config file; configErr, when set, makes reading it fail.
	config    *string
	configErr error
	// timers are when each refresh timer the application has set and the
	// test has not yet fired with waitUntil will fire.
	timers []time.Time
	// holding is set while the results of the application's commands are
	// kept in held rather than delivered, as when bd is slow to answer; the
	// test delivers them with release.
	holding bool
	held    []tea.Msg
}

// launch constructs the whole application around runner, with no config
// file, reading Agents from agentDirs, and runs its start-up commands to
// completion.
func launch(t *testing.T, runner bd.Runner, agentDirs ...string) *session {
	t.Helper()
	return launchWith(t, runner, func(*session) {}, agentDirs...)
}

// launchWithConfig is launch with a config file whose text is config.
func launchWithConfig(t *testing.T, runner bd.Runner, config string, agentDirs ...string) *session {
	t.Helper()
	return launchWith(t, runner, func(s *session) { s.config = &config }, agentDirs...)
}

// launchWith is launch with the session set up by setup before the
// application is constructed.
func launchWith(t *testing.T, runner bd.Runner, setup func(*session), agentDirs ...string) *session {
	t.Helper()
	s, startup := startWith(t, runner, setup, agentDirs...)
	s.run(startup)
	return s
}

// start constructs the whole application around runner, with no config
// file, reading Agents from agentDirs, and returns its start-up commands
// without running them, so a test can press keys before the snapshot has
// loaded.
func start(t *testing.T, runner bd.Runner, agentDirs ...string) (*session, tea.Cmd) {
	t.Helper()
	return startWith(t, runner, func(*session) {}, agentDirs...)
}

// startWith is start with the session set up by setup before the
// application is constructed.
func startWith(t *testing.T, runner bd.Runner, setup func(*session), agentDirs ...string) (*session, tea.Cmd) {
	t.Helper()
	s := &session{t: t, clock: launchedAt}
	setup(s)
	clipboard := s.clipboard
	if clipboard == nil {
		clipboard = s.copy
	}
	s.model = app.New(context.Background(), runner, clipboard, testClock{s}, s.readConfig, agentDirs...)
	return s, s.model.Init()
}

// readConfig is the config source the application reads.
func (s *session) readConfig() (text string, found bool, err error) {
	switch {
	case s.configErr != nil:
		return "", true, s.configErr
	case s.config == nil:
		return "", false, nil
	}
	return *s.config, true, nil
}

// testClock is the session's clock. It runs no timers itself: it records
// when each would fire, for waitUntil to fire them, and tests can also
// refresh by sending the tick message with tickAt, after moving the clock
// on.
type testClock struct{ s *session }

func (c testClock) Now() time.Time { return c.s.clock }

func (c testClock) After(d time.Duration) tea.Cmd {
	c.s.timers = append(c.s.timers, c.s.clock.Add(d))
	return nil
}

// copy is the clipboard writer the application copies through. It records
// the clipboard command and the text rather than running the command.
func (s *session) copy(_ context.Context, command []string, text string) error {
	if s.clipboardErr != nil {
		return s.clipboardErr
	}
	s.copied = append(s.copied, text)
	s.clipboardCommands = append(s.clipboardCommands, command)
	return nil
}

// run executes cmd and every command that follows from it. While the
// session is holding, each command's result is kept for release instead.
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
		if s.holding {
			s.held = append(s.held, msg)
			return
		}
		s.send(msg)
	}
}

// send delivers msg, from the terminal or a timer rather than from one of
// the application's commands, and runs every command that follows from it.
func (s *session) send(msg tea.Msg) {
	var next tea.Cmd
	s.model, next = s.model.Update(msg)
	s.run(next)
}

// hold keeps the results of the application's commands from now on, so
// that the test can act before they arrive.
func (s *session) hold() {
	s.holding = true
}

// release stops holding and delivers every result held, in order.
func (s *session) release() {
	s.holding = false
	held := s.held
	s.held = nil
	for _, msg := range held {
		s.send(msg)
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
	s.send(key)
}

// screen returns the rendered screen as plain text. Once the test has sent a
// terminal size, it also fails the test when the screen is taller or wider
// than that terminal, since the terminal would scroll or wrap it.
func (s *session) screen() string {
	s.t.Helper()
	screen := ansi.Strip(s.model.View().Content)
	if s.height == 0 {
		return screen
	}
	lines := strings.Split(screen, "\n")
	if len(lines) > s.height {
		s.t.Errorf("the screen is %d lines tall in a %dx%d terminal:\n%s", len(lines), s.width, s.height, screen)
	}
	for _, l := range lines {
		if w := ansi.StringWidth(l); w > s.width {
			s.t.Errorf("a screen line is %d cells wide in a %dx%d terminal: %q", w, s.width, s.height, l)
		}
	}
	return screen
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

// header returns the screen's first line: the path to what is shown.
func (s *session) header() string {
	for l := range strings.Lines(s.screen()) {
		return strings.TrimSpace(l)
	}
	return ""
}

// body returns the screen's lines between the header and the status line: a
// listing's rows, or a detail page's lines, followed by any blank rows that
// keep the status line on the terminal's last row.
func (s *session) body() []string {
	lines := strings.Split(strings.TrimRight(s.screen(), "\n"), "\n")
	if len(lines) < 2 {
		return nil
	}
	return lines[1 : len(lines)-1]
}

// bodyLine returns the line below the header that contains text, or "" when
// there is none.
func (s *session) bodyLine(text string) string {
	for _, l := range s.body() {
		if strings.Contains(l, text) {
			return l
		}
	}
	return ""
}

// selected returns the listing's row under the cursor, or "" when no row is
// marked.
func (s *session) selected() string {
	return s.bodyLine(selectionMarker)
}

// issueID matches the ids of the seeded Issues.
var issueID = regexp.MustCompile(`seed-[a-z0-9.]+`)

// listed returns the listing's rows as ids, in screen order: "(no epic)" for
// the No-epic Issues entry, followed by " ›" when the row is marked
// Drillable.
func (s *session) listed() []string {
	var out []string
	for _, l := range s.body() {
		id := issueID.FindString(l)
		if strings.Contains(l, "(no epic)") {
			id = "(no epic)"
		}
		if id == "" {
			continue
		}
		if strings.Contains(l, drillableMarker) {
			id += " " + drillableMarker
		}
		out = append(out, id)
	}
	return out
}

// drillableMarker is how the screen marks a Drillable row: one with an Issue
// beneath it that is not Closed.
const drillableMarker = "›"

func TestLazybdOpensOnTheTopLevelListing(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-a is the only Top-level Epic that is not all Closed; seed-a.2 is an
	// Epic but a Child of seed-a; seed-c and seed-d are the No-epic Issues.
	if got, want := s.listed(), []string{"seed-a ›", "(no epic) ›"}; !slices.Equal(got, want) {
		t.Errorf("top-level listing = %q, want %q\nscreen:\n%s", got, want, s.screen())
	}
	if got := s.header(); got != "/" {
		t.Errorf("header = %q, want %q", got, "/")
	}
}

func TestEachTopLevelEntryShowsItsProgress(t *testing.T) {
	tests := []struct {
		entry string
		want  []string
	}{
		// seed-a has seven descendants at every depth, of which seed-a.3 and
		// seed-a.4 are Closed.
		{entry: "seed-a ", want: []string{"Checkout redesign", "2/7"}},
		// seed-c and seed-d are the No-epic Issues, neither of them Closed.
		{entry: "(no epic)", want: []string{"0/2"}},
	}
	for _, tt := range tests {
		t.Run(tt.entry, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			line := s.bodyLine(tt.entry)
			for _, want := range tt.want {
				if !strings.Contains(line, want) {
					t.Errorf("row %q does not contain %q\nscreen:\n%s", line, want, s.screen())
				}
			}
		})
	}
}

func TestDrillingInListsDirectChildrenWithClosedIssuesHidden(t *testing.T) {
	tests := []struct {
		name   string
		keys   string
		header string
		want   []string
	}{
		// seed-a.3 is Closed and hidden; seed-a.4 is Closed but stays, as its
		// Child seed-a.4.1 is not Closed.
		{name: "a Top-level Epic", keys: "l", header: "/seed-a", want: []string{"seed-a.1", "seed-a.2 ›", "seed-a.4 ›"}},
		{name: "an Epic inside an Epic", keys: "ljl", header: "/seed-a/seed-a.2", want: []string{"seed-a.2.1", "seed-a.2.2"}},
		{name: "a Closed Issue with a Child that is not Closed", keys: "lGl", header: "/seed-a/seed-a.4", want: []string{"seed-a.4.1"}},
		{name: "(no epic)", keys: "jl", header: "/(no epic)", want: []string{"seed-c", "seed-d"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.press(tt.keys)

			if got := s.listed(); !slices.Equal(got, tt.want) {
				t.Errorf("after %q the listing is %q, want %q\nscreen:\n%s", tt.keys, got, tt.want, s.screen())
			}
			if got := s.header(); got != tt.header {
				t.Errorf("after %q the header is %q, want %q", tt.keys, got, tt.header)
			}
		})
	}
}

func TestEachIssueRowShowsItsPriorityAndAssignee(t *testing.T) {
	tests := []struct {
		id   string
		keys string
		want []string
	}{
		{id: "seed-a.1", keys: "l", want: []string{"Collapse address and payment steps", "P2", bdtest.MeName}},
		{id: "seed-a.2.1", keys: "ljl", want: []string{"Add card provider", "P2", "go-backend-engineer"}},
		// seed-a.2.2 has no Assignee.
		{id: "seed-a.2.2", keys: "ljl", want: []string{"Add wallet provider", "P2", "unassigned"}},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.press(tt.keys)

			line := s.bodyLine(tt.id + " ")
			for _, want := range tt.want {
				if !strings.Contains(line, want) {
					t.Errorf("row %q does not contain %q\nscreen:\n%s", line, want, s.screen())
				}
			}
		})
	}
}

func TestEachStatusHasADistinctSymbolAndColour(t *testing.T) {
	// seed-a.1 is in_progress, seed-a.4 Closed (listed for its Child that is
	// not Closed) and seed-a.2.2 open. None of them is under the cursor, whose
	// styling would differ.
	marks := []struct{ keys, id string }{
		{keys: "lj", id: "seed-a.1"},
		{keys: "lj", id: "seed-a.4"},
		{keys: "ljl", id: "seed-a.2.2"},
	}
	symbols, colours := map[string]string{}, map[string]string{}
	for _, m := range marks {
		s := launch(t, bdtest.SeededReplay(t))
		s.press(m.keys)
		symbol, colour := s.statusMark(m.id)
		if symbol == "" {
			t.Fatalf("row %s has no status symbol\nscreen:\n%s", m.id, s.screen())
		}
		if other, ok := symbols[symbol]; ok {
			t.Errorf("%s and %s share the status symbol %q", other, m.id, symbol)
		}
		if other, ok := colours[colour]; ok {
			t.Errorf("%s and %s share the status colour %q", other, m.id, colour)
		}
		symbols[symbol], colours[colour] = m.id, m.id
	}
}

// statusMark returns the status symbol drawn before id in the listing and
// the terminal escape sequence that styles it: the text between the last
// escape sequence's introducer before the symbol and the symbol itself.
// It reads the raw View content rather than screen(), which strips escape
// sequences: a status's colour exists only in those sequences.
func (s *session) statusMark(id string) (symbol, style string) {
	plain := s.bodyLine(id + " ")
	before := strings.TrimRight(plain[:strings.Index(plain, id)], " ")
	r, _ := utf8.DecodeLastRuneInString(before)
	if r == utf8.RuneError || r == ' ' || r == []rune(selectionMarker)[0] {
		return "", ""
	}
	symbol = string(r)
	for l := range strings.Lines(s.model.View().Content) {
		at := strings.Index(l, id+" ")
		if at < 0 {
			continue
		}
		mark := strings.LastIndex(l[:at], symbol)
		if mark < 0 {
			return symbol, ""
		}
		if esc := strings.LastIndex(l[:mark], "\x1b["); esc >= 0 {
			style = l[esc:mark]
		}
		return symbol, style
	}
	return symbol, ""
}

// selectionMarker is how the screen marks the selected entry.
const selectionMarker = "▸"

func TestQAndCtrlCQuitFromBothViews(t *testing.T) {
	views := []struct {
		name string
		// open shows the view from launch.
		open func(s *session)
	}{
		{name: "a listing", open: func(s *session) { s.press("l") }},
		{name: "a detail page", open: func(s *session) { s.press("l"); s.pressKey(enter) }},
	}
	keys := []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{name: "q", key: tea.KeyPressMsg{Code: 'q', Text: "q"}},
		{name: "ctrl+c", key: tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
	}
	for _, v := range views {
		for _, k := range keys {
			t.Run(k.name+" from "+v.name, func(t *testing.T) {
				s := launch(t, bdtest.SeededReplay(t))
				v.open(s)

				s.pressKey(k.key)

				if !s.quit {
					t.Errorf("lazybd did not quit on %s from %s:\n%s", k.name, v.name, s.screen())
				}
			})
		}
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

	s := launch(t, bdtest.IsolatedExec(""))

	for _, want := range []string{"Checkout redesign", "(no epic)"} {
		if s.line(want) == "" {
			t.Errorf("screen launched from %s does not show %q:\n%s", sub, want, s.screen())
		}
	}
}

func TestAnEpicWhoseDescendantsAreAllClosedIsNotListed(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-b and both its Children are Closed.
	if line := s.bodyLine("Onboarding tour"); line != "" {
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
			// Wide enough that no phrase checked is wrapped onto two lines.
			s.resize(200, 24)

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
			if s.header() == "/" {
				t.Errorf("screen shows the top-level listing:\n%s", s.screen())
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
