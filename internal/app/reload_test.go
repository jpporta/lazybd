package app_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// editConfig replaces the config file's text with text, as the user does
// in an editor while lazybd runs. lazybd sees it only once reloaded.
func (s *session) editConfig(text string) {
	s.config = &text
}

func TestRReloadsTheConfigAndAppliesItsSettings(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		// check asserts on the session once the config has been reloaded.
		check func(t *testing.T, s *session)
	}{
		{
			name:   "keys",
			config: "[keys]\ndown = [\"n\"]\n",
			check: func(t *testing.T, s *session) {
				s.press("j")
				if line := s.selected(); !strings.Contains(line, "seed-a ") {
					t.Errorf("after the reload j, no longer bound to down, moved the cursor:\n%s", s.screen())
				}
				s.press("n")
				if line := s.selected(); !strings.Contains(line, "(no epic)") {
					t.Errorf("after the reload n, now bound to down, did not move the cursor:\n%s", s.screen())
				}
			},
		},
		{
			name:   "the theme",
			config: "[colors]\nstatus_line = " + pink,
			check: func(t *testing.T, s *session) {
				// z, bound to nothing, clears "Reloaded config", which would
				// otherwise be found for "loaded".
				s.press("z")
				if got := s.drawnWith("loaded"); !strings.Contains(";"+got+";", ";"+pinkFg+";") {
					t.Errorf("after the reload the status line is drawn with %q, want %q", got, pinkFg)
				}
			},
		},
		{
			name:   "a status colour",
			config: "[colors.status]\nopen = " + pink,
			check: func(t *testing.T, s *session) {
				s.press("f")
				if got := s.drawnWith("○"); !strings.Contains(";"+got+";", ";"+pinkFg+";") {
					t.Errorf("after the reload the open status is drawn with %q, want %q", got, pinkFg)
				}
			},
		},
		{
			name:   "a removed default copy action",
			config: "[[copy]]\nname = \"id\"\nkeys = []\n",
			check: func(t *testing.T, s *session) {
				s.press("y")
				if len(s.copied) > 0 {
					t.Errorf("after the reload y, no longer bound, copied %q", s.copied)
				}
				s.resize(120, 50)
				s.press("?")
				if line := s.bindingLine("y"); line != "" {
					t.Errorf("after the reload help still lists y: %q\n%s", line, s.screen())
				}
			},
		},
		{
			name:   "copy actions",
			config: "[[copy]]\nname = \"copy-id\"\nkeys = [\"x\"]\ntemplate = \"{id}\"\n",
			check: func(t *testing.T, s *session) {
				s.press("x")
				if want := []string{"seed-a"}; !slices.Equal(s.copied, want) {
					t.Errorf("after the reload x copied %q, want %q", s.copied, want)
				}
			},
		},
		{
			name:   "the clipboard command",
			config: `clipboard = ["wl-copy"]`,
			check: func(t *testing.T, s *session) {
				s.press("y")
				if got, want := s.clipboardCommands, [][]string{{"wl-copy"}}; !slices.EqualFunc(got, want, slices.Equal) {
					t.Errorf("after the reload a copy ran %q, want %q", got, want)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(120, 20)

			s.editConfig(tt.config)
			s.press("R")

			tt.check(t, s)
		})
	}
}

func TestRAppliesTheReloadedRefreshInterval(t *testing.T) {
	t.Parallel()
	replay := bdtest.SeededReplay(t)
	s := launch(t, replay)

	s.editConfig(`refresh_interval = "10s"`)
	s.press("R")

	s.tickAt(launchedAt.Add(defaultRefresh))
	if got := snapshotLoads(replay); got != 1 {
		t.Errorf("a tick 3s after launch left %d snapshot loads, want only the one at launch", got)
	}
	s.tickAt(launchedAt.Add(10 * time.Second))
	if got := snapshotLoads(replay); got != 2 {
		t.Errorf("a tick 10s after launch left %d snapshot loads, want 2", got)
	}
}

func TestRAppliesAShorterReloadedRefreshIntervalAtOnce(t *testing.T) {
	t.Parallel()
	replay := bdtest.SeededReplay(t)
	s := launchWithConfig(t, replay, `refresh_interval = "40s"`)

	s.editConfig(`refresh_interval = "1s"`)
	s.press("R")

	s.waitUntil(launchedAt.Add(time.Second))
	if got := snapshotLoads(replay); got != 2 {
		t.Errorf("1s after the reload to a 1s interval there were %d snapshot loads, want 2: the timer set for 40s still ran", got)
	}
	// The timer set for 40s fires too, but starts no second chain of
	// refreshes beside the 1s one.
	s.waitUntil(launchedAt.Add(40 * time.Second))
	if got := snapshotLoads(replay); got != 41 {
		t.Errorf("40s after the reload to a 1s interval there were %d snapshot loads, want 41", got)
	}
	if got := len(s.timers); got != 1 {
		t.Errorf("40s after the reload %d refresh timers are pending, want 1", got)
	}
}

func TestRAppliesTheReloadedThemeToTheOpenDetailPage(t *testing.T) {
	t.Parallel()
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(tallTerminal())
	s.open(atSeedC)

	s.editConfig("[colors]\nsecondary = " + pink)
	s.press("R")

	if got := s.drawnWith("Type "); !strings.Contains(";"+got+";", ";"+pinkFg+";") {
		t.Errorf("after the reload the detail page's field names are drawn with %q, want %q", got, pinkFg)
	}
}

func TestTheStatusLineConfirmsAReload(t *testing.T) {
	t.Parallel()
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(120, 20)

	s.editConfig(`refresh_interval = "5s"`)
	s.press("R")

	if s.line("Reloaded config") == "" {
		t.Errorf("after the reload the screen does not say %q:\n%s", "Reloaded config", s.screen())
	}
	s.press("j")
	if s.line("Reloaded config") != "" {
		t.Errorf("after a key press the reload is still reported:\n%s", s.screen())
	}
}

func TestAReloadShowsTheFirstNewWarningAndHelpListsThemAll(t *testing.T) {
	t.Parallel()
	// The warning at launch is fixed in the reloaded file, which has two
	// new mistakes.
	s := launchWithConfig(t, bdtest.SeededReplay(t), "old = 1\n")
	s.resize(120, 50)

	s.editConfig("a = 1\n[b]\n")
	s.press("R")

	if want := `config.toml:1: unknown setting "a" (+1 more, see ?)`; s.line(want) == "" {
		t.Errorf("after the reload the screen does not say %q:\n%s", want, s.screen())
	}
	if s.line("Reloaded config") != "" {
		t.Errorf("a reload with warnings is reported as clean:\n%s", s.screen())
	}
	s.press("?")
	screen := s.screen()
	for _, want := range []string{`config.toml:1: unknown setting "a"`, `config.toml:2: unknown table "b"`} {
		if !strings.Contains(screen, want) {
			t.Errorf("help does not list the new warning %q:\n%s", want, screen)
		}
	}
	if strings.Contains(screen, `"old"`) {
		t.Errorf("help still lists the warning fixed by the reload:\n%s", screen)
	}
}

func TestAReloadKeepsWhereTheUserIs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// keys bring the user somewhere, and Enter follows them when enter
		// is set: to keep the text filter, or to open the detail page.
		keys  string
		enter bool
	}{
		{name: "Closed shown, the drill path and the cursor", keys: "cljlj"},
		{name: "Ready and the cursor", keys: "elj"},
		{name: "Mine", keys: "m"},
		{name: "the text filter", keys: "/seed-a.2", enter: true},
		{name: "the detail page", keys: "ljlj", enter: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launch(t, bdtest.SeededReplay(t))
			s.resize(120, 20)
			s.press(tt.keys)
			if tt.enter {
				s.pressKey(enter)
			}
			before := s.screen()

			s.editConfig(`refresh_interval = "5s"`)
			s.press("R")
			// z, bound to nothing, clears the reload's confirmation and
			// leaves everything else as it is.
			s.press("z")

			if got := s.screen(); got != before {
				t.Errorf("after a reload the screen is\n%s\nwant it as before the reload:\n%s", got, before)
			}
		})
	}
}

func TestAReloadDoesNotApplyTheStartupFiltersAgain(t *testing.T) {
	t.Parallel()
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(120, 20)

	s.editConfig("[startup]\nshow_closed = true\nready = true\nmine = true\n")
	s.press("R")

	if got, want := s.listed(), []string{"seed-a ›", "(no epic) ›"}; !slices.Equal(got, want) {
		t.Errorf("after the reload the listing is %q, want it unchanged, %q\nscreen:\n%s", got, want, s.screen())
	}
	got := s.statusLine()
	if !strings.Contains(got, "Closed hidden") {
		t.Errorf("after the reload the status line is %q, want Closed still hidden", got)
	}
	for _, unwanted := range []string{"Ready only", "assigned to Me"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("after the reload the status line is %q, want no %q", got, unwanted)
		}
	}
}

func TestROnTopOfAnOverlayLeavesTheOverlayAsItIs(t *testing.T) {
	t.Parallel()
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(120, 20)
	s.press("fj")
	before := s.screen()

	s.editConfig("[keys]\ndown = [\"n\"]\n")
	s.press("R")

	if got := s.screen(); got != before {
		t.Errorf("R with the status menu open changed the screen to\n%s\nwant it as it was:\n%s", got, before)
	}
}

func TestReloadConfigCanBeBoundToAnotherKey(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), "[keys]\nreload_config = [\"ctrl+r\"]\n")
	s.resize(120, 20)

	s.editConfig("[keys]\nreload_config = [\"ctrl+r\"]\ndown = [\"n\"]\n")
	s.pressKey(ctrl('r'))
	s.press("n")

	if line := s.selected(); !strings.Contains(line, "(no epic)") {
		t.Errorf("after ctrl+r reloaded the config, n did not move the cursor:\n%s", s.screen())
	}
}
