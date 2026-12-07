package app_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/jpporta/lazybd/internal/app"
	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func TestTheClipboardSettingIsTheCommandEveryCopyRuns(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		want   []string
	}{
		{name: "with no setting, pbcopy", config: "", want: []string{"pbcopy"}},
		{name: "wl-copy", config: `clipboard = ["wl-copy"]`, want: []string{"wl-copy"}},
		{name: "a command with arguments", config: `clipboard = ["xclip", "-selection", "clipboard"]`, want: []string{"xclip", "-selection", "clipboard"}},
		{name: "an empty command falls back to pbcopy", config: `clipboard = []`, want: []string{"pbcopy"}},
		{name: "a string rather than an array falls back to pbcopy", config: `clipboard = "wl-copy"`, want: []string{"pbcopy"}},
		{name: "an argument that is not a string falls back to pbcopy", config: `clipboard = ["xclip", 1]`, want: []string{"pbcopy"}},
		{name: "an empty program name falls back to pbcopy", config: `clipboard = [""]`, want: []string{"pbcopy"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), tt.config)
			s.press("lj")

			// Both copy keys, in a listing and on the detail page.
			s.press("yY")
			s.pressKey(enter)
			s.press("yY")

			if len(s.clipboardCommands) != 4 {
				t.Fatalf("four copies ran %d clipboard commands, want 4: %q", len(s.clipboardCommands), s.clipboardCommands)
			}
			for _, got := range s.clipboardCommands {
				if !slices.Equal(got, tt.want) {
					t.Errorf("with the config %q a copy ran %q, want %q", tt.config, got, tt.want)
				}
			}
		})
	}
}

func TestABadClipboardSettingIsAWarning(t *testing.T) {
	t.Parallel()
	const says = `clipboard must be a command and its arguments, such as ["pbcopy"]`
	tests := []struct {
		name, config, says string
	}{
		{name: "an empty command", config: "\nclipboard = []\n", says: "config.toml:2: " + says},
		{name: "a string", config: "\n\nclipboard = \"wl-copy\"\n", says: "config.toml:3: " + says},
		{name: "a number in the array", config: "clipboard = [\"xclip\", 1]\n", says: "config.toml:1: " + says},
		{name: "an empty program name", config: "clipboard = [\"\", \"-n\"]\n", says: "config.toml:1: " + says},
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

// The tests below run a real clipboard command through lazybd's own
// clipboard writer, app.RunClipboard, rather than the session's, so that they
// cover running the command. They use sh, so they need nothing beyond the
// shell.

// launchWithRealClipboard is launchWithConfig with the clipboard writer
// lazybd runs outside tests.
func launchWithRealClipboard(t *testing.T, config string) *session {
	t.Helper()
	return launchWith(t, bdtest.SeededReplay(t), func(s *session) {
		s.config = &config
		s.clipboard = app.RunClipboard
	})
}

func TestTheClipboardCommandReceivesTheCopiedText(t *testing.T) {
	t.Parallel()
	out := filepath.Join(t.TempDir(), "clipboard")
	s := launchWithRealClipboard(t, `clipboard = ["sh", "-c", "cat > \"$0\"", '`+out+`']`)

	s.press("ljY")

	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("the clipboard command wrote nothing: %v", err)
	}
	if want := "/implement-spec seed-a.2"; string(got) != want {
		t.Errorf("the clipboard command received %q, want %q", got, want)
	}
	if want := "Copied /implement-spec seed-a.2"; s.line(want) == "" {
		t.Errorf("the screen does not say %q:\n%s", want, s.screen())
	}
}

func TestAFailingClipboardCommandShowsItsErrorOnTheStatusLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, config, says string
	}{
		{
			name:   "a command that fails",
			config: `clipboard = ["sh", "-c", "echo no display >&2; exit 3"]`,
			says:   "Could not copy seed-a: sh: exit status 3 no display",
		},
		{
			name:   "a command that is not installed",
			config: `clipboard = ["lazybd-no-such-clipboard"]`,
			says:   "Could not copy seed-a: lazybd-no-such-clipboard: exec:",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithRealClipboard(t, tt.config)
			s.resize(200, 20)

			s.press("y")

			if s.line(tt.says) == "" {
				t.Errorf("after a failed copy the screen does not say %q:\n%s", tt.says, s.screen())
			}
		})
	}
}
