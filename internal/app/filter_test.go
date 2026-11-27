package app_test

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// pressTyping sends each key in keys as press does, except that "\r" stands
// for Enter.
func (s *session) pressTyping(keys string) {
	for _, r := range keys {
		if r == '\r' {
			s.pressKey(enter)
		} else {
			s.press(string(r))
		}
	}
}

func TestCTogglesClosedIssuesOnAndOff(t *testing.T) {
	tests := []struct {
		name string
		keys string
		want []string
	}{
		// seed-b and both its Children are Closed, so the Epic is listed only
		// while Closed Issues are shown, and is Drillable then.
		{name: "the top level shows the all-Closed Epic", keys: "c", want: []string{"seed-a ›", "seed-b ›", "(no epic) ›"}},
		{name: "a listing shows its Closed Children", keys: "cl", want: []string{"seed-a.1", "seed-a.2 ›", "seed-a.3", "seed-a.4 ›"}},
		{name: "the all-Closed Epic lists its Closed Children", keys: "cjl", want: []string{"seed-b.1", "seed-b.2"}},
		{name: "c again hides them", keys: "cc", want: []string{"seed-a ›", "(no epic) ›"}},
		{name: "c again hides them in a listing", keys: "lcc", want: []string{"seed-a.1", "seed-a.2 ›", "seed-a.4 ›"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.press(tt.keys)

			if got := s.listed(); !slices.Equal(got, tt.want) {
				t.Errorf("after %q the listing is %q, want %q\nscreen:\n%s", tt.keys, got, tt.want, s.screen())
			}
		})
	}
}

func TestTheStatusLineShowsWhetherClosedIssuesAreHidden(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 20)

	s.press("c")

	if got := s.statusLine(); strings.Contains(got, "Closed hidden") {
		t.Errorf("with Closed Issues shown the status line is %q, want it not to say %q", got, "Closed hidden")
	}
	s.press("c")
	if got := s.statusLine(); !strings.Contains(got, "Closed hidden") {
		t.Errorf("with Closed Issues hidden again the status line is %q, want it to say %q", got, "Closed hidden")
	}
}

func TestTogglingClosedKeepsTheCursorOnTheSameIssue(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-b is listed between seed-a and (no epic) once Closed Issues show.
	s.press("jc")

	if line := s.selected(); !strings.Contains(line, "(no epic)") {
		t.Errorf("after showing Closed Issues the row under the cursor is %q, want (no epic)\nscreen:\n%s", line, s.screen())
	}
}

func TestClosedIsDecidedByStatusCategoryNotName(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	// seed-b.2's status is the custom "shipped", whose category is done, so
	// it counts as Closed: seed-b is hidden, and its progress is 2/2.
	if line := s.bodyLine("Onboarding tour"); line != "" {
		t.Errorf("seed-b is listed while Closed Issues are hidden: %q\nscreen:\n%s", line, s.screen())
	}
	s.press("c")
	if line := s.bodyLine("Onboarding tour"); !strings.Contains(line, "2/2") {
		t.Errorf("seed-b's row is %q, want its progress 2/2\nscreen:\n%s", line, s.screen())
	}
}

func TestSlashNarrowsTheListingByIdAndTitleAsIType(t *testing.T) {
	tests := []struct {
		name string
		keys string
		want []string
	}{
		{name: "nothing typed yet", keys: "/", want: []string{"seed-a ›", "(no epic) ›"}},
		// Only seed-c's "screens" and seed-d's "screenshots" contain "scr".
		{name: "a title matches as it is typed", keys: "/scr", want: []string{"(no epic) ›"}},
		{name: "an id matches, ignoring case", keys: "/SEED-C", want: []string{"(no epic) ›"}},
		// seed-a.2.1 "Add card provider" matches, so its ancestors stay.
		{name: "an ancestor of a match stays", keys: "/card", want: []string{"seed-a ›"}},
		{name: "drilling in leads to the match", keys: "/card\rl", want: []string{"seed-a.2 ›"}},
		{name: "drilling in again reaches it", keys: "/card\rll", want: []string{"seed-a.2.1"}},
		{name: "it narrows a drilled-into listing", keys: "jl/scr", want: []string{"seed-c", "seed-d"}},
		{name: "only one of them matches", keys: "jl/narrow", want: []string{"seed-c"}},
		{name: "it combines with showing Closed", keys: "c/tour", want: []string{"seed-b ›"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))

			s.pressTyping(tt.keys)

			if got := s.listed(); !slices.Equal(got, tt.want) {
				t.Errorf("after %q the listing is %q, want %q\nscreen:\n%s", tt.keys, got, tt.want, s.screen())
			}
		})
	}
}

func TestBackspaceDeletesTheLastCharacterOfTheTextFilter(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))

	s.press("/scrx")
	for range 4 {
		s.pressKey(tea.KeyPressMsg{Code: tea.KeyBackspace})
	}

	if got, want := s.listed(), []string{"seed-a ›", "(no epic) ›"}; !slices.Equal(got, want) {
		t.Errorf("after typing /scrx and deleting it the listing is %q, want %q\nscreen:\n%s", got, want, s.screen())
	}
}

func TestKeysTypedIntoTheTextFilterDoNotActOnTheListing(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 20)

	// q would quit, l drill in, c show Closed and j move the cursor.
	s.press("/qlcj")

	if s.quit {
		t.Fatal("q typed into the text filter quit lazybd")
	}
	if got := s.header(); got != "/" {
		t.Errorf("header = %q, want the top level %q", got, "/")
	}
	if got := s.statusLine(); !strings.Contains(got, "/qlcj") {
		t.Errorf("status line is %q, want it to show the text typed, /qlcj", got)
	}
}

func TestEscClosesTheTextFilterAndRestoresTheListing(t *testing.T) {
	tests := []struct {
		name string
		keys string
	}{
		{name: "while typing", keys: "/card"},
		{name: "after Enter", keys: "/card\r"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(100, 20)

			s.pressTyping(tt.keys)
			s.pressKey(esc)

			if got, want := s.listed(), []string{"seed-a ›", "(no epic) ›"}; !slices.Equal(got, want) {
				t.Errorf("after %q then Esc the listing is %q, want %q\nscreen:\n%s", tt.keys, got, want, s.screen())
			}
			if got := s.statusLine(); strings.Contains(got, "card") {
				t.Errorf("after %q the status line is %q, want no text filter in it", tt.keys, got)
			}
			// The listing takes keys again.
			s.press("l")
			if got := s.header(); got != "/seed-a" {
				t.Errorf("after %q then l the header is %q, want /seed-a", tt.keys, got)
			}
		})
	}
}

func TestTheStatusLineShowsEachActiveFilter(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 20)

	s.pressTyping("/card\r")

	for _, want := range []string{"Closed hidden", "/card"} {
		if got := s.statusLine(); !strings.Contains(got, want) {
			t.Errorf("status line is %q, want it to contain %q", got, want)
		}
	}
}

func TestWhenNothingMatchesTheListingSaysSo(t *testing.T) {
	tests := []struct {
		name string
		keys string
	}{
		{name: "the text filter", keys: "/zzz"},
		{name: "hiding Closed Issues inside a Closed Epic", keys: "cjlc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(100, 20)

			s.press(tt.keys)

			if s.bodyLine("no issues match") == "" {
				t.Errorf("after %q the listing does not say %q\nscreen:\n%s", tt.keys, "no issues match", s.screen())
			}
		})
	}
}
