package app_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// panelConfig is a config file choosing the panel layout, with the detail
// column at its default side and width.
const panelConfig = "layout = \"panel\"\n"

// borderColumn returns the column of the column border: the column of cells
// holding │ on every row of the screen's body, or -1 when there is none.
func (s *session) borderColumn() int {
	body := s.body()
	if len(body) == 0 {
		return -1
	}
	for col, r := range []rune(body[0]) {
		if r != '│' {
			continue
		}
		border := true
		for _, l := range body[1:] {
			if rs := []rune(l); col >= len(rs) || rs[col] != '│' {
				border = false
				break
			}
		}
		if border {
			return col
		}
	}
	return -1
}

// panes returns the screen's body split at the column border: the text left
// of it and the text right of it on each row, without trailing spaces. ok is
// false when the screen shows no column border.
func (s *session) panes() (left, right []string, ok bool) {
	col := s.borderColumn()
	if col < 0 {
		return nil, nil, false
	}
	for _, l := range s.body() {
		rs := []rune(l)
		left = append(left, strings.TrimRight(string(rs[:col]), " "))
		right = append(right, strings.TrimRight(string(rs[col+1:]), " "))
	}
	return left, right, true
}

// columns returns the listing column's and the detail column's text, each
// row on its own line, with detailOn the side the detail column is on. It
// fails the test when the screen shows no column border.
func (s *session) columns(detailOn string) (listing, detail string) {
	s.t.Helper()
	left, right, ok := s.panes()
	if !ok {
		s.t.Fatalf("the screen shows no column border:\n%s", s.screen())
	}
	if detailOn == "left" {
		left, right = right, left
	}
	return strings.Join(left, "\n"), strings.Join(right, "\n")
}

// settle waits long enough for the detail column to load the Issue the
// cursor rests on, firing the timers the application set meanwhile.
func (s *session) settle() {
	s.waitUntil(s.clock.Add(time.Second))
}

// detailLoads counts the loads of the detail of the Issue with id issued
// through replay.
func detailLoads(replay *bdtest.Replay, id string) int {
	n := 0
	for _, call := range replay.Calls() {
		if len(call) > 1 && call[0] == "show" && call[1] == id {
			n++
		}
	}
	return n
}

func TestThePanelLayoutShowsTheDetailOfTheRowUnderTheCursorBesideTheListing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		// detailOn is the side the detail column must be on.
		detailOn string
	}{
		{name: "on the right by default", config: panelConfig, detailOn: "right"},
		{name: "on the right", config: panelConfig + "detail_position = \"right\"\n", detailOn: "right"},
		{name: "on the left", config: panelConfig + "detail_position = \"left\"\n", detailOn: "left"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), tt.config)
			s.resize(160, 40)

			listing, detail := s.columns(tt.detailOn)

			for _, want := range []string{"seed-a ", "(no epic)"} {
				if !strings.Contains(listing, want) {
					t.Errorf("the listing column does not show %q:\n%s", want, s.screen())
				}
			}
			// seed-a, under the cursor at launch: its title, fields,
			// Assignee and markdown description.
			for _, want := range []string{"Checkout redesign", "seed-a  open  unassigned", "Rebuild the checkout flow", "Priority", "P1"} {
				if !strings.Contains(detail, want) {
					t.Errorf("the detail column does not show %q:\n%s", want, s.screen())
				}
			}
			if strings.Contains(detail, "(no epic)") {
				t.Errorf("the detail column shows the listing:\n%s", s.screen())
			}
		})
	}
}

func TestTheSingleLayoutShowsNoDetailColumn(t *testing.T) {
	t.Parallel()
	for _, config := range []string{"", "layout = \"single\"\n", "layout = \"grid\"\n"} {
		t.Run(config, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), config)
			s.resize(160, 40)

			if s.borderColumn() >= 0 || s.line("Rebuild the checkout flow") != "" {
				t.Errorf("with the config %q the screen shows a detail column:\n%s", config, s.screen())
			}
		})
	}
}

func TestTheDetailColumnTakesTheConfiguredShareOfTheWidth(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		config   string
		detailOn string
		// columns is how many of the terminal's 100 columns the detail
		// column must take, beside the border.
		columns int
	}{
		{name: "half by default", config: panelConfig, detailOn: "right", columns: 50},
		{name: "a quarter", config: panelConfig + "detail_width = 25\n", detailOn: "right", columns: 25},
		{name: "on the left", config: panelConfig + "detail_width = 30\ndetail_position = \"left\"\n", detailOn: "left", columns: 30},
		{name: "half when out of range", config: panelConfig + "detail_width = 95\n", detailOn: "right", columns: 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), tt.config)
			s.resize(100, 20)
			// z, bound to nothing, clears the warning about a width out of
			// range, which would otherwise break the column border.
			s.press("z")

			border := s.borderColumn()
			if border < 0 {
				t.Fatalf("the screen shows no column border:\n%s", s.screen())
			}
			got := 100 - border - 1
			if tt.detailOn == "left" {
				got = border
			}
			if got != tt.columns {
				t.Errorf("the detail column is %d columns wide, want %d:\n%s", got, tt.columns, s.screen())
			}
		})
	}
}

func TestTheDetailColumnFollowsTheCursor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		keys  string
		title string
	}{
		{keys: atSeedA, title: "Checkout redesign"},
		{keys: atSeedA1, title: "Collapse address and payment steps"},
		{keys: "lj", title: "Payment providers"},
		{keys: atSeedA21, title: "Add card provider"},
		{keys: atSeedA22, title: "Add wallet provider"},
		{keys: atSeedD, title: "Update screenshots in the README"},
		{keys: "ljljk", title: "Add card provider"},
		{keys: "ljlh", title: "Payment providers"},
	}
	for _, tt := range tests {
		t.Run(tt.keys, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), panelConfig)
			s.resize(160, 40)

			s.press(tt.keys)
			s.settle()

			if _, detail := s.columns("right"); !strings.Contains(detail, tt.title) {
				t.Errorf("after %q the detail column does not show %q:\n%s", tt.keys, tt.title, s.screen())
			}
		})
	}
}

func TestTheDetailColumnIsEmptyWithNoIssueUnderTheCursor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// show brings the cursor to a row that is no Issue, or empties the
		// listing.
		show func(s *session)
	}{
		{name: "the (no epic) entry", show: func(s *session) { s.press("j") }},
		{name: "an empty listing", show: func(s *session) { s.press("/nothing matches this"); s.pressKey(enter) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			replay := bdtest.SeededReplay(t)
			s := launchWithConfig(t, replay, panelConfig)
			s.resize(160, 40)

			tt.show(s)
			s.settle()

			if _, detail := s.columns("right"); strings.TrimSpace(detail) != "" {
				t.Errorf("the detail column is not empty:\n%s", s.screen())
			}
			// Only seed-a's detail, under the cursor at launch, was loaded.
			for _, call := range replay.Calls() {
				if call[0] == "show" && call[1] != "seed-a" {
					t.Errorf("the detail column loaded %q", call)
				}
			}
		})
	}
}

func TestTheDetailColumnShowsALoadingLineUntilTheDetailLoads(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), panelConfig)
	s.resize(160, 40)

	s.press("lj")

	if _, detail := s.columns("right"); strings.TrimSpace(detail) != "loading…" {
		t.Errorf("before the detail loads the detail column shows\n%s\nwant only a loading line", detail)
	}
	s.settle()
	if _, detail := s.columns("right"); !strings.Contains(detail, "Payment providers") || strings.Contains(detail, "loading…") {
		t.Errorf("once the detail loads the detail column shows\n%s\nwant the detail of seed-a.2", detail)
	}
}

func TestAQuickRunOfCursorMovesLoadsOnlyTheRowWhereTheCursorSettles(t *testing.T) {
	t.Parallel()
	replay := bdtest.SeededReplay(t)
	s := launchWithConfig(t, replay, panelConfig)
	s.resize(160, 40)
	s.press("l")

	// From seed-a.1 to seed-a.2, seed-a.4, back to seed-a.2 and on to
	// seed-a.4, all at once.
	s.press("jjkj")
	if got := detailLoads(replay, "seed-a.4"); got != 0 {
		t.Errorf("before the cursor rested seed-a.4's detail was loaded %d times, want none yet", got)
	}
	s.settle()

	if got := detailLoads(replay, "seed-a.2"); got != 0 {
		t.Errorf("seed-a.2, passed over, had its detail loaded %d times, want none", got)
	}
	if got := detailLoads(replay, "seed-a.4"); got != 1 {
		t.Errorf("seed-a.4, where the cursor settled, had its detail loaded %d times, want 1", got)
	}
}

func TestReturningToARowAlreadySeenShowsItsDetailWithoutALoad(t *testing.T) {
	t.Parallel()
	replay := bdtest.SeededReplay(t)
	s := launchWithConfig(t, replay, panelConfig)
	s.resize(160, 40)
	s.press("l")
	s.press("j")
	s.settle()

	// Back to seed-a.1 and on to seed-a.2 again, without waiting.
	for _, step := range []struct{ key, id, title string }{
		{key: "k", id: "seed-a.1", title: "Collapse address and payment steps"},
		{key: "j", id: "seed-a.2", title: "Payment providers"},
	} {
		s.press(step.key)

		if _, detail := s.columns("right"); !strings.Contains(detail, step.title) {
			t.Errorf("back on %s the detail column does not show %q at once:\n%s", step.id, step.title, s.screen())
		}
		if got := detailLoads(replay, step.id); got != 1 {
			t.Errorf("back on %s its detail has been loaded %d times, want only the first time", step.id, got)
		}
	}
}

func TestARefreshReloadsTheDetailColumnsIssue(t *testing.T) {
	t.Parallel()
	replay := bdtest.SeededReplay(t)
	s := launchWithConfig(t, replay, panelConfig)
	s.resize(160, 40)
	s.press("l")

	s.tick()

	if got := detailLoads(replay, "seed-a.1"); got != 2 {
		t.Errorf("after a refresh seed-a.1's detail has been loaded %d times, want 2", got)
	}
}

func TestARefreshShowsAChangeToTheDetailColumnsIssue(t *testing.T) {
	t.Parallel()
	dir := bdtest.Seed(t)
	s := launchWithConfig(t, bdtest.IsolatedExec(dir), panelConfig)
	s.resize(160, 40)
	s.press("l")

	agent(t, dir, "update", "seed-a.1", "--description", "Now one step.")
	s.tick()

	if _, detail := s.columns("right"); !strings.Contains(detail, "Now one step.") {
		t.Errorf("after a refresh the detail column does not show seed-a.1's new description:\n%s", s.screen())
	}
}

func TestADetailArrivingAfterTheCursorLeftItsRowIsDropped(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), panelConfig)
	s.resize(160, 40)
	s.press("l")
	s.press("j")
	// seed-a.2's detail is requested, but bd answers only once the cursor
	// is back on seed-a.1.
	s.hold()
	s.settle()
	s.press("k")

	s.release()

	_, detail := s.columns("right")
	if !strings.Contains(detail, "Collapse address and payment steps") || strings.Contains(detail, "Payment providers") {
		t.Errorf("after seed-a.2's late detail arrived the detail column shows\n%s\nwant seed-a.1's", detail)
	}
}

func TestTheSingleLayoutLoadsNoDetailAsTheCursorMoves(t *testing.T) {
	t.Parallel()
	replay := bdtest.SeededReplay(t)
	s := launch(t, replay)

	s.press("ljj")
	s.settle()
	s.tick()

	for _, call := range replay.Calls() {
		if call[0] == "show" {
			t.Errorf("the single layout loaded %q", call)
		}
	}
}

func TestInThePanelLayoutKeysActOnTheListingsIssue(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), panelConfig)
	s.resize(160, 40)
	s.press(atSeedA21)
	s.settle()

	s.press("y")
	if want := []string{"seed-a.2.1"}; !slices.Equal(s.copied, want) {
		t.Errorf("y copied %q, want %q", s.copied, want)
	}

	s.pressKey(enter)
	if got, want := s.header(), "/seed-a/seed-a.2/seed-a.2.1 · detail"; got != want {
		t.Errorf("Enter opened %q, want the full detail page %q", got, want)
	}
	if s.borderColumn() >= 0 {
		t.Errorf("the full detail page shows a column border:\n%s", s.screen())
	}

	s.press("-")
	if _, detail := s.columns("right"); !strings.Contains(detail, "Add card provider") {
		t.Errorf("back from the detail page the detail column does not show seed-a.2.1:\n%s", s.screen())
	}
}

func TestInThePanelLayoutOverlaysAndTheStatusLineSpanTheWholeScreen(t *testing.T) {
	t.Parallel()
	// Help, the status filter menu, the status setter, the priority prompt
	// and the Assignee picker.
	for _, keys := range []string{"?", "f", "t", "p", "A"} {
		t.Run(keys, func(t *testing.T) {
			t.Parallel()
			single := launch(t, bdtest.SeededReplay(t))
			single.resize(120, 40)
			panel := launchWithConfig(t, bdtest.SeededReplay(t), panelConfig)
			panel.resize(120, 40)

			if got, want := panel.statusLine(), single.statusLine(); got != want {
				t.Errorf("the panel layout's status line is %q, want the single layout's %q", got, want)
			}
			single.press(keys)
			panel.press(keys)

			if got, want := panel.screen(), single.screen(); got != want {
				t.Errorf("after %q the panel layout shows\n%s\nwant what the single layout shows:\n%s", keys, got, want)
			}
		})
	}
}

func TestRSwitchesBetweenSingleAndPanelKeepingWhereTheUserIs(t *testing.T) {
	t.Parallel()
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(160, 40)
	// Closed shown, drilled into seed-a, the cursor on seed-a.2.
	s.press("clj")

	for _, step := range []struct {
		config string
		panel  bool
	}{
		{config: panelConfig, panel: true},
		{config: "layout = \"single\"\n", panel: false},
	} {
		s.editConfig(step.config)
		s.press("R")
		s.settle()
		// z, bound to nothing, clears the reload's confirmation, which would
		// otherwise break the column border.
		s.press("z")

		if got := s.header(); got != "/seed-a" {
			t.Errorf("after reloading %q the header is %q, want /seed-a", step.config, got)
		}
		if got := s.selected(); !strings.Contains(got, "seed-a.2 ") {
			t.Errorf("after reloading %q the row under the cursor is %q, want seed-a.2", step.config, got)
		}
		if got := s.statusLine(); strings.Contains(got, "Closed hidden") {
			t.Errorf("after reloading %q the status line is %q, want Closed still shown", step.config, got)
		}
		if !step.panel {
			if s.borderColumn() >= 0 {
				t.Errorf("after reloading %q the screen still shows a detail column:\n%s", step.config, s.screen())
			}
			continue
		}
		if _, detail := s.columns("right"); !strings.Contains(detail, "Payment providers") {
			t.Errorf("after reloading %q the detail column does not show seed-a.2:\n%s", step.config, s.screen())
		}
	}
}

func TestTheColumnBorderIsDrawnInTheBorderColour(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), panelConfig+"[colors]\nborder = "+pink+"\n")
	s.resize(160, 40)

	if got := s.drawnWith("│"); !strings.Contains(";"+got+";", ";"+pinkFg+";") {
		t.Errorf("the column border is drawn with %q, want %q", got, pinkFg)
	}
}

func TestThePanelLayoutFitsTheTerminal(t *testing.T) {
	t.Parallel()
	sizes := []struct{ width, height int }{{200, 50}, {60, 20}, {40, 12}, {24, 6}, {12, 3}}
	for _, position := range []string{"left", "right"} {
		for _, size := range sizes {
			t.Run(fmt.Sprintf("%s at %dx%d", position, size.width, size.height), func(t *testing.T) {
				t.Parallel()
				s := launchWithConfig(t, bdtest.SeededReplay(t), panelConfig+"detail_position = \""+position+"\"\n")
				s.resize(120, 30)
				s.press(atSeedA21)
				s.settle()

				s.resize(size.width, size.height)

				// screen fails the test when the screen overflows the terminal.
				if lines := strings.Split(s.screen(), "\n"); len(lines) != size.height {
					t.Errorf("the screen is %d lines tall, want it to fill the %d-row terminal:\n%s", len(lines), size.height, s.screen())
				}
			})
		}
	}
}

// detailLines returns the detail column's rows, the detail column being on
// the right.
func (s *session) detailLines() []string {
	s.t.Helper()
	_, detail := s.columns("right")
	return strings.Split(detail, "\n")
}

// atLongDetail launches lazybd in the panel layout, configured by extra as
// well, in a terminal too short for seed-d's detail, with the cursor resting
// on seed-d.
func atLongDetail(t *testing.T, extra string) *session {
	t.Helper()
	s := launchWithConfig(t, bdtest.SeededReplay(t), panelConfig+extra)
	s.resize(160, 20)
	s.press(atSeedD)
	s.settle()
	return s
}

func TestInThePanelLayoutDetailDownAndUpScrollTheDetailColumn(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		down   string
		up     string
	}{
		{name: "J and K by default", down: "J", up: "K"},
		{name: "rebound in [keys]", config: "[keys]\ndetail_down = [\"n\"]\ndetail_up = [\"N\"]\n", down: "n", up: "N"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := atLongDetail(t, tt.config)
			top := s.detailLines()
			listing, _ := s.columns("right")

			s.press(tt.down + tt.down)

			if got := s.detailLines(); got[0] != top[2] {
				t.Errorf("after %s%s the detail column starts with %q, want its third line %q:\n%s", tt.down, tt.down, got[0], top[2], s.screen())
			}
			if got, _ := s.columns("right"); got != listing {
				t.Errorf("after %s%s the listing column is\n%s\nwant it unchanged:\n%s", tt.down, tt.down, got, listing)
			}

			s.press(tt.up)

			if got := s.detailLines(); got[0] != top[1] {
				t.Errorf("after %s the detail column starts with %q, want its second line %q:\n%s", tt.up, got[0], top[1], s.screen())
			}
			if got, _ := s.columns("right"); got != listing {
				t.Errorf("after %s the listing column is\n%s\nwant it unchanged:\n%s", tt.up, got, listing)
			}
		})
	}
}

func TestTheDetailColumnScrollsNoFurtherThanItsDetail(t *testing.T) {
	t.Parallel()
	s := atLongDetail(t, "")
	top := s.detailLines()

	s.press("K")
	if got := s.detailLines(); !slices.Equal(got, top) {
		t.Errorf("K at the top moved the detail column to\n%s\nwant it unchanged", strings.Join(got, "\n"))
	}

	s.press(strings.Repeat("J", 200))
	bottom := s.detailLines()
	if strings.TrimSpace(bottom[len(bottom)-1]) == "" {
		t.Errorf("scrolled to the end the detail column leaves blank rows below its last line:\n%s", s.screen())
	}
	s.press("J")
	if got := s.detailLines(); !slices.Equal(got, bottom) {
		t.Errorf("J at the end moved the detail column to\n%s\nwant it unchanged", strings.Join(got, "\n"))
	}
}

func TestMovingTheCursorToAnotherIssueShowsItsDetailFromTheTop(t *testing.T) {
	t.Parallel()
	s := atLongDetail(t, "")
	top := s.detailLines()
	s.press("JJJ")

	// To seed-c and back to seed-d.
	s.press("kj")

	if got := s.detailLines(); !slices.Equal(got, top) {
		t.Errorf("back on seed-d the detail column shows\n%s\nwant it from the top:\n%s", strings.Join(got, "\n"), strings.Join(top, "\n"))
	}
}

func TestDetailDownAndUpDoNothingInTheSingleLayout(t *testing.T) {
	t.Parallel()
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(160, 20)
	s.press(atSeedD)
	before := s.screen()

	s.press("JJK")

	if got := s.screen(); got != before {
		t.Errorf("after JJK the single layout shows\n%s\nwant it unchanged:\n%s", got, before)
	}
}

func TestOnTheDetailPageJAndKStillScrollInThePanelLayout(t *testing.T) {
	t.Parallel()
	s := atLongDetail(t, "")
	s.pressKey(enter)
	top := s.body()

	s.press("jj")
	if got := s.body(); got[0] != top[2] {
		t.Errorf("after jj the detail page starts with %q, want its third line %q:\n%s", got[0], top[2], s.screen())
	}
	s.press("k")
	if got := s.body(); got[0] != top[1] {
		t.Errorf("after k the detail page starts with %q, want its second line %q:\n%s", got[0], top[1], s.screen())
	}
}

func TestTheGutterIsOnTheBorderSideOfTheDetailColumn(t *testing.T) {
	t.Parallel()
	for _, position := range []string{"left", "right"} {
		t.Run(position, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), panelConfig+"detail_position = \""+position+"\"\n")
			s.resize(100, 20)
			border := s.borderColumn()
			if border < 0 {
				t.Fatalf("the screen shows no column border:\n%s", s.screen())
			}
			// The gutter is the detail column's column beside the border, so
			// that its text starts one column off the border, and at the
			// screen's edge on the other side.
			gutter, start := border+1, 1
			if position == "left" {
				gutter, start = border-1, 0
			}
			title := -1
			for _, l := range s.body() {
				rs := []rune(l)
				if rs[gutter] != ' ' {
					t.Errorf("the column beside the border holds %q, want the blank gutter:\n%s", rs[gutter], s.screen())
					break
				}
				detail := string(rs[border+1:])
				if position == "left" {
					detail = string(rs[:border])
				}
				if i := strings.Index(detail, "Checkout redesign"); i >= 0 && title < 0 {
					title = i
				}
			}
			if title != start {
				t.Errorf("the detail's title starts %d columns into the detail column, want %d:\n%s", title, start, s.screen())
			}
		})
	}
}

// halfPageDetailKeys binds the detail column's half-page actions to ctrl+d
// and ctrl+u, as a user who wants those keys to scroll the detail would.
const halfPageDetailKeys = "[keys]\ndetail_half_page_down = [\"ctrl+d\"]\ndetail_half_page_up = [\"ctrl+u\"]\n"

func TestDetailHalfPageDownAndUpScrollTheDetailColumnHalfAPage(t *testing.T) {
	t.Parallel()
	s := atLongDetail(t, halfPageDetailKeys)
	top := s.detailLines()
	half := len(top) / 2
	listing, _ := s.columns("right")

	s.pressKey(ctrl('d'))

	if got := s.detailLines(); got[0] != top[half] {
		t.Errorf("after ctrl+d the detail column starts with %q, want line %d %q:\n%s", got[0], half, top[half], s.screen())
	}
	if got, _ := s.columns("right"); got != listing {
		t.Errorf("after ctrl+d the listing column is\n%s\nwant it unchanged:\n%s", got, listing)
	}

	s.pressKey(ctrl('u'))

	if got := s.detailLines(); !slices.Equal(got, top) {
		t.Errorf("after ctrl+u the detail column shows\n%s\nwant it back at the top:\n%s", strings.Join(got, "\n"), strings.Join(top, "\n"))
	}
}

func TestDetailHalfPageDownScrollsTheDetailPageHalfAPage(t *testing.T) {
	t.Parallel()
	s := atLongDetail(t, halfPageDetailKeys)
	s.pressKey(enter)
	top := s.body()
	half := len(top) / 2

	s.pressKey(ctrl('d'))
	if got := s.body(); got[0] != top[half] {
		t.Errorf("after ctrl+d the detail page starts with %q, want line %d %q:\n%s", got[0], half, top[half], s.screen())
	}
	s.pressKey(ctrl('u'))
	if got := s.body(); !slices.Equal(got, top) {
		t.Errorf("after ctrl+u the detail page shows\n%s\nwant it back at the top", strings.Join(got, "\n"))
	}
}

func TestBindingCtrlDAndCtrlUToTheDetailHalfPageActionsWarnsNothing(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), halfPageDetailKeys)
	s.resize(120, 50)

	s.press("?")

	screen := s.screen()
	if strings.Contains(screen, "config.toml") {
		t.Errorf("help lists a warning for the half-page detail bindings:\n%s", screen)
	}
	for _, want := range []string{"ctrl-d  scroll the detail beside the listing down half a page", "ctrl-u  scroll the detail beside the listing up half a page"} {
		if !strings.Contains(screen, want) {
			t.Errorf("help does not show %q:\n%s", want, screen)
		}
	}
}
