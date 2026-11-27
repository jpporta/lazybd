package app_test

import (
	"strings"
	"testing"
	"time"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// launchedAt is the time the test clock reads: every snapshot a test loads
// is loaded at this time.
var launchedAt = time.Date(2026, 11, 27, 14, 5, 9, 0, time.UTC)

// statusLine returns the screen's last line: the status line.
func (s *session) statusLine() string {
	lines := strings.Split(strings.TrimRight(s.screen(), "\n"), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func TestTheStatusLineShowsTheRepositoryAndWhenTheSnapshotWasLoaded(t *testing.T) {
	views := []struct {
		name string
		open func(s *session)
	}{
		{name: "a listing", open: func(s *session) { s.press("l") }},
		{name: "a detail page", open: func(s *session) { s.open(atSeedD) }},
	}
	for _, v := range views {
		t.Run(v.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(100, 20)
			v.open(s)

			// The seeded database's repository is the directory named seed.
			for _, want := range []string{"seed", "loaded 14:05:09"} {
				if got := s.statusLine(); !strings.Contains(got, want) {
					t.Errorf("status line is %q, want it to contain %q\nscreen:\n%s", got, want, s.screen())
				}
			}
		})
	}
}

func TestAtANarrowWidthTheStatusLineKeepsTheWholeLoadTime(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(30, 10)

	if got := s.statusLine(); !strings.Contains(got, "14:05:09") {
		t.Errorf("status line at 30 columns is %q, want it to keep the load time 14:05:09 whole", got)
	}
}

func TestTheStatusLineSitsOnTheTerminalsLastRow(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 20)

	lines := strings.Split(s.screen(), "\n")
	if len(lines) != 20 || !strings.Contains(lines[19], "loaded") {
		t.Errorf("want the status line on row 20 of 20; the screen is %d lines:\n%s", len(lines), s.screen())
	}
}

func TestTheStatusLineShowsTheActiveFiltersClosedHiddenByDefault(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 20)

	if got := s.statusLine(); !strings.Contains(got, "Closed hidden") {
		t.Errorf("status line is %q, want it to show the default filter %q", got, "Closed hidden")
	}
}

func TestBeforeTheFirstSnapshotLoadsTheStatusLineSaysItIsLoading(t *testing.T) {
	s, _ := start(t, bdtest.SeededReplay(t))
	s.resize(100, 20)

	if got := s.statusLine(); !strings.Contains(got, "loading") {
		t.Errorf("status line before the first load is %q, want it to say loading", got)
	}
}
