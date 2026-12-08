package app_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func TestAMistakeInTheConfigIsShownCitingItsLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		says   string
	}{
		{
			name:   "an unknown setting",
			config: "refresh_interval = \"5s\"\n\nrefresh = \"5s\"\n",
			says:   `config.toml:3: unknown setting "refresh"`,
		},
		{
			name:   "an unknown table",
			config: "refresh_interval = \"5s\"\n[pane]\nside = true\n",
			says:   `config.toml:2: unknown table "pane"`,
		},
		{
			name:   "an unknown array of tables",
			config: "\n[[panes]]\nname = \"a\"\n",
			says:   `config.toml:2: unknown table "panes"`,
		},
		{
			name:   "an unknown dotted table",
			config: "# comment\npane.side = true\n",
			says:   `config.toml:2: unknown table "pane"`,
		},
		{
			name:   "an unknown setting with a quoted key",
			config: "# comment\n\"refresh interval\" = \"5s\"\n",
			says:   `config.toml:2: unknown setting "refresh interval"`,
		},
		{
			name:   "an unknown setting with a quoted key holding a dot",
			config: "\n\n'x.y' = 1\n",
			says:   `config.toml:3: unknown setting "x.y"`,
		},
		{
			name:   "an unknown table with a quoted key",
			config: "\n[\"my layout\"]\nside = true\n",
			says:   `config.toml:2: unknown table "my layout"`,
		},
		{
			name:   "a refresh interval that is not positive",
			config: "\nrefresh_interval = \"0s\"\n",
			says:   `config.toml:2: refresh_interval "0s" must be longer than zero`,
		},
		{
			name:   "a refresh interval that is not a duration",
			config: "\n\nrefresh_interval = \"soon\"\n",
			says:   `config.toml:3: refresh_interval "soon" is not a duration such as "3s"`,
		},
		{
			name:   "an unknown layout",
			config: "\nlayout = \"grid\"\n",
			says:   `config.toml:2: layout "grid" must be "single", "panel" or "miller"`,
		},
		{
			name:   "a layout that is not a string",
			config: "layout = true\n",
			says:   `config.toml:1: layout must be "single", "panel" or "miller"`,
		},
		{
			name:   "an unknown detail position",
			config: "\n\ndetail_position = \"top\"\n",
			says:   `config.toml:3: detail_position "top" must be "left" or "right"`,
		},
		{
			name:   "a detail width above the range",
			config: "detail_width = 95\n",
			says:   `config.toml:1: detail_width must be a percentage from 10 to 90, such as 50`,
		},
		{
			name:   "a detail width below the range",
			config: "\ndetail_width = 5\n",
			says:   `config.toml:2: detail_width must be a percentage from 10 to 90, such as 50`,
		},
		{
			name:   "a detail width that is not a number",
			config: "detail_width = \"40%\"\n",
			says:   `config.toml:1: detail_width must be a percentage from 10 to 90, such as 50`,
		},
		{
			name:   "invalid TOML",
			config: "refresh_interval = \"5s\"\nrefresh_interval = = 2\n",
			says:   "config.toml:2: invalid TOML",
		},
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

func TestAConfigFileThatCannotBeReadIsAWarning(t *testing.T) {
	t.Parallel()
	s := launchWith(t, bdtest.SeededReplay(t), func(s *session) {
		s.configErr = errors.New("open config.toml: permission denied")
	})
	s.resize(200, 20)

	if want := "config.toml: cannot read: open config.toml: permission denied"; s.line(want) == "" {
		t.Errorf("the screen does not say %q:\n%s", want, s.screen())
	}
	// Everything else works as with no config file.
	if got, want := s.listed(), []string{"seed-a ›", "(no epic) ›"}; !slices.Equal(got, want) {
		t.Errorf("the listing is %q, want %q", got, want)
	}
}

func TestInvalidTOMLFallsBackToEveryDefault(t *testing.T) {
	t.Parallel()
	replay := bdtest.SeededReplay(t)
	// The valid refresh_interval above the mistake is not applied either.
	s := launchWithConfig(t, replay, "refresh_interval = \"10s\"\n[unclosed\n")

	s.tickAt(launchedAt.Add(3 * time.Second))

	if got := snapshotLoads(replay); got != 2 {
		t.Errorf("a tick 3s after launch left %d snapshot loads, want 2: the default interval", got)
	}
}

func TestWithNoConfigFileNoWarningIsShown(t *testing.T) {
	t.Parallel()
	s := launch(t, bdtest.SeededReplay(t))
	s.resize(200, 20)

	if s.line("config.toml") != "" {
		t.Errorf("with no config file the screen mentions it:\n%s", s.screen())
	}
}

func TestTheFirstWarningShowsWithACountOfTheOthersUntilTheNextKeyPress(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), "a = 1\nb = 2\nc = 3\n")
	s.resize(200, 20)

	want := `config.toml:1: unknown setting "a" (+2 more, see ?)`
	if s.line(want) == "" {
		t.Fatalf("the screen does not say %q:\n%s", want, s.screen())
	}
	if s.line(`unknown setting "b"`) != "" {
		t.Errorf("the screen shows the second warning as well as the first:\n%s", s.screen())
	}

	s.press("j")

	if s.line("config.toml") != "" {
		t.Errorf("after a key press the warning is still shown:\n%s", s.screen())
	}
}

func TestTheWarningIsShownInTheFailureColour(t *testing.T) {
	t.Parallel()
	warned := launchWithConfig(t, bdtest.SeededReplay(t), "refresh = 1\n")
	warned.resize(200, 20)
	// A failed copy is shown in the failure colour.
	failed := launch(t, bdtest.SeededReplay(t))
	failed.resize(200, 20)
	failed.clipboardErr = errors.New("pbcopy: not found")
	failed.press("y")

	got, want := warned.styleOf("config.toml:1"), failed.styleOf("Could not copy")
	if got == "" || got != want {
		t.Errorf("the warning is styled %q, want the failure style %q", got, want)
	}
}

func TestHelpListsEveryWarningAtItsTop(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), "a = 1\n[b]\nc = 3\n")
	s.resize(120, 50)

	s.press("?")

	screen := s.screen()
	first, second := strings.Index(screen, `config.toml:1: unknown setting "a"`), strings.Index(screen, `config.toml:2: unknown table "b"`)
	bindings := strings.Index(screen, "Navigation")
	if first < 0 || second < 0 {
		t.Fatalf("help does not list both warnings:\n%s", screen)
	}
	if first > second || second > bindings {
		t.Errorf("help does not list the warnings in order above the key bindings:\n%s", screen)
	}
}

func TestHelpListsNoWarningsWithACorrectConfig(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), `refresh_interval = "5s"`)
	s.resize(120, 50)

	s.press("?")

	if strings.Contains(s.screen(), "config.toml") || strings.Contains(s.screen(), "arning") {
		t.Errorf("help mentions warnings with a correct config:\n%s", s.screen())
	}
}

// styleOf returns the terminal escape sequence styling the screen text that
// begins with text: the last one before it on its line. It reads the raw
// View content rather than screen(), which strips escape sequences.
func (s *session) styleOf(text string) string {
	for l := range strings.Lines(s.model.View().Content) {
		at := strings.Index(l, text)
		if at < 0 {
			continue
		}
		if esc := strings.LastIndex(l[:at], "\x1b["); esc >= 0 {
			return l[esc:at]
		}
		return ""
	}
	return ""
}
