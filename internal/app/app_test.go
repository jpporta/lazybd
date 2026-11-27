package app_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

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

// pane returns the content lines of the bordered pane whose first line is
// heading, without their borders, and whether the pane is drawn with the
// heavy border that marks the focused pane. ok is false when no pane has
// that heading.
func (s *session) pane(heading string) (lines []string, focused, ok bool) {
	var columns [][]string
	var heavy []bool
	for l := range strings.Lines(s.screen()) {
		cells, thick := paneCells(strings.TrimRight(l, "\n"))
		for len(columns) < len(cells) {
			columns, heavy = append(columns, nil), append(heavy, false)
		}
		for i, cell := range cells {
			columns[i] = append(columns[i], cell)
			heavy[i] = heavy[i] || thick[i]
		}
	}
	for i, column := range columns {
		if len(column) > 0 && strings.TrimSpace(column[0]) == heading {
			return column[1:], heavy[i], true
		}
	}
	return nil, false, false
}

// paneCells splits one screen line into the text between each pair of pane
// borders, reporting for each whether its left border is heavy. Lines with no
// vertical border, such as the top and bottom of a box, have no cells.
func paneCells(line string) (cells []string, heavy []bool) {
	var cell strings.Builder
	inside, thick := false, false
	for _, r := range line {
		if r != lightBorder && r != heavyBorder {
			cell.WriteRune(r)
			continue
		}
		if inside {
			cells, heavy = append(cells, strings.TrimRight(cell.String(), " ")), append(heavy, thick)
		}
		cell.Reset()
		inside, thick = !inside, r == heavyBorder
	}
	return cells, heavy
}

// The vertical borders of an unfocused and of the focused pane.
const lightBorder, heavyBorder = '│', '┃'

// paneLine returns the line of the pane under heading that contains text, or
// "" when there is none.
func (s *session) paneLine(heading, text string) string {
	lines, _, _ := s.pane(heading)
	for _, l := range lines {
		if strings.Contains(l, text) {
			return l
		}
	}
	return ""
}

// issueID matches the ids of the seeded Issues.
var issueID = regexp.MustCompile(`seed-[a-z0-9.]+`)

// outline returns the Issues pane as an outline: one id per row, indented two
// spaces per level of nesting on screen, whatever the pane's own indentation
// width.
func (s *session) outline() string {
	lines, _, _ := s.pane("Issues")
	type row struct {
		id     string
		column int
	}
	var rows []row
	var columns []int
	for _, l := range lines {
		loc := issueID.FindStringIndex(l)
		if loc == nil {
			continue
		}
		column := utf8.RuneCountInString(l[:loc[0]])
		rows = append(rows, row{id: l[loc[0]:loc[1]], column: column})
		if !slices.Contains(columns, column) {
			columns = append(columns, column)
		}
	}
	slices.Sort(columns)
	var b strings.Builder
	for _, r := range rows {
		b.WriteString(strings.Repeat("  ", slices.Index(columns, r.column)) + r.id + "\n")
	}
	return b.String()
}

func TestTheIssuesPaneShowsTheSelectedEpicsDescendantsAsAnIndentedTree(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-a.2 is an Epic nested in seed-a, with two Children of its own.
	// seed-a.3 is Closed and hidden; seed-a.4 is Closed but stays, above its
	// Child seed-a.4.1, which is not Closed.
	want := `seed-a.1
seed-a.2
  seed-a.2.1
  seed-a.2.2
seed-a.4
  seed-a.4.1
`
	if got := s.outline(); got != want {
		t.Errorf("Issues pane outline:\n%s\nwant:\n%s\nscreen:\n%s", got, want, s.screen())
	}
}

func TestMovingTheEpicsSelectionUpdatesTheIssuesPane(t *testing.T) {
	tests := []struct {
		name string
		keys string
		want string
	}{
		// seed-c and seed-d are the No-epic Issues.
		{name: "j onto (no epic) lists the No-epic Issues", keys: "j", want: "seed-c\nseed-d\n"},
		{name: "k back onto the Epic lists its descendants", keys: "jk", want: "seed-a.1\nseed-a.2\n  seed-a.2.1\n  seed-a.2.2\nseed-a.4\n  seed-a.4.1\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.press(tt.keys)

			if got := s.outline(); got != tt.want {
				t.Errorf("after %q the Issues pane outline is:\n%s\nwant:\n%s\nscreen:\n%s", tt.keys, got, tt.want, s.screen())
			}
		})
	}
}

func TestEachIssueRowShowsItsPriorityAndAssignee(t *testing.T) {
	tests := []struct {
		id   string
		want []string
	}{
		{id: "seed-a.1", want: []string{"Collapse address and payment steps", "P2", bdtest.MeName}},
		{id: "seed-a.2.1", want: []string{"Add card provider", "P2", "go-backend-engineer"}},
		// seed-a.2.2 has no Assignee.
		{id: "seed-a.2.2", want: []string{"Add wallet provider", "P2", "unassigned"}},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			line := s.paneLine("Issues", tt.id+" ")
			for _, want := range tt.want {
				if !strings.Contains(line, want) {
					t.Errorf("row %q does not contain %q\nscreen:\n%s", line, want, s.screen())
				}
			}
		})
	}
}

func TestEachStatusHasADistinctSymbolAndColour(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// In seed-a's tree, seed-a.2.1 is in_progress, seed-a.2.2 open and
	// seed-a.4 Closed (shown above its Child that is not Closed). None of them
	// is the selected row, whose styling would differ.
	symbols, colours := map[string]string{}, map[string]string{}
	for _, id := range []string{"seed-a.2.1", "seed-a.2.2", "seed-a.4"} {
		symbol, colour := s.statusMark(id)
		if symbol == "" {
			t.Fatalf("row %s has no status symbol\nscreen:\n%s", id, s.screen())
		}
		if other, ok := symbols[symbol]; ok {
			t.Errorf("%s and %s share the status symbol %q", other, id, symbol)
		}
		if other, ok := colours[colour]; ok {
			t.Errorf("%s and %s share the status colour %q", other, id, colour)
		}
		symbols[symbol], colours[colour] = id, id
	}
}

// statusMark returns the status symbol drawn before id in the Issues pane and
// the terminal escape sequence that styles it: the text between the last
// escape sequence's introducer before the symbol and the symbol itself.
// It reads the raw View content rather than screen(), which strips escape
// sequences: a status's colour exists only in those sequences.
func (s *session) statusMark(id string) (symbol, style string) {
	plain := s.paneLine("Issues", id+" ")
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

func TestHAndLMoveFocusBetweenPanesAndTheFocusedPaneIsMarked(t *testing.T) {
	tests := []struct {
		name    string
		keys    string
		focused string
	}{
		{name: "the Epics pane is focused at launch", keys: "", focused: "Epics"},
		{name: "l focuses the Issues pane", keys: "l", focused: "Issues"},
		{name: "h focuses the Epics pane again", keys: "lh", focused: "Epics"},
		{name: "h stops at the Epics pane", keys: "h", focused: "Epics"},
		{name: "a second l focuses the Detail pane", keys: "ll", focused: "Detail"},
		{name: "h from the Detail pane focuses the Issues pane", keys: "llh", focused: "Issues"},
		{name: "l stops at the Detail pane", keys: "lll", focused: "Detail"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.press(tt.keys)

			for _, heading := range []string{"Epics", "Issues", "Detail"} {
				_, focused, ok := s.pane(heading)
				if !ok {
					t.Fatalf("no %s pane on screen:\n%s", heading, s.screen())
				}
				if want := heading == tt.focused; focused != want {
					t.Errorf("after %q the %s pane focused = %t, want %t\nscreen:\n%s", tt.keys, heading, focused, want, s.screen())
				}
			}
		})
	}
}

func TestJAndKMoveTheSelectionThroughTheIssuesPaneWhenItIsFocused(t *testing.T) {
	tests := []struct {
		name          string
		keys          string
		selectedIssue string
		selectedEpic  string
	}{
		{name: "the first row is selected", keys: "l", selectedIssue: "seed-a.1 ", selectedEpic: "Checkout redesign"},
		{name: "j selects the next row, nested ones included", keys: "ljj", selectedIssue: "seed-a.2.1", selectedEpic: "Checkout redesign"},
		{name: "j stops at the last row", keys: "ljjjjjjj", selectedIssue: "seed-a.4.1", selectedEpic: "Checkout redesign"},
		{name: "k selects the previous row", keys: "ljjk", selectedIssue: "seed-a.2 ", selectedEpic: "Checkout redesign"},
		{name: "k stops at the first row", keys: "lk", selectedIssue: "seed-a.1 ", selectedEpic: "Checkout redesign"},
		{name: "a new Epic selection starts at its first row", keys: "ljjhjkl", selectedIssue: "seed-a.1 ", selectedEpic: "Checkout redesign"},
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

func TestTheEpicsPaneListsEachTopLevelEpicWithItsStatusAndProgress(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-a has seven descendants at every depth, of which seed-a.3 and
	// seed-a.4 are Closed; seed-a.2.1 and seed-a.2.2 sit under the nested Epic.
	line := s.paneLine("Epics", "Checkout redesign")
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

			if line := s.paneLine("Epics", selectionMarker); !strings.Contains(line, tt.selected) {
				t.Errorf("after %q the selected line is %q, want the one with %q\nscreen:\n%s", tt.keys, line, tt.selected, s.screen())
			}
		})
	}
}

func TestJBeforeTheSnapshotLoadsLeavesTheFirstEntrySelected(t *testing.T) {
	s, startup := start(t, bdtest.SeededReplay(t))

	s.press("j")
	s.run(startup)

	if line := s.paneLine("Epics", selectionMarker); !strings.Contains(line, "Checkout redesign") {
		t.Errorf("after j before loading the selected line is %q, want the one with %q\nscreen:\n%s", line, "Checkout redesign", s.screen())
	}
}

func TestANestedEpicIsNotListedAsItsOwnEntry(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-a.2 is an Epic, but a Child of seed-a, so it is not Top-level.
	if line := s.paneLine("Epics", "Payment providers"); line != "" {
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
	if line := s.paneLine("Epics", "Onboarding tour"); line != "" {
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
