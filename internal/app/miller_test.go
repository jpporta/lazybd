package app_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// millerConfig is a config file choosing the miller layout.
const millerConfig = "layout = \"miller\"\n"

// drilledMarker is how the parent column marks the entry drilled into.
const drilledMarker = "▹"

// borderColumns returns the columns of the column borders, left to right:
// the columns of cells holding │ on every row of the screen's body.
func (s *session) borderColumns() []int {
	body := s.body()
	if len(body) == 0 {
		return nil
	}
	var cols []int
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
			cols = append(cols, col)
		}
	}
	return cols
}

// millerColumns returns the parent column's, the listing column's and the
// detail column's rows, without trailing spaces. It fails the test when the
// screen does not show two column borders.
func (s *session) millerColumns() (parent, listing, detail []string) {
	s.t.Helper()
	cols := s.borderColumns()
	if len(cols) != 2 {
		s.t.Fatalf("the screen shows %d column borders, want 2:\n%s", len(cols), s.screen())
	}
	cut := func(rs []rune, from, to int) string {
		return strings.TrimRight(string(rs[from:to]), " ")
	}
	for _, l := range s.body() {
		rs := []rune(l)
		parent = append(parent, cut(rs, 0, cols[0]))
		listing = append(listing, cut(rs, cols[0]+1, cols[1]))
		detail = append(detail, cut(rs, cols[1]+1, len(rs)))
	}
	return parent, listing, detail
}

// rowIDs returns the ids on rows, as listed does: "(no epic)" for the
// No-epic Issues entry, and each followed by " ▹" when it is marked as the
// entry drilled into.
func rowIDs(rows []string) []string {
	var out []string
	for _, l := range rows {
		id := issueID.FindString(l)
		if strings.Contains(l, "(no epic)") {
			id = "(no epic)"
		}
		if id == "" {
			continue
		}
		if strings.Contains(l, drilledMarker) {
			id += " " + drilledMarker
		}
		out = append(out, id)
	}
	return out
}

func TestTheMillerLayoutShowsTheLevelAboveTheListingAndTheDetail(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		keys string
		// parent is the parent column's rows, the entry drilled into marked.
		parent []string
		// listing is the listing column's rows; selected the row under its
		// cursor.
		listing  []string
		selected string
		// title is the title the detail column shows.
		title string
	}{
		{
			name: "at the top level", keys: "",
			parent:  nil,
			listing: []string{"seed-a", "(no epic)"}, selected: "seed-a ",
			title: "Checkout redesign",
		},
		{
			name: "inside an Epic", keys: "l",
			parent:  []string{"seed-a ▹", "(no epic)"},
			listing: []string{"seed-a.1", "seed-a.2", "seed-a.4"}, selected: "seed-a.1 ",
			title: "Collapse address and payment steps",
		},
		{
			name: "two levels down", keys: "ljl",
			parent:  []string{"seed-a.1", "seed-a.2 ▹", "seed-a.4"},
			listing: []string{"seed-a.2.1", "seed-a.2.2"}, selected: "seed-a.2.1 ",
			title: "Add card provider",
		},
		{
			name: "back up a level", keys: "ljlh",
			parent:  []string{"seed-a ▹", "(no epic)"},
			listing: []string{"seed-a.1", "seed-a.2", "seed-a.4"}, selected: "seed-a.2 ",
			title: "Payment providers",
		},
		{
			name: "inside the no-epic entry", keys: "jl",
			parent:  []string{"seed-a", "(no epic) ▹"},
			listing: []string{"seed-c", "seed-d"}, selected: "seed-c ",
			title: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), millerConfig)
			s.resize(160, 40)

			s.press(tt.keys)
			s.settle()

			parent, listing, detail := s.millerColumns()
			if got := rowIDs(parent); !slices.Equal(got, tt.parent) {
				t.Errorf("the parent column lists %q, want %q:\n%s", got, tt.parent, s.screen())
			}
			if got := rowIDs(listing); !slices.Equal(got, tt.listing) {
				t.Errorf("the listing column lists %q, want %q:\n%s", got, tt.listing, s.screen())
			}
			for _, l := range parent {
				if strings.Contains(l, selectionMarker) {
					t.Errorf("the parent column shows a cursor on %q:\n%s", l, s.screen())
				}
			}
			if got := s.selected(); !strings.Contains(got, tt.selected) {
				t.Errorf("the row under the cursor is %q, want %q", got, tt.selected)
			}
			if tt.title != "" && !strings.Contains(strings.Join(detail, "\n"), tt.title) {
				t.Errorf("the detail column does not show %q:\n%s", tt.title, s.screen())
			}
		})
	}
}

func TestTheParentColumnHonoursTheListingsFilters(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), millerConfig)
	s.resize(160, 40)
	s.press("l")

	if parent, _, _ := s.millerColumns(); slices.Contains(rowIDs(parent), "seed-b") {
		t.Errorf("with Closed hidden the parent column lists seed-b:\n%s", s.screen())
	}
	s.press("c")
	if parent, _, _ := s.millerColumns(); !slices.Contains(rowIDs(parent), "seed-b") {
		t.Errorf("with Closed shown the parent column does not list seed-b:\n%s", s.screen())
	}
}

func TestTheParentColumnIsNarrowerThanTheListing(t *testing.T) {
	t.Parallel()
	// 100 is the narrowest terminal the miller layout is shown in.
	for _, width := range []int{160, 120, 100} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), millerConfig)
			s.resize(width, 30)
			s.press("l")

			cols := s.borderColumns()
			if len(cols) != 2 {
				t.Fatalf("the screen shows %d column borders, want 2:\n%s", len(cols), s.screen())
			}
			if parent, listing := cols[0], cols[1]-cols[0]-1; parent >= listing {
				t.Errorf("at %d columns the parent column is %d wide and the listing %d, want the parent narrower", width, parent, listing)
			}
		})
	}
}

func TestTheMillerDetailColumnFollowsTheCursorAsThePanelsDoes(t *testing.T) {
	t.Parallel()
	replay := bdtest.SeededReplay(t)
	s := launchWithConfig(t, replay, millerConfig)
	s.resize(160, 40)
	s.press("l")
	s.settle()

	// From seed-a.1 to seed-a.2, seed-a.4, back to seed-a.2 and on to
	// seed-a.4, all at once.
	s.press("jjkj")
	if _, _, detail := s.millerColumns(); strings.TrimSpace(strings.Join(detail, "\n")) != "loading…" {
		t.Errorf("before the detail loads the detail column shows\n%s\nwant only a loading line", strings.Join(detail, "\n"))
	}
	s.settle()

	if _, _, detail := s.millerColumns(); !strings.Contains(strings.Join(detail, "\n"), "Audit checkout copy") {
		t.Errorf("once the cursor settles on seed-a.4 the detail column does not show it:\n%s", s.screen())
	}
	if got := detailLoads(replay, "seed-a.2"); got != 0 {
		t.Errorf("seed-a.2, passed over, had its detail loaded %d times, want none", got)
	}
	if got := detailLoads(replay, "seed-a.4"); got != 1 {
		t.Errorf("seed-a.4, where the cursor settled, had its detail loaded %d times, want 1", got)
	}

	// Back on seed-a.1, seen before: its detail shows at once, from the
	// cache.
	s.press("kk")
	if _, _, detail := s.millerColumns(); !strings.Contains(strings.Join(detail, "\n"), "Collapse address and payment steps") {
		t.Errorf("back on seed-a.1 the detail column does not show it at once:\n%s", s.screen())
	}
	if got := detailLoads(replay, "seed-a.1"); got != 1 {
		t.Errorf("back on seed-a.1 its detail has been loaded %d times, want only the first time", got)
	}
}

func TestInTheMillerLayoutKeysActOnTheListingsIssue(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), millerConfig)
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
	if cols := s.borderColumns(); len(cols) != 0 {
		t.Errorf("the full detail page shows column borders:\n%s", s.screen())
	}

	s.press("-")
	_, listing, _ := s.millerColumns()
	if got := rowIDs(listing); !slices.Equal(got, []string{"seed-a.2.1", "seed-a.2.2"}) {
		t.Errorf("back from the detail page the listing column lists %q, want seed-a.2's Children:\n%s", got, s.screen())
	}
	if got := s.selected(); !strings.Contains(got, "seed-a.2.1 ") {
		t.Errorf("back from the detail page the row under the cursor is %q, want seed-a.2.1", got)
	}
}

func TestInTheMillerLayoutOverlaysAndTheStatusLineSpanTheWholeScreen(t *testing.T) {
	t.Parallel()
	// Help, the status filter menu, the status setter, the priority prompt
	// and the Assignee picker.
	for _, keys := range []string{"?", "f", "t", "p", "A"} {
		t.Run(keys, func(t *testing.T) {
			t.Parallel()
			single := launch(t, bdtest.SeededReplay(t))
			single.resize(120, 40)
			miller := launchWithConfig(t, bdtest.SeededReplay(t), millerConfig)
			miller.resize(120, 40)

			if got, want := miller.statusLine(), single.statusLine(); got != want {
				t.Errorf("the miller layout's status line is %q, want the single layout's %q", got, want)
			}
			single.press(keys)
			miller.press(keys)

			if got, want := miller.screen(), single.screen(); got != want {
				t.Errorf("after %q the miller layout shows\n%s\nwant what the single layout shows:\n%s", keys, got, want)
			}
		})
	}
}

func TestRSwitchesToAndFromMillerKeepingWhereTheUserIs(t *testing.T) {
	t.Parallel()
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(160, 40)
	// Closed shown, drilled into seed-a, the cursor on seed-a.2.
	s.press("clj")

	for _, step := range []struct {
		config string
		// borders is how many column borders the layout shows.
		borders int
	}{
		{config: millerConfig, borders: 2},
		{config: panelConfig, borders: 1},
		{config: millerConfig, borders: 2},
		{config: "layout = \"single\"\n", borders: 0},
	} {
		s.editConfig(step.config)
		s.press("R")
		s.settle()
		// z, bound to nothing, clears the reload's confirmation, which would
		// otherwise break the column borders.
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
		if got := len(s.borderColumns()); got != step.borders {
			t.Errorf("after reloading %q the screen shows %d column borders, want %d:\n%s", step.config, got, step.borders, s.screen())
			continue
		}
		if step.borders != 2 {
			continue
		}
		parent, _, detail := s.millerColumns()
		if got := rowIDs(parent); !slices.Contains(got, "seed-a "+drilledMarker) {
			t.Errorf("after reloading %q the parent column lists %q, want seed-a marked", step.config, got)
		}
		if !strings.Contains(strings.Join(detail, "\n"), "Payment providers") {
			t.Errorf("after reloading %q the detail column does not show seed-a.2:\n%s", step.config, s.screen())
		}
	}
}

func TestTheMillerColumnBordersAreDrawnInTheBorderColour(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), millerConfig+"[colors]\nborder = "+pink+"\n")
	s.resize(160, 40)
	s.press("l")

	// The row of seed-a.1, beside seed-a's row in the parent column.
	l := s.rawLine("seed-a.1")
	parts := strings.Split(l, "│")
	if len(parts) != 3 {
		t.Fatalf("the row of seed-a.1 draws %d borders, want 2: %q", len(parts)-1, l)
	}
	for _, before := range parts[:2] {
		matches := sgr.FindAllStringSubmatch(before, -1)
		if len(matches) == 0 || !strings.Contains(";"+matches[len(matches)-1][1]+";", ";"+pinkFg+";") {
			t.Errorf("a column border is not drawn with %q: %q", pinkFg, l)
		}
	}
}

func TestTheMillerLayoutFitsTheTerminal(t *testing.T) {
	t.Parallel()
	sizes := []struct{ width, height int }{{200, 50}, {60, 20}, {40, 12}, {24, 6}, {12, 3}, {3, 3}}
	for _, keys := range []string{"", "l", atSeedA21} {
		for _, size := range sizes {
			t.Run(fmt.Sprintf("%q at %dx%d", keys, size.width, size.height), func(t *testing.T) {
				t.Parallel()
				s := launchWithConfig(t, bdtest.SeededReplay(t), millerConfig)
				s.resize(120, 30)
				s.press(keys)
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

func TestInTheMillerLayoutDetailDownAndUpScrollTheDetailColumn(t *testing.T) {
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
			s := launchWithConfig(t, bdtest.SeededReplay(t), millerConfig+tt.config)
			// Too short for seed-d's detail.
			s.resize(160, 20)
			s.press(atSeedD)
			s.settle()
			parent, listing, top := s.millerColumns()

			s.press(tt.down + tt.down)

			gotParent, gotListing, detail := s.millerColumns()
			if detail[0] != top[2] {
				t.Errorf("after %s%s the detail column starts with %q, want its third line %q:\n%s", tt.down, tt.down, detail[0], top[2], s.screen())
			}
			if !slices.Equal(gotParent, parent) || !slices.Equal(gotListing, listing) {
				t.Errorf("after %s%s the parent and listing columns changed:\n%s", tt.down, tt.down, s.screen())
			}

			s.press(tt.up)

			gotParent, gotListing, detail = s.millerColumns()
			if detail[0] != top[1] {
				t.Errorf("after %s the detail column starts with %q, want its second line %q:\n%s", tt.up, detail[0], top[1], s.screen())
			}
			if !slices.Equal(gotParent, parent) || !slices.Equal(gotListing, listing) {
				t.Errorf("after %s the parent and listing columns changed:\n%s", tt.up, s.screen())
			}
		})
	}
}
