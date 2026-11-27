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

// Keys that put the cursor, from launch, on each Issue the detail tests open.
const (
	// atSeedA is seed-a, under the cursor at launch.
	atSeedA   = ""
	atSeedA1  = "l"
	atSeedA21 = "ljl"
	// atSeedA22 is seed-a.2.2, the second row inside the nested Epic seed-a.2.
	atSeedA22 = "ljlj"
	atSeedC   = "jl"
	atSeedD   = "jlj"
)

// open moves the cursor with keys and opens the detail page with Enter.
func (s *session) open(keys string) {
	s.press(keys)
	s.pressKey(enter)
}

// page returns the detail page's lines below the header joined into one text.
func (s *session) page() string {
	return strings.Join(s.body(), "\n")
}

// tallTerminal returns the size of a terminal tall enough to show the whole
// detail of any seeded Issue without scrolling.
func tallTerminal() (width, height int) {
	return 200, 100
}

func TestEnterOpensTheDetailPageOfTheRowUnderTheCursor(t *testing.T) {
	tests := []struct {
		name string
		// keys put the cursor on the Issue from launch.
		keys     string
		header   string
		title    string
		id       string
		status   string
		assignee string
	}{
		{
			name: "a Top-level Epic", keys: atSeedA, header: "/seed-a · detail",
			title: "Checkout redesign", id: "seed-a", status: "open", assignee: "unassigned",
		},
		{
			name: "an Issue assigned to Me", keys: atSeedA1, header: "/seed-a/seed-a.1 · detail",
			title: "Collapse address and payment steps", id: "seed-a.1", status: "in_progress", assignee: bdtest.MeName,
		},
		{
			name: "an unassigned Issue", keys: atSeedA22, header: "/seed-a/seed-a.2/seed-a.2.2 · detail",
			title: "Add wallet provider", id: "seed-a.2.2", status: "open", assignee: "unassigned",
		},
		{
			name: "a No-epic Issue", keys: atSeedC, header: "/(no epic)/seed-c · detail",
			title: "Totals overflow on narrow screens", id: "seed-c", status: "open", assignee: "Riley Reviewer",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.open(tt.keys)

			if got := s.header(); got != tt.header {
				t.Errorf("header = %q, want %q", got, tt.header)
			}
			lines := s.body()
			if len(lines) < 2 {
				t.Fatalf("no detail page with a title and an id line on screen:\n%s", s.screen())
			}
			if !strings.Contains(lines[0], tt.title) {
				t.Errorf("first line = %q, want the title %q\nscreen:\n%s", lines[0], tt.title, s.screen())
			}
			for _, want := range []string{tt.id, tt.status, tt.assignee} {
				if !strings.Contains(lines[1], want) {
					t.Errorf("second line = %q, want it to contain %q\nscreen:\n%s", lines[1], want, s.screen())
				}
			}
		})
	}
}

func TestEnterOnNoEpicDoesNothing(t *testing.T) {
	replay := bdtest.SeededReplay(t)
	s := launch(t, replay)
	s.press("j")
	before := s.screen()

	s.pressKey(enter)

	if got := s.screen(); got != before {
		t.Errorf("Enter on (no epic) changed the screen to:\n%s\nwant:\n%s", got, before)
	}
	if reads := detailReads(replay); len(reads) != 0 {
		t.Errorf("Enter on (no epic) read details %q", reads)
	}
}

func TestTheDescriptionIsRenderedAsMarkdown(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-a's description has headings, a list and a code block.
	s.open(atSeedA)

	page := s.page()
	for _, want := range []string{"• Fewer steps", "• Clearer errors", "make deploy-checkout"} {
		if !strings.Contains(page, want) {
			t.Errorf("detail page does not show %q:\n%s", want, page)
		}
	}
	for _, source := range []string{"- Fewer steps", "```"} {
		if strings.Contains(page, source) {
			t.Errorf("detail page shows the markdown source %q:\n%s", source, page)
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

// section returns the trimmed lines of the detail page's section under
// heading, up to the next blank line, or nil when there is no such section.
func (s *session) section(heading string) []string {
	lines := s.body()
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
		{name: "an Issue that blocks another", keys: atSeedC, heading: "Blocks", want: "seed-d  Update screenshots in the README"},
		{name: "an Issue blocked by another", keys: atSeedD, heading: "Blocked by", want: "seed-c  Totals overflow on narrow screens"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(tallTerminal())

			s.open(tt.keys)

			body := s.section(tt.heading)
			if len(body) != 1 || !strings.Contains(body[0], tt.want) {
				t.Errorf("%s section = %q, want one line with %q\nscreen:\n%s", tt.heading, body, tt.want, s.screen())
			}
		})
	}
}

func TestCommentsAndNotesAreShown(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	s.open(atSeedC)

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

	s.open(atSeedA21)

	page := s.page()
	first, second := strings.Index(page, "Started on the card provider adapter."), strings.Index(page, "Adapter done; tests next.")
	if first < 0 || second < 0 || first > second {
		t.Errorf("comments are not both shown, oldest first:\n%s", page)
	}
}

func TestPriorityTypeLabelsExternalReferenceAndTimesAreShown(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(tallTerminal())

	s.open(atSeedC)

	// The recordings set every time to 2026-01-01T00:00:00Z.
	for _, want := range [][]string{
		{"Priority", "P0"},
		{"Type", "bug"},
		{"Labels", "regression, ui"},
		{"External ref", "gh-42"},
		{"Created", "2026-01-01 00:00"},
		{"Updated", "2026-01-01 00:00"},
	} {
		if line := s.bodyLine(want[0]); !strings.Contains(line, want[1]) {
			t.Errorf("line for %s = %q, want it to contain %q\nscreen:\n%s", want[0], line, want[1], s.screen())
		}
	}
}

func TestASectionWithNoContentIsOmitted(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-a.2.2 has no description, notes, comments, labels or external
	// reference, and blocks nothing.
	s.open(atSeedA22)

	if s.section("Blocked by") == nil {
		t.Fatalf("seed-a.2.2's detail is not shown:\n%s", s.screen())
	}
	for _, heading := range []string{"Blocks", "Comments", "Notes"} {
		if s.section(heading) != nil {
			t.Errorf("detail page has an empty %s section:\n%s", heading, s.screen())
		}
	}
	for _, label := range []string{"Labels", "External ref"} {
		if line := s.bodyLine(label); line != "" {
			t.Errorf("detail page shows an empty %s line %q", label, line)
		}
	}
	// The id line is followed by the blank line before Blocked by, not by a
	// blank description.
	lines := s.body()
	if len(lines) < 4 || strings.TrimSpace(lines[3]) != "Blocked by" {
		t.Errorf("detail page does not go from its id line straight to Blocked by:\n%s", strings.Join(lines, "\n"))
	}
}

func TestDashReturnsFromTheDetailPageToTheListingWithTheCursorUnchanged(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press(atSeedD)
	listing := s.screen()

	s.open("")
	s.press("j-")

	if got := s.screen(); got != listing {
		t.Errorf("after - the screen is:\n%s\nwant the listing from before Enter:\n%s", got, listing)
	}
}

func TestKeysThatActOnAListingDoNothingOnTheDetailPage(t *testing.T) {
	tests := []struct {
		name string
		key  tea.KeyPressMsg
	}{
		{name: "h", key: tea.KeyPressMsg{Code: 'h', Text: "h"}},
		{name: "l", key: tea.KeyPressMsg{Code: 'l', Text: "l"}},
		{name: "Enter", key: enter},
		{name: "Esc", key: esc},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replay := bdtest.SeededReplay(t)
			s := launch(t, replay)
			s.open(atSeedC)
			page := s.screen()

			s.pressKey(tt.key)

			if got := s.screen(); got != page {
				t.Errorf("%s on the detail page changed the screen to:\n%s\nwant:\n%s", tt.name, got, page)
			}
			if reads := detailReads(replay); !slices.Equal(reads, []string{"seed-c"}) {
				t.Errorf("detail reads = %q, want only seed-c's", reads)
			}
		})
	}
}

func TestOnTheDetailPageJAndKScrollALongDescription(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	s.open(atSeedD)

	// seed-d's description ends far below the bottom of a 24-row terminal.
	const title, end = "Update screenshots in the README", "Commit them in one change."
	if s.bodyLine(end) != "" || s.bodyLine(title) == "" {
		t.Fatalf("before scrolling, the detail page should show the title and not the end:\n%s", s.screen())
	}

	s.press(strings.Repeat("j", 80))

	if s.bodyLine(end) == "" || s.bodyLine(title) != "" {
		t.Errorf("after j, the detail page should show the end and not the title:\n%s", s.screen())
	}

	s.press(strings.Repeat("k", 80))

	if s.bodyLine(title) == "" {
		t.Errorf("after k, the detail page should show the title again:\n%s", s.screen())
	}
}

func TestOnTheDetailPageGgGAndCtrlDCtrlUScroll(t *testing.T) {
	// A 24-row terminal shows 23 lines of the page below its header: half a
	// page is 11 lines.
	const halfPage = 11
	const title, end = "Update screenshots in the README", "Commit them in one change."
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(80, 24)
	s.open(atSeedD)
	top := s.body()
	if len(top) <= halfPage {
		t.Fatalf("detail page shows %d lines, want more than half a page:\n%s", len(top), s.screen())
	}

	s.press("G")
	if s.bodyLine(end) == "" || s.bodyLine(title) != "" {
		t.Errorf("after G the detail page should show the end and not the title:\n%s", s.screen())
	}

	s.press("gg")
	if got := s.body(); !slices.Equal(got, top) {
		t.Errorf("after gg the detail page shows:\n%s\nwant its top:\n%s", strings.Join(got, "\n"), strings.Join(top, "\n"))
	}

	s.pressKey(ctrl('d'))
	if got := s.body(); len(got) == 0 || got[0] != top[halfPage] {
		t.Errorf("after ctrl-d the detail page should start with %q, half a page down:\n%s", top[halfPage], s.screen())
	}

	s.pressKey(ctrl('u'))
	if got := s.body(); !slices.Equal(got, top) {
		t.Errorf("after ctrl-u the detail page shows:\n%s\nwant its top:\n%s", strings.Join(got, "\n"), strings.Join(top, "\n"))
	}

	s.press("G")
	s.pressKey(ctrl('d'))
	if s.bodyLine(end) == "" {
		t.Errorf("ctrl-d at the bottom moved the end out of view:\n%s", s.screen())
	}
}

func TestAViewNeverRunsPastTheBottomOfTheTerminal(t *testing.T) {
	// A screen taller than the terminal scrolls its header out of view.
	tests := []struct {
		name string
		open func(s *session)
	}{
		{name: "a listing", open: func(s *session) { s.press("l") }},
		{name: "a detail page", open: func(s *session) { s.open(atSeedD) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(80, 3)
			tt.open(s)

			if lines := strings.Split(s.screen(), "\n"); len(lines) > 3 {
				t.Errorf("the screen is %d lines tall in a 3-row terminal:\n%q", len(lines), s.screen())
			}
		})
	}
}

func TestTheDetailIsReadOnceWhenTheDetailPageOpens(t *testing.T) {
	tests := []struct {
		name string
		// keys are pressed from launch; "\r" stands for Enter.
		keys string
		want []string
	}{
		{name: "launch reads no detail", keys: "", want: nil},
		{name: "moving the cursor and drilling in and out reads none", keys: "jljk-ljljG", want: nil},
		{name: "Enter reads the Issue under the cursor", keys: "jl\r", want: []string{"seed-c"}},
		{name: "Enter on an Epic reads it", keys: "\r", want: []string{"seed-a"}},
		{name: "scrolling the detail page reads nothing more", keys: "jlj\rjjkG", want: []string{"seed-d"}},
		{name: "each Enter reads the Issue it opens", keys: "jl\r-j\r", want: []string{"seed-c", "seed-d"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replay := bdtest.SeededReplay(t)
			s := launch(t, replay)

			for _, r := range tt.keys {
				if r == '\r' {
					s.pressKey(enter)
				} else {
					s.press(string(r))
				}
			}

			if got := detailReads(replay); !slices.Equal(got, tt.want) {
				t.Errorf("after %q detail reads = %q, want %q", tt.keys, got, tt.want)
			}
		})
	}
}

func TestHelpOpenedOnTheDetailPageClosesBackToIt(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.open(atSeedC)
	page := s.screen()

	s.press("?")
	if s.bindingLine("Enter") == "" {
		t.Fatalf("? on the detail page did not open help:\n%s", s.screen())
	}
	s.pressKey(esc)

	if got := s.screen(); got != page {
		t.Errorf("after Esc closed help the screen is:\n%s\nwant the detail page:\n%s", got, page)
	}
}

func TestADetailThatArrivesAfterItsPageWasLeftIsDiscarded(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press(atSeedC)

	// bd is slow to answer for seed-c: its reply arrives only after the user
	// has gone back and opened seed-d.
	slow := s.pressHeld(enter)
	s.press("-j")
	s.pressKey(enter)
	s.run(slow)

	if lines := s.body(); len(lines) == 0 || !strings.Contains(lines[0], "Update screenshots in the README") {
		t.Errorf("detail page should show seed-d, which is open, not seed-c's late detail:\n%s", s.screen())
	}
}

func TestADetailThatArrivesAfterReturningToTheListingIsDiscarded(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press(atSeedC)
	listing := s.screen()

	slow := s.pressHeld(enter)
	s.press("-")
	s.run(slow)

	if got := s.screen(); got != listing {
		t.Errorf("after seed-c's late detail arrived the screen is:\n%s\nwant the listing:\n%s", got, listing)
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

	s.open(atSeedC)

	if line := s.bodyLine("Could not load"); !strings.Contains(line, "Could not load seed-c") {
		t.Errorf("detail page does not say seed-c could not be loaded:\n%s", s.screen())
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
