package app_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// In the seeded database bd ready lists seed-a, seed-a.2, seed-a.4.1 and
// seed-c, only seed-a.1 is assigned to Me, and seed-a.3 is Closed.

func TestTheStartupTableSetsTheFiltersLazybdLaunchesWith(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		// keys are pressed after launch, before the listing is read.
		keys string
		want []string
		// says and hides are what the status line must and must not name.
		says, hides []string
	}{
		{
			name: "with no table, Closed hidden and nothing else", config: "", keys: "l",
			want: []string{"seed-a.1", "seed-a.2 ›", "seed-a.4 ›"},
			says: []string{"Closed hidden"}, hides: []string{"Ready only", "assigned to Me"},
		},
		{
			name: "show_closed", config: "[startup]\nshow_closed = true\n", keys: "l",
			want:  []string{"seed-a.1", "seed-a.2 ›", "seed-a.3", "seed-a.4 ›"},
			hides: []string{"Closed hidden"},
		},
		{
			name: "ready", config: "[startup]\nready = true\n", keys: "l",
			want: []string{"seed-a.2", "seed-a.4 ›"},
			says: []string{"Ready only"},
		},
		{
			name: "mine", config: "[startup]\nmine = true\n", keys: "l",
			want: []string{"seed-a.1"},
			says: []string{"assigned to Me"},
		},
		{
			name: "set false, as the defaults", config: "[startup]\nshow_closed = false\nready = false\nmine = false\n", keys: "l",
			want: []string{"seed-a.1", "seed-a.2 ›", "seed-a.4 ›"},
			says: []string{"Closed hidden"}, hides: []string{"Ready only", "assigned to Me"},
		},
		{
			name: "the keys still toggle them", config: "[startup]\nshow_closed = true\nready = true\nmine = true\n", keys: "cRml",
			want: []string{"seed-a.1", "seed-a.2 ›", "seed-a.4 ›"},
			says: []string{"Closed hidden"}, hides: []string{"Ready only", "assigned to Me"},
		},
		{
			name: "a value that is not true or false keeps its default", config: "[startup]\nready = \"yes\"\n", keys: "l",
			want:  []string{"seed-a.1", "seed-a.2 ›", "seed-a.4 ›"},
			hides: []string{"Ready only"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), tt.config)
			s.resize(200, 20)

			s.press(tt.keys)

			if got := s.listed(); !slices.Equal(got, tt.want) {
				t.Errorf("after %q the listing is %q, want %q\nscreen:\n%s", tt.keys, got, tt.want, s.screen())
			}
			for _, want := range tt.says {
				if got := s.statusLine(); !strings.Contains(got, want) {
					t.Errorf("the status line is %q, want it to contain %q", got, want)
				}
			}
			for _, unwanted := range tt.hides {
				if got := s.statusLine(); strings.Contains(got, unwanted) {
					t.Errorf("the status line is %q, want no %q", got, unwanted)
				}
			}
		})
	}
}

func TestAMistakeInTheStartupTableIsAWarning(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, config, says string
	}{
		{name: "a value that is not true or false", config: "[startup]\n\nready = \"yes\"\n", says: "config.toml:3: startup.ready must be true or false"},
		{name: "an unknown setting", config: "[startup]\nclosed = true\n", says: `config.toml:2: unknown setting "startup.closed"`},
		{name: "startup that is not a table", config: "\nstartup = true\n", says: "config.toml:2: startup must be a table of show_closed, ready and mine"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), tt.config)
			s.resize(200, 20)

			if s.line(tt.says) == "" {
				t.Errorf("with the config\n%s\nthe screen does not say %q:\n%s", tt.config, tt.says, s.screen())
			}
		})
	}
}
