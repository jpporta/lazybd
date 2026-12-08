package app_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// The colours the theme tests configure, and the escape sequence parameters
// a terminal is sent for each. No built-in style uses a 24-bit colour, so
// finding one on screen means the configured colour was applied.
const (
	pink   = `"#ff5f87"`
	pinkFg = "38;2;255;95;135"
	blue   = `"#5f87ff"`
	blueBg = "48;2;95;135;255"
)

func TestAColourSetInTheConfigDrawsItsPartOfTheScreen(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		// agents lists the Agents the catalogue names.
		agents []string
		// show brings up the part of the screen drawn in the colour.
		show func(s *session)
		// text is drawn in the colour, and want holds the escape sequence
		// parameters that draw it.
		text string
		want []string
		// warns is set when the config has a mistake on purpose, to show a
		// warning; otherwise the config must have none.
		warns bool
	}{
		{
			name:   "an Agent",
			config: "[colors]\nagent = " + pink,
			agents: []string{"go-backend-engineer"},
			// seed-a.2.1 is assigned to an Agent, and not under the cursor.
			show: func(s *session) { s.press("ljlj") },
			text: "go-backend-engineer", want: []string{pinkFg},
		},
		{
			name:   "a failure",
			config: "bogus = 1\n[colors]\nfailure = " + pink,
			show:   func(*session) {},
			text:   "config.toml:1", want: []string{pinkFg},
			warns: true,
		},
		{
			name:   "a heading",
			config: "[colors]\nheading = " + pink,
			show:   func(s *session) { s.press("?") },
			text:   "Navigation", want: []string{pinkFg},
		},
		{
			name:   "a heading, in an ANSI colour",
			config: "[colors]\nheading = \"2\"",
			show:   func(s *session) { s.press("?") },
			text:   "Navigation", want: []string{"32"},
		},
		{
			name:   "the status line",
			config: "[colors]\nstatus_line = " + pink,
			show:   func(*session) {},
			text:   "loaded", want: []string{pinkFg},
		},
		{
			name:   "the cursor row",
			config: "[colors]\ncursor = { foreground = " + pink + ", background = " + blue + " }",
			show:   func(*session) {},
			text:   "seed-a", want: []string{pinkFg, blueBg},
		},
		{
			name:   "unassigned",
			config: "[colors]\nunassigned = " + pink,
			// seed-a.2.2 is unassigned, and not under the cursor.
			show: func(s *session) { s.press("ljl") },
			text: "unassigned", want: []string{pinkFg},
		},
		{
			name:   "secondary text",
			config: "[colors]\nsecondary = " + pink,
			show:   func(s *session) { s.open(atSeedC) },
			text:   "Type ", want: []string{pinkFg},
		},
		{
			name:   "a border",
			config: "[colors]\nborder = " + pink,
			show:   func(s *session) { s.press("?") },
			text:   "╭", want: []string{pinkFg},
		},
		{
			name:   "a built-in status",
			config: "[colors.status]\nopen = " + pink,
			show:   func(s *session) { s.press("f") },
			text:   "○", want: []string{pinkFg},
		},
		{
			name:   "a custom status",
			config: "[colors.status]\nshipped = " + pink,
			// seed-b.2 is Closed through the custom status shipped.
			show: func(s *session) { s.press("c"); s.open("jlj") },
			text: "shipped", want: []string{pinkFg},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var dirs []string
			if len(tt.agents) > 0 {
				dirs = append(dirs, agentDir(t, tt.agents...))
			}
			s := launchWithConfig(t, bdtest.SeededReplay(t), tt.config, dirs...)
			s.resize(tallTerminal())
			tt.show(s)

			if !strings.Contains(s.screen(), tt.text) {
				t.Fatalf("the screen does not show %q:\n%s", tt.text, s.screen())
			}
			got := s.drawnWith(tt.text)
			for _, want := range tt.want {
				if !strings.Contains(";"+got+";", ";"+want+";") {
					t.Errorf("%q is drawn with %q, want it to include %q", tt.text, got, want)
				}
			}
			if strings.Contains(s.screen(), "config.toml") && !tt.warns {
				t.Errorf("the config has a warning:\n%s", s.screen())
			}
		})
	}
}

func TestAColourAlreadyOnScreenIsKeptWhenNoneIsSet(t *testing.T) {
	t.Parallel()
	// These are the colours lazybd has always drawn in: an Agent in bright
	// cyan (96), a failure in red (31), an open status in blue (34), and the
	// cursor row in bold reverse video (1;7).
	tests := []struct {
		name   string
		agents []string
		show   func(s *session)
		text   string
		want   string
	}{
		{name: "an Agent is bright cyan", agents: []string{"go-backend-engineer"}, show: func(s *session) { s.press("ljlj") }, text: "go-backend-engineer", want: "96"},
		{name: "a failure is red", show: func(s *session) { s.press("y") }, text: "Could not copy", want: "31"},
		{name: "an open status is blue", show: func(s *session) { s.press("f") }, text: "○", want: "34"},
		{name: "the cursor row is reverse video", show: func(*session) {}, text: "seed-a", want: "1;7"},
		{name: "the status line is faint", show: func(*session) {}, text: "loaded", want: "2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var dirs []string
			if len(tt.agents) > 0 {
				dirs = append(dirs, agentDir(t, tt.agents...))
			}
			// A [colors] table that sets nothing leaves every colour as it was.
			s := launchWithConfig(t, bdtest.SeededReplay(t), "[colors]\n[colors.status]\n", dirs...)
			s.clipboardErr = errors.New("pbcopy: not found")
			s.resize(tallTerminal())
			tt.show(s)

			if got := s.drawnWith(tt.text); got != tt.want {
				t.Errorf("%q is drawn with %q, want %q\n%s", tt.text, got, tt.want, s.screen())
			}
		})
	}
}

func TestACursorColourReplacesReverseVideo(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), "[colors]\ncursor = { background = "+blue+" }")

	got := strings.Split(s.drawnWith("seed-a"), ";")
	if slices.Contains(got, "7") {
		t.Errorf("the cursor row is drawn with %q, still in reverse video", got)
	}
	if !strings.Contains(strings.Join(got, ";"), blueBg) {
		t.Errorf("the cursor row is drawn with %q, want the background %q", got, blueBg)
	}
}

func TestAColourThatIsNotOneIsWarnedAboutAndKeepsItsDefault(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, config, warning string
	}{
		{name: "a colour name", config: `agent = "cyan"`, warning: `config.toml:2: colors.agent "cyan" is not a colour`},
		{name: "hex too short", config: `agent = "#ff5f8"`, warning: `config.toml:2: colors.agent "#ff5f8" is not a colour`},
		{name: "hex not hex", config: `agent = "#gg5f87"`, warning: `config.toml:2: colors.agent "#gg5f87" is not a colour`},
		{name: "past the ANSI colours", config: `agent = "256"`, warning: `config.toml:2: colors.agent "256" is not a colour`},
		{name: "negative", config: `agent = "-1"`, warning: `config.toml:2: colors.agent "-1" is not a colour`},
		{name: "empty", config: `agent = ""`, warning: `config.toml:2: colors.agent "" is not a colour`},
		{name: "not a string", config: `agent = 14`, warning: "config.toml:2: colors.agent must be a colour"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			agents := agentDir(t, "go-backend-engineer")
			s := launchWithConfig(t, bdtest.SeededReplay(t), "[colors]\n"+tt.config, agents)
			s.resize(tallTerminal())

			if s.line(tt.warning) == "" {
				t.Errorf("the screen does not warn %q:\n%s", tt.warning, s.screen())
			}
			s.press("ljlj")
			if got := s.drawnWith("go-backend-engineer"); got != "96" {
				t.Errorf("the Agent is drawn with %q, want the default bright cyan, 96", got)
			}
		})
	}
}

func TestAMistakeInTheColorsTableIsWarnedAbout(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, config, warning string
	}{
		{name: "an unknown role", config: "[colors]\nagnet = \"1\"", warning: `config.toml:2: unknown setting "colors.agnet"`},
		{name: "colors not a table", config: `colors = "1"`, warning: "config.toml:1: colors must be a table"},
		{name: "a bad status colour", config: "[colors.status]\nopen = \"blue\"", warning: `config.toml:2: colors.status.open "blue" is not a colour`},
		{name: "a quoted status name", config: "[colors.status]\n\"needs review\" = \"blue\"", warning: `config.toml:2: colors.status."needs review" "blue" is not a colour`},
		{name: "status not a table", config: "[colors]\nstatus = \"1\"", warning: "config.toml:2: colors.status must be a table"},
		{name: "a bad cursor colour", config: "[colors]\ncursor = { foreground = \"red\" }", warning: `config.toml:2: colors.cursor.foreground "red" is not a colour`},
		{name: "an unknown cursor setting", config: "[colors.cursor]\nfg = \"1\"", warning: `config.toml:2: unknown setting "colors.cursor.fg"`},
		{name: "cursor not a table", config: "[colors]\ncursor = \"1\"", warning: "config.toml:2: colors.cursor must be a table"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), tt.config)
			s.resize(tallTerminal())

			if s.line(tt.warning) == "" {
				t.Errorf("the screen does not warn %q:\n%s", tt.warning, s.screen())
			}
		})
	}
}

func TestABadStatusColourKeepsTheStatusDefault(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), "[colors.status]\nopen = \"blue\"\nshipped = "+pink)
	s.press("f")

	if got := s.drawnWith("○"); got != "34" {
		t.Errorf("the open status is drawn with %q, want its default blue, 34", got)
	}
}

// drawnWith returns the parameters of the escape sequence that styles text
// on screen: the last one before it on its line of the raw View content, or
// "" when there is none. It reads the raw content rather than screen(),
// which strips escape sequences.
func (s *session) drawnWith(text string) string {
	s.t.Helper()
	l := s.rawLine(text)
	matches := sgr.FindAllStringSubmatch(l[:max(strings.Index(l, text), 0)], -1)
	if len(matches) == 0 {
		return ""
	}
	return matches[len(matches)-1][1]
}
