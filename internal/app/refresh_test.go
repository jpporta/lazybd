package app_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/app"
	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// defaultRefresh is how often lazybd refreshes with no config file.
const defaultRefresh = 3 * time.Second

// tick moves the clock on by the default refresh interval and sends the
// refresh timer's tick, as the timer does every few seconds.
func (s *session) tick() {
	s.tickAt(s.clock.Add(defaultRefresh))
}

// tickAt sets the clock to at and sends the refresh timer's tick.
func (s *session) tickAt(at time.Time) {
	s.clock = at
	s.run(func() tea.Msg { return app.Tick{} })
}

// waitUntil moves the clock on to at, firing each refresh timer the
// application has set as the clock reaches it, as the real timers do.
func (s *session) waitUntil(at time.Time) {
	for {
		next := -1
		for i, due := range s.timers {
			if !due.After(at) && (next < 0 || due.Before(s.timers[next])) {
				next = i
			}
		}
		if next < 0 {
			break
		}
		s.clock = s.timers[next]
		s.timers = slices.Delete(s.timers, next, next+1)
		s.run(func() tea.Msg { return app.Tick{} })
	}
	s.clock = at
}

// agent changes the seeded database in dir through the real bd, as an agent
// working alongside lazybd does.
func agent(t *testing.T, dir string, args ...string) {
	t.Helper()
	res, err := bdtest.IsolatedExec(dir).Run(context.Background(), args...)
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("bd %s: %v %s", strings.Join(args, " "), err, res.Stderr)
	}
}

func TestATickReloadsTheSnapshotAndShowsTheChangedData(t *testing.T) {
	t.Parallel()
	dir := bdtest.Seed(t)
	s := launch(t, bdtest.IsolatedExec(dir))
	s.press("l")

	agent(t, dir, "update", "seed-a.1", "--title", "Merge address and payment")
	s.tick()

	if line := s.bodyLine("seed-a.1 "); !strings.Contains(line, "Merge address and payment") {
		t.Errorf("after a tick the row of seed-a.1 is %q, want its new title\nscreen:\n%s", line, s.screen())
	}
}

// snapshotLoads counts the snapshot loads issued through replay: its
// unlimited list calls.
func snapshotLoads(replay *bdtest.Replay) int {
	n := 0
	for _, call := range replay.Calls() {
		if len(call) > 0 && call[0] == "list" {
			n++
		}
	}
	return n
}

func TestRReloadsTheSnapshotImmediately(t *testing.T) {
	replay := bdtest.SeededReplay(t)
	s := launch(t, replay)

	s.press("r")

	if got := snapshotLoads(replay); got != 2 {
		t.Errorf("after launch and r the snapshot was loaded %d times, want 2", got)
	}
}

func TestAReloadKeepsTheSelectionOnTheSameIssue(t *testing.T) {
	t.Parallel()
	// /seed-a lists seed-a.1, seed-a.2 and seed-a.4; seed-a.3 is Closed and
	// hidden.
	tests := []struct {
		name   string
		keys   string
		change []string
		// after is pressed after the reload.
		after string
		want  string
	}{
		{name: "when a row is added above it", keys: "lG", change: []string{"reopen", "seed-a.3"}, want: "seed-a.4"},
		{name: "when a row is removed above it", keys: "lj", change: []string{"close", "seed-a.1"}, want: "seed-a.2"},
		{name: "moving to a neighbour when it is no longer listed", keys: "l", change: []string{"close", "seed-a.1"}, want: "seed-a.2"},
		{name: "in a listing above, found on going back up", keys: "lGl", change: []string{"reopen", "seed-a.3"}, after: "h", want: "seed-a.4"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := bdtest.Seed(t)
			s := launch(t, bdtest.IsolatedExec(dir))
			s.press(tt.keys)

			agent(t, dir, tt.change...)
			s.tick()
			s.press(tt.after)

			if got := issueID.FindString(s.selected()); got != tt.want {
				t.Errorf("after bd %s and a reload the selection is on %q, want %s\nscreen:\n%s", strings.Join(tt.change, " "), got, tt.want, s.screen())
			}
		})
	}
}

func TestAReloadLeavesTheViewAsItIs(t *testing.T) {
	views := []struct {
		name string
		open func(s *session)
	}{
		{name: "a nested listing", open: func(s *session) { s.press(atSeedA22) }},
		{name: "a scrolled detail page", open: func(s *session) { s.open(atSeedA21); s.press("jj") }},
	}
	for _, v := range views {
		t.Run(v.name, func(t *testing.T) {
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(80, 12)
			v.open(s)
			before := s.screen()

			s.tick()

			// Only the load time moves on, to the tick's.
			want := strings.Replace(before, "loaded 14:05:09", "loaded 14:05:12", 1)
			if got := s.screen(); got != want {
				t.Errorf("after a reload the screen is:\n%s\nwant it unchanged but for the load time:\n%s", got, want)
			}
		})
	}
}

func TestAReloadKeepsTheActiveFilters(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 12)
	// Closed shown and the text filter "tour" leave only the all-Closed seed-b.
	s.pressTyping("c/tour\r")

	s.tick()

	if got, want := s.listed(), []string{"seed-b ›"}; !slices.Equal(got, want) {
		t.Errorf("after a reload the listing is %q, want %q\nscreen:\n%s", got, want, s.screen())
	}
	if got := s.statusLine(); !strings.Contains(got, "/tour") || strings.Contains(got, "Closed hidden") {
		t.Errorf("after a reload the status line is %q, want the filters /tour and Closed shown", got)
	}
}

// rKey is the r key, for pressHeld to hold a reload's result back.
var rKey = tea.KeyPressMsg{Code: 'r', Text: "r"}

func TestKeysAreHandledWhileAReloadIsInFlight(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.press("l")

	reload := s.pressHeld(rKey)
	s.press("j")
	if got := issueID.FindString(s.selected()); got != "seed-a.2" {
		t.Fatalf("while a reload is in flight j moved the selection to %q, want seed-a.2\nscreen:\n%s", got, s.screen())
	}
	s.run(reload)

	if got := issueID.FindString(s.selected()); got != "seed-a.2" {
		t.Errorf("after the reload the selection is on %q, want seed-a.2\nscreen:\n%s", got, s.screen())
	}
}

// flaky is a runner whose snapshot loads fail while failing is set, as bd's
// do when its database is briefly unavailable. It sends every other command
// to Runner.
type flaky struct {
	bd.Runner
	failing *bool
}

func (r flaky) Run(ctx context.Context, args ...string) (bd.Result, error) {
	if *r.failing && len(args) > 0 && args[0] == "list" {
		return bd.Result{Stderr: []byte("Error: database is locked"), ExitCode: 1}, nil
	}
	return r.Runner.Run(ctx, args...)
}

// staleMarker is how the status line marks a snapshot that failed to reload.
const staleMarker = "stale"

func TestAFailedReloadKeepsTheLastSnapshotAndMarksItStale(t *testing.T) {
	failing := false
	s := launch(t, flaky{Runner: bdtest.SeededReplay(t), failing: &failing})
	s.resize(100, 12)
	s.press("l")

	failing = true
	s.tickAt(launchedAt.Add(time.Minute))

	if got := s.listed(); !slices.Equal(got, []string{"seed-a.1", "seed-a.2 ›", "seed-a.4 ›"}) {
		t.Errorf("after a failed reload the listing is %q, want the last one kept\nscreen:\n%s", got, s.screen())
	}
	if got := s.statusLine(); !strings.Contains(got, staleMarker) || !strings.Contains(got, "loaded 14:05:09") {
		t.Errorf("after a failed reload the status line is %q, want it marked %s and to keep the last load time", got, staleMarker)
	}

	failing = false
	s.tick()

	if got := s.statusLine(); strings.Contains(got, staleMarker) {
		t.Errorf("after the next reload succeeded the status line is %q, want no %s marker", got, staleMarker)
	}
}

func TestAReloadResultArrivingAfterANewerRequestIsDiscarded(t *testing.T) {
	failing := false
	s := launch(t, flaky{Runner: bdtest.SeededReplay(t), failing: &failing})
	s.resize(100, 12)

	older := s.pressHeld(rKey)
	newer := s.pressHeld(rKey)
	s.run(newer)
	// The older request's load fails, so its result, if shown, would mark
	// the snapshot stale.
	failing = true
	s.run(older)

	if got := s.statusLine(); strings.Contains(got, staleMarker) || len(s.listed()) == 0 {
		t.Errorf("the older reload's failure was shown: the status line is %q\nscreen:\n%s", got, s.screen())
	}
}

func TestEachSuccessfulReloadUpdatesTheLoadTime(t *testing.T) {
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(100, 12)

	s.tickAt(launchedAt.Add(time.Minute))

	if got := s.statusLine(); !strings.Contains(got, "loaded 14:06:09") {
		t.Errorf("after a reload a minute later the status line is %q, want it to say loaded 14:06:09", got)
	}
}

func TestATickWhileAReloadIsInFlightLetsThatReloadFinish(t *testing.T) {
	failing := false
	replay := bdtest.SeededReplay(t)
	s := launch(t, flaky{Runner: replay, failing: &failing})
	s.resize(100, 12)

	// A reload slower than the timer: it is still in flight at the next
	// tick.
	slow := s.pressHeld(rKey)
	s.tick()
	if got := snapshotLoads(replay); got != 1 {
		t.Errorf("a tick while a reload was in flight started another: %d snapshot loads, want only the one at launch", got)
	}
	// The slow reload fails, so its result, once shown, marks the snapshot
	// stale. flaky fails it without passing it to replay.
	failing = true
	s.run(slow)

	if got := s.statusLine(); !strings.Contains(got, staleMarker) {
		t.Errorf("the slow reload's result was not shown: the status line is %q, want it marked %s", got, staleMarker)
	}

	failing = false
	s.tick()
	if got := snapshotLoads(replay); got != 2 {
		t.Errorf("a tick after the slow reload finished left %d snapshot loads in all, want 2: one at launch and one for the tick", got)
	}
}
