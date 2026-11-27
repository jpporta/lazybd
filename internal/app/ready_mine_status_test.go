package app_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// In the seeded database bd ready lists seed-a, seed-a.2, seed-a.4.1 and
// seed-c: seed-a.1 and seed-a.2.1 are in progress, and seed-a.2.2 and seed-d
// are blocked.

// menuEntries returns the open status menu's entries in screen order, each
// as its last word: the status's name, or "status" for "any status". It
// skips the menu's border and title.
func (s *session) menuEntries() []string {
	s.t.Helper()
	var out []string
	lines := strings.Split(s.screen(), "\n")
	for _, l := range lines[min(2, len(lines)):] {
		words := strings.Fields(strings.Trim(strings.TrimSpace(l), "│"))
		if len(words) > 0 && !strings.HasPrefix(words[0], "╰") {
			out = append(out, words[len(words)-1])
		}
	}
	return out
}

func TestTheStatusMenusListBuiltInStatusesInLifecycleOrderThenCustomOnesByName(t *testing.T) {
	builtIn := []string{"open", "in_progress", "blocked", "deferred", "closed", "pinned", "hooked"}
	// The seeded custom statuses, which bd lists as configured: shipped,
	// then awaiting.
	custom := []string{"awaiting", "shipped"}
	tests := []struct {
		key  string
		want []string
	}{
		{key: "f", want: slices.Concat([]string{"status"}, builtIn, custom)},
		{key: "t", want: slices.Concat(builtIn, custom)},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(100, 20)

			s.press(tt.key)

			if got := s.menuEntries(); !slices.Equal(got, tt.want) {
				t.Errorf("%s lists\n%q\nwant\n%q\nscreen:\n%s", tt.key, got, tt.want, s.screen())
			}
		})
	}
}

func TestRShowsOnlyReadyIssuesWithTheirAncestors(t *testing.T) {
	tests := []struct {
		name string
		keys string
		want []string
	}{
		{name: "the top level", keys: "R", want: []string{"seed-a ›", "(no epic) ›"}},
		// seed-a.4 is Closed but stays as the ancestor of the Ready
		// seed-a.4.1; nothing beneath seed-a.2 is Ready.
		{name: "a Top-level Epic", keys: "Rl", want: []string{"seed-a.2", "seed-a.4 ›"}},
		{name: "(no epic)", keys: "Rjl", want: []string{"seed-c"}},
		{name: "R again shows them all", keys: "RRl", want: []string{"seed-a.1", "seed-a.2 ›", "seed-a.4 ›"}},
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

func TestTheReadySetComesFromBdReady(t *testing.T) {
	replay := bdtest.SeededReplay(t)
	s := launch(t, replay)

	s.press("R")

	ran := slices.ContainsFunc(replay.Calls(), func(call []string) bool {
		return strings.Join(call, " ") == "ready --json -n 0"
	})
	if !ran {
		t.Errorf("lazybd never ran bd ready --json -n 0; calls: %q", replay.Calls())
	}
}

// In the seeded database only seed-a.1 is assigned to Me (bdtest.MeName);
// seed-a.2.1 is assigned to an Agent and seed-c to another person.

func TestMShowsOnlyIssuesAssignedToMeWithTheirAncestors(t *testing.T) {
	tests := []struct {
		name string
		keys string
		want []string
	}{
		{name: "the top level", keys: "m", want: []string{"seed-a ›"}},
		{name: "a Top-level Epic", keys: "ml", want: []string{"seed-a.1"}},
		{name: "m again shows them all", keys: "mm", want: []string{"seed-a ›", "(no epic) ›"}},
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

func TestReadyAndMineTogetherShowOnlyReadyIssuesAssignedToMe(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 12)

	// Me's only Issue, seed-a.1, is in progress and so not Ready.
	s.press("Rm")

	if s.bodyLine("no issues match") == "" {
		t.Errorf("with R and m the listing does not say %q\nscreen:\n%s", "no issues match", s.screen())
	}
	// Either alone lists something again.
	s.press("R")
	if got, want := s.listed(), []string{"seed-a ›"}; !slices.Equal(got, want) {
		t.Errorf("with only m the listing is %q, want %q\nscreen:\n%s", got, want, s.screen())
	}
}

func TestTheStatusLineNamesReadyAndMine(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 12)

	s.press("Rm")

	for _, want := range []string{"Closed hidden", "Ready only", "assigned to Me"} {
		if got := s.statusLine(); !strings.Contains(got, want) {
			t.Errorf("with R and m the status line is %q, want it to contain %q", got, want)
		}
	}
	s.press("Rm")
	for _, unwanted := range []string{"Ready only", "assigned to Me"} {
		if got := s.statusLine(); strings.Contains(got, unwanted) {
			t.Errorf("with R and m off again the status line is %q, want no %q", got, unwanted)
		}
	}
}

// pickStatus opens the status menu with f, moves its cursor from the first
// entry down to the one containing name, and picks it with Enter. It does not
// rely on the order the menu lists statuses in.
func (s *session) pickStatus(name string) {
	s.t.Helper()
	s.press("fgg")
	for range 20 {
		if strings.Contains(s.selected(), name) {
			s.pressKey(enter)
			return
		}
		s.press("j")
	}
	s.t.Fatalf("the status menu has no entry %q\nscreen:\n%s", name, s.screen())
}

func TestFListsTheStatusesBeadsReportsForThisRepository(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 20)

	s.press("f")

	// The built-in statuses and the seeded custom status "shipped".
	for _, status := range []string{"open", "in_progress", "blocked", "deferred", "closed", "pinned", "hooked", "shipped"} {
		if s.bindingLine(status) == "" && s.line(" "+status) == "" {
			t.Errorf("the status menu does not list %q\nscreen:\n%s", status, s.screen())
		}
	}
}

func TestPickingAStatusShowsOnlyIssuesWithIt(t *testing.T) {
	tests := []struct {
		name   string
		status string
		keys   string
		want   []string
	}{
		{name: "the top level", status: "in_progress", want: []string{"seed-a ›"}},
		{name: "a Top-level Epic", status: "in_progress", keys: "l", want: []string{"seed-a.1", "seed-a.2 ›"}},
		{name: "an Epic inside it", status: "in_progress", keys: "ljl", want: []string{"seed-a.2.1"}},
		// The custom status is offered and filters like any other, once
		// Closed Issues are shown, as its category is done.
		{name: "a custom status", status: "shipped", keys: "cjl", want: []string{"seed-b.2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(100, 20)

			s.pickStatus(tt.status)
			s.press(tt.keys)

			if got := s.listed(); !slices.Equal(got, tt.want) {
				t.Errorf("with status %s, after %q the listing is %q, want %q\nscreen:\n%s", tt.status, tt.keys, got, tt.want, s.screen())
			}
			if got := s.statusLine(); !strings.Contains(got, "status "+tt.status) {
				t.Errorf("with status %s the status line is %q, want it to name the status", tt.status, got)
			}
		})
	}
}

func TestEscClosesTheStatusMenuLeavingTheFilterUnchanged(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 20)
	s.pickStatus("in_progress")
	s.press("l")
	before := s.screen()

	s.press("fj")
	s.pressKey(esc)

	if got := s.screen(); got != before {
		t.Errorf("after f, j and Esc the screen is:\n%s\nwant it unchanged:\n%s", got, before)
	}
}

func TestTheStatusMenuOffersAWayToClearTheStatusFilter(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 20)
	s.pickStatus("in_progress")

	s.pickStatus("any status")

	if got, want := s.listed(), []string{"seed-a ›", "(no epic) ›"}; !slices.Equal(got, want) {
		t.Errorf("after clearing the status filter the listing is %q, want %q\nscreen:\n%s", got, want, s.screen())
	}
	if got := s.statusLine(); strings.Contains(got, "status") {
		t.Errorf("after clearing the status filter the status line is %q, want no status in it", got)
	}
}

func TestReadyMineAndStatusFiltersPersistAcrossAReload(t *testing.T) {
	tests := []struct {
		name   string
		status string
		keys   string
		want   []string
		says   []string
	}{
		{name: "Ready", keys: "Rl", want: []string{"seed-a.2", "seed-a.4 ›"}, says: []string{"Ready only"}},
		{name: "a status and mine", status: "in_progress", keys: "ml", want: []string{"seed-a.1"}, says: []string{"status in_progress", "assigned to Me"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(100, 20)
			if tt.status != "" {
				s.pickStatus(tt.status)
			}
			s.press(tt.keys)

			s.tick()

			if got := s.listed(); !slices.Equal(got, tt.want) {
				t.Errorf("after a reload the listing is %q, want %q\nscreen:\n%s", got, tt.want, s.screen())
			}
			for _, want := range tt.says {
				if got := s.statusLine(); !strings.Contains(got, want) {
					t.Errorf("after a reload the status line is %q, want it to contain %q", got, want)
				}
			}
		})
	}
}

func TestMeIsWhomBdNamesAsTheActorOfANewIssue(t *testing.T) {
	t.Parallel()
	// Another identity in BEADS_ACTOR, which bd prefers to the seeded git
	// user.name.
	runner := bdtest.IsolatedExec(bdtest.Seed(t))
	runner.Env = append(runner.Env, "BEADS_ACTOR=Riley Reviewer")
	s := launch(t, runner)

	s.press("mjl")

	if got, want := s.listed(), []string{"seed-c"}; !slices.Equal(got, want) {
		t.Errorf("with BEADS_ACTOR=Riley Reviewer, m then (no epic) lists %q, want %q\nscreen:\n%s", got, want, s.screen())
	}
}
