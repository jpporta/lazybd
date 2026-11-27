package app_test

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// detail returns the Detail pane's content lines joined into one text, failing
// the test when there is no Detail pane on screen.
func (s *session) detail() string {
	s.t.Helper()
	lines, _, ok := s.pane("Detail")
	if !ok {
		s.t.Fatalf("no Detail pane on screen:\n%s", s.screen())
	}
	return strings.Join(lines, "\n")
}

// detailLine returns the Detail pane's line containing text, or "" when there
// is none.
func (s *session) detailLine(text string) string {
	return s.paneLine("Detail", text)
}

func TestTheDetailPaneShowsTheSelectedIssuesTitleIDStatusAndAssigneeAtTheTop(t *testing.T) {
	tests := []struct {
		name string
		// keys select the Issue from launch.
		keys     string
		title    string
		id       string
		status   string
		assignee string
	}{
		{
			name: "an Issue assigned to Me", keys: "l",
			title: "Collapse address and payment steps", id: "seed-a.1", status: "in_progress", assignee: bdtest.MeName,
		},
		{
			name: "an unassigned Issue", keys: "ljjj",
			title: "Add wallet provider", id: "seed-a.2.2", status: "open", assignee: "unassigned",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.press(tt.keys)

			lines, _, ok := s.pane("Detail")
			if !ok || len(lines) < 2 {
				t.Fatalf("no Detail pane with a title and an id line on screen:\n%s", s.screen())
			}
			if !strings.Contains(lines[0], tt.title) {
				t.Errorf("first Detail line = %q, want the title %q\nscreen:\n%s", lines[0], tt.title, s.screen())
			}
			for _, want := range []string{tt.id, tt.status, tt.assignee} {
				if !strings.Contains(lines[1], want) {
					t.Errorf("second Detail line = %q, want it to contain %q\nscreen:\n%s", lines[1], want, s.screen())
				}
			}
		})
	}
}

// tallTerminal returns the size of a terminal tall enough to show the whole
// detail of any seeded Issue without scrolling.
func tallTerminal() (width, height int) {
	return 200, 100
}

// Keys that select, from launch, each Issue the detail tests look at. At
// launch the Epics pane is focused on seed-a; j selects "(no epic)", whose
// Issues are seed-c then seed-d.
const (
	selectSeedC = "jl"
	selectSeedD = "jlj"
	// selectSeedA22 selects seed-a.2.2, the fourth row of seed-a's tree.
	selectSeedA22 = "ljjj"
)

func TestTheDescriptionIsRenderedAsMarkdown(t *testing.T) {
	// At launch the Epics pane is focused on seed-a, whose description has
	// headings, a list and a code block.
	s := launch(t, bdtest.SeededReplay(t))

	detail := s.detail()
	for _, want := range []string{"• Fewer steps", "• Clearer errors", "make deploy-checkout"} {
		if !strings.Contains(detail, want) {
			t.Errorf("Detail pane does not show %q:\n%s", want, detail)
		}
	}
	for _, source := range []string{"- Fewer steps", "```"} {
		if strings.Contains(detail, source) {
			t.Errorf("Detail pane shows the markdown source %q:\n%s", source, detail)
		}
	}
	// A heading differs from a paragraph only in its styling, which exists
	// only in the escape sequences that screen() strips.
	if !s.rawLineIsBold("Goals") {
		t.Errorf("the heading Goals is not drawn bold:\n%q", s.rawLine("Goals"))
	}
}

// rawLine returns the line of the raw View content, escape sequences
// included, that contains text, or "" when there is none.
func (s *session) rawLine(text string) string {
	for l := range strings.Lines(s.model.View().Content) {
		if strings.Contains(l, text) {
			return l
		}
	}
	return ""
}

// rawLineIsBold reports whether an escape sequence turning bold on (SGR
// parameter 1) comes before text on its line of the raw View content.
func (s *session) rawLineIsBold(text string) bool {
	l := s.rawLine(text)
	before := l[:max(strings.Index(l, text), 0)]
	for _, seq := range sgr.FindAllStringSubmatch(before, -1) {
		if slices.Contains(strings.Split(seq[1], ";"), "1") {
			return true
		}
	}
	return false
}

// sgr matches a Select Graphic Rendition escape sequence, capturing its
// parameters.
var sgr = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

// section returns the trimmed lines of the Detail pane's section under
// heading, up to the next blank line, or nil when there is no such section.
func (s *session) section(heading string) []string {
	lines, _, _ := s.pane("Detail")
	for i, l := range lines {
		if strings.TrimSpace(l) != heading {
			continue
		}
		body := []string{}
		for _, b := range lines[i+1:] {
			if strings.TrimSpace(b) == "" {
				break
			}
			body = append(body, strings.TrimSpace(b))
		}
		return body
	}
	return nil
}

func TestBlockingAndBlockedByIssuesAreListed(t *testing.T) {
	tests := []struct {
		name    string
		keys    string
		heading string
		want    string
	}{
		{name: "an Issue that blocks another", keys: selectSeedC, heading: "Blocks", want: "seed-d  Update screenshots in the README"},
		{name: "an Issue blocked by another", keys: selectSeedD, heading: "Blocked by", want: "seed-c  Totals overflow on narrow screens"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(tallTerminal())

			s.press(tt.keys)

			body := s.section(tt.heading)
			if len(body) != 1 || !strings.Contains(body[0], tt.want) {
				t.Errorf("%s section = %q, want one line with %q\nscreen:\n%s", tt.heading, body, tt.want, s.screen())
			}
		})
	}
}

func TestCommentsAndNotesAreShown(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	s.press(selectSeedC)

	comments := strings.Join(s.section("Comments"), "\n")
	for _, want := range []string{bdtest.MeName, "Reproduced on an iPhone SE."} {
		if !strings.Contains(comments, want) {
			t.Errorf("Comments section does not show %q:\n%s", want, s.screen())
		}
	}
	if notes := s.section("Notes"); len(notes) != 1 || notes[0] != "Only Safari is affected." {
		t.Errorf("Notes section = %q, want the Issue's notes\nscreen:\n%s", notes, s.screen())
	}
}

func TestCommentsAreShownInTheOrderTheyWereMade(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	s.press("ljj") // seed-a.2.1

	detail := s.detail()
	first, second := strings.Index(detail, "Started on the card provider adapter."), strings.Index(detail, "Adapter done; tests next.")
	if first < 0 || second < 0 || first > second {
		t.Errorf("comments are not both shown, oldest first:\n%s", detail)
	}
}

func TestPriorityTypeLabelsExternalReferenceAndTimesAreShown(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(tallTerminal())

	s.press(selectSeedC)

	// The recordings set every time to 2026-01-01T00:00:00Z.
	for _, want := range [][]string{
		{"Priority", "P0"},
		{"Type", "bug"},
		{"Labels", "regression, ui"},
		{"External ref", "gh-42"},
		{"Created", "2026-01-01 00:00"},
		{"Updated", "2026-01-01 00:00"},
	} {
		if line := s.detailLine(want[0]); !strings.Contains(line, want[1]) {
			t.Errorf("Detail line for %s = %q, want it to contain %q\nscreen:\n%s", want[0], line, want[1], s.screen())
		}
	}
}

func TestASectionWithNoContentIsOmitted(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-a.2.2 has no description, notes, comments, labels or external
	// reference, and blocks nothing.
	s.press(selectSeedA22)

	if s.section("Blocked by") == nil {
		t.Fatalf("seed-a.2.2's detail is not shown:\n%s", s.screen())
	}
	for _, heading := range []string{"Blocks", "Comments", "Notes"} {
		if s.section(heading) != nil {
			t.Errorf("Detail pane has an empty %s section:\n%s", heading, s.screen())
		}
	}
	for _, label := range []string{"Labels", "External ref"} {
		if line := s.detailLine(label); line != "" {
			t.Errorf("Detail pane shows an empty %s line %q", label, line)
		}
	}
	// The id line is followed by the blank line before Blocked by, not by a
	// blank description.
	lines, _, _ := s.pane("Detail")
	if len(lines) < 4 || strings.TrimSpace(lines[3]) != "Blocked by" {
		t.Errorf("Detail pane does not go from its id line straight to Blocked by:\n%s", strings.Join(lines, "\n"))
	}
}

func TestWithTheEpicsPaneFocusedTheSelectedEpicsDetailIsShown(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	if line := s.detailLine("seed-a "); line == "" {
		t.Errorf("Detail pane does not show the selected Epic seed-a:\n%s", s.screen())
	}

	s.press("j") // "(no epic)"

	if detail := strings.TrimSpace(s.detail()); detail != "" {
		t.Errorf("Detail pane on \"(no epic)\" shows:\n%s", detail)
	}
}

func TestWithTheDetailPaneFocusedALongDescriptionScrolls(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press(selectSeedD + "l")

	// seed-d's description ends far below the bottom of a 24-row terminal.
	const title, end = "Update screenshots in the README", "Commit them in one change."
	if s.detailLine(end) != "" || s.detailLine(title) == "" {
		t.Fatalf("before scrolling, the Detail pane should show the title and not the end:\n%s", s.screen())
	}

	s.press(strings.Repeat("j", 80))

	if s.detailLine(end) == "" || s.detailLine(title) != "" {
		t.Errorf("after j, the Detail pane should show the end and not the title:\n%s", s.screen())
	}
	if line := s.paneLine("Issues", selectionMarker); !strings.Contains(line, "seed-d") {
		t.Errorf("j in the Detail pane moved the Issues selection to %q", line)
	}

	s.press(strings.Repeat("k", 80))

	if s.detailLine(title) == "" {
		t.Errorf("after k, the Detail pane should show the title again:\n%s", s.screen())
	}
}

func TestEnterZoomsTheDetailPaneAndEscOrQReturnsToThreePanes(t *testing.T) {
	for _, back := range []tea.KeyPressMsg{{Code: tea.KeyEscape}, {Code: 'q', Text: "q"}} {
		t.Run(back.String(), func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.press(selectSeedC)

			s.pressKey(tea.KeyPressMsg{Code: tea.KeyEnter})

			if _, _, ok := s.pane("Epics"); ok {
				t.Errorf("zoomed screen still shows the Epics pane:\n%s", s.screen())
			}
			if s.detailLine("Totals overflow on narrow screens") == "" {
				t.Errorf("zoomed screen does not show seed-c's detail:\n%s", s.screen())
			}

			s.pressKey(back)

			if s.quit {
				t.Fatalf("%s while zoomed quit lazybd", back)
			}
			for _, heading := range []string{"Epics", "Issues", "Detail"} {
				if _, _, ok := s.pane(heading); !ok {
					t.Errorf("after %s the %s pane is not shown:\n%s", back, heading, s.screen())
				}
			}
		})
	}
}

func TestChangingSelectionIssuesOneDetailReadForTheNewlySelectedIssue(t *testing.T) {
	tests := []struct {
		name string
		keys string
		want []string
	}{
		{name: "launch reads the selected Epic", keys: "", want: []string{"seed-a"}},
		{name: "(no epic) reads nothing", keys: "j", want: []string{"seed-a"}},
		{name: "focusing the Issues pane reads its selected Issue", keys: "jl", want: []string{"seed-a", "seed-c"}},
		{name: "moving the selection reads the new Issue", keys: "jlj", want: []string{"seed-a", "seed-c", "seed-d"}},
		{name: "j on the last row reads nothing more", keys: "jljj", want: []string{"seed-a", "seed-c", "seed-d"}},
		{name: "focusing the Detail pane reads nothing more", keys: "jljl", want: []string{"seed-a", "seed-c", "seed-d"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replay := bdtest.SeededReplay(t)
			s := launch(t, replay)

			s.press(tt.keys)

			if shown := detailReads(replay); !slices.Equal(shown, tt.want) {
				t.Errorf("after %q detail reads = %q, want %q", tt.keys, shown, tt.want)
			}
		})
	}
}

func TestWhileZoomedPaneKeysDoNotActOnTheHiddenPanes(t *testing.T) {
	// Each key starts from an Issues pane selection it would otherwise move,
	// or from which it would otherwise move the focus.
	tests := []struct {
		name string
		from string
		keys []tea.KeyPressMsg
	}{
		{name: "h", from: selectSeedC, keys: keys("h")},
		{name: "l", from: selectSeedC, keys: keys("l")},
		{name: "G", from: selectSeedC, keys: keys("G")},
		{name: "gg", from: selectSeedD, keys: keys("gg")},
		{name: "ctrl-d", from: selectSeedC, keys: []tea.KeyPressMsg{ctrl('d')}},
		{name: "ctrl-u", from: selectSeedD, keys: []tea.KeyPressMsg{ctrl('u')}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replay := bdtest.SeededReplay(t)
			s := launch(t, replay)
			s.press(tt.from)
			selected := s.paneLine("Issues", selectionMarker)
			reads := detailReads(replay)
			s.pressKey(enter)

			for _, k := range tt.keys {
				s.pressKey(k)
			}

			if _, _, ok := s.pane("Epics"); ok {
				t.Errorf("%s left the zoom:\n%s", tt.name, s.screen())
			}
			if got := detailReads(replay); !slices.Equal(got, reads) {
				t.Errorf("%s while zoomed read details %q, want none beyond %q", tt.name, got, reads)
			}
			s.pressKey(esc)
			if _, focused, _ := s.pane("Issues"); !focused {
				t.Errorf("%s while zoomed moved the focus off the Issues pane:\n%s", tt.name, s.screen())
			}
			if got := s.paneLine("Issues", selectionMarker); got != selected {
				t.Errorf("%s while zoomed moved the Issues selection to %q, want %q", tt.name, got, selected)
			}
		})
	}
}

// keys returns the key presses that type text, one per rune.
func keys(text string) []tea.KeyPressMsg {
	var presses []tea.KeyPressMsg
	for _, r := range text {
		presses = append(presses, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return presses
}

func TestHelpOpenedWhileZoomedClosesBackToTheZoom(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press(selectSeedC)
	s.pressKey(enter)
	zoomed := s.screen()

	s.press("?")
	if s.bindingLine("Enter") == "" {
		t.Fatalf("? while zoomed did not open help:\n%s", s.screen())
	}
	s.pressKey(esc)

	if got := s.screen(); got != zoomed {
		t.Errorf("after Esc closed help the screen is:\n%s\nwant the zoomed detail:\n%s", got, zoomed)
	}
}

func TestADetailThatArrivesAfterTheSelectionHasMovedOnIsDiscarded(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press(selectSeedC)

	// bd is slow to answer for seed-d: its reply arrives only after the
	// selection has gone back to seed-c and seed-c's detail is shown.
	slow := s.pressHeld(tea.KeyPressMsg{Code: 'j', Text: "j"})
	s.press("k")
	s.run(slow)

	if lines, _, _ := s.pane("Detail"); len(lines) == 0 || !strings.Contains(lines[0], "Totals overflow on narrow screens") {
		t.Errorf("Detail pane should show seed-c, which is selected, not seed-d's late detail:\n%s", s.screen())
	}
}

// pressHeld sends one key press and returns the command it starts without
// running it, so the test can deliver bd's reply later, as a slow bd would.
func (s *session) pressHeld(key tea.KeyPressMsg) tea.Cmd {
	var cmd tea.Cmd
	s.model, cmd = s.model.Update(key)
	return cmd
}

func TestADetailThatCannotBeReadSaysSo(t *testing.T) {
	// seed-c is deleted after the snapshot loaded: bd answers its detail
	// read as it answers for an Issue that does not exist.
	s := launch(t, deletedIssue{Runner: bdtest.SeededReplay(t), id: "seed-c"})

	s.press(selectSeedC)

	if line := s.detailLine("Could not load"); !strings.Contains(line, "Could not load seed-c") {
		t.Errorf("Detail pane does not say seed-c could not be loaded:\n%s", s.screen())
	}
}

// deletedIssue is a runner that answers bd show for id with bd's recorded
// answer for seed-nope, an Issue the seeded database does not have, and sends
// every other command to Runner.
type deletedIssue struct {
	bd.Runner
	id string
}

func (r deletedIssue) Run(ctx context.Context, args ...string) (bd.Result, error) {
	if len(args) > 1 && args[0] == "show" && args[1] == r.id {
		args = slices.Clone(args)
		args[1] = "seed-nope"
	}
	return r.Runner.Run(ctx, args...)
}

// detailReads returns the id of each Issue whose detail lazybd has read, in
// the order it read them.
func detailReads(replay *bdtest.Replay) []string {
	var shown []string
	for _, call := range replay.Calls() {
		if len(call) > 1 && call[0] == "show" {
			shown = append(shown, call[1])
		}
	}
	return shown
}

// ctrl returns the key press of r with ctrl held, such as ctrl+d.
func ctrl(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl}
}

// enter is the Enter key, which press cannot spell.
var enter = tea.KeyPressMsg{Code: tea.KeyEnter}

func TestGgGAndCtrlDCtrlUMoveThroughTheDetailWhileItIsFocusedOrZoomed(t *testing.T) {
	// seed-d's description runs far below the bottom of a 24-row terminal,
	// whose Detail pane shows 21 lines: half a page is 10 lines.
	const halfPage = 10
	const title, end = "Update screenshots in the README", "Commit them in one change."
	tests := []struct {
		name string
		// open shows seed-d's detail with the keyboard on it.
		open func(s *session)
	}{
		{name: "focused", open: func(s *session) { s.press(selectSeedD + "l") }},
		{name: "zoomed", open: func(s *session) { s.press(selectSeedD); s.pressKey(enter) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replay := bdtest.SeededReplay(t)
			s := launch(t, replay)
			s.resize(80, 24)
			tt.open(s)
			top, _, _ := s.pane("Detail")
			if len(top) <= halfPage {
				t.Fatalf("Detail pane shows %d lines, want more than half a page:\n%s", len(top), s.screen())
			}

			s.press("G")
			if s.detailLine(end) == "" || s.detailLine(title) != "" {
				t.Errorf("after G the Detail pane should show the end and not the title:\n%s", s.screen())
			}

			s.press("gg")
			if got, _, _ := s.pane("Detail"); !slices.Equal(got, top) {
				t.Errorf("after gg the Detail pane shows:\n%s\nwant its top:\n%s", strings.Join(got, "\n"), strings.Join(top, "\n"))
			}

			s.pressKey(ctrl('d'))
			if got, _, _ := s.pane("Detail"); len(got) == 0 || got[0] != top[halfPage] {
				t.Errorf("after ctrl-d the Detail pane should start with %q, half a page down:\n%s", top[halfPage], s.screen())
			}

			s.pressKey(ctrl('u'))
			if got, _, _ := s.pane("Detail"); !slices.Equal(got, top) {
				t.Errorf("after ctrl-u the Detail pane shows:\n%s\nwant its top:\n%s", strings.Join(got, "\n"), strings.Join(top, "\n"))
			}

			s.press("G")
			s.pressKey(ctrl('d'))
			if s.detailLine(end) == "" {
				t.Errorf("ctrl-d at the bottom moved the end out of view:\n%s", s.screen())
			}

			if reads := detailReads(replay); !slices.Equal(reads, []string{"seed-a", "seed-c", "seed-d"}) {
				t.Errorf("detail reads = %q, want only those that selected seed-d", reads)
			}
		})
	}
}
