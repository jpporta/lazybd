package app_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

// In the seeded database seed-a.2 is the open Epic "Payment providers", at
// P2, unassigned, a Child of seed-a; seed-a.2.1 is the in_progress task "Add
// card provider", assigned to go-backend-engineer, a Child of seed-a.2.

func TestACopyEntryWithANewNameAddsACopyAction(t *testing.T) {
	t.Parallel()
	config := "[[copy]]\nname = \"title\"\nkeys = [\"x\"]\ntemplate = \"{title}\"\n"
	tests := []struct {
		name   string
		detail bool
	}{
		{name: "in a listing"},
		{name: "on the detail page", detail: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), config)
			s.press("lj")
			if tt.detail {
				s.pressKey(enter)
			}

			s.press("x")

			if want := []string{"Payment providers"}; !slices.Equal(s.copied, want) {
				t.Errorf("x copied %q, want %q", s.copied, want)
			}
			if want := "Copied Payment providers"; s.line(want) == "" {
				t.Errorf("the screen does not say %q:\n%s", want, s.screen())
			}
		})
	}
}

func TestATemplateFillsInEveryPlaceholder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, template string
		// keys move the cursor to the Issue copied from.
		keys, want string
	}{
		{name: "id", template: "{id}", keys: "lj", want: "seed-a.2"},
		{name: "title", template: "{title}", keys: "lj", want: "Payment providers"},
		{name: "status", template: "{status}", keys: "ljl", want: "in_progress"},
		{name: "type", template: "{type}", keys: "ljl", want: "task"},
		{name: "priority as lazybd shows it", template: "{priority}", keys: "", want: "P1"},
		{name: "assignee", template: "{assignee}", keys: "ljl", want: "go-backend-engineer"},
		{name: "parent", template: "{parent}", keys: "ljl", want: "seed-a.2"},
		{name: "an unassigned Issue's assignee is empty", template: "<{assignee}>", keys: "lj", want: "<>"},
		{name: "a Top-level Epic's parent is empty", template: "<{parent}>", keys: "", want: "<>"},
		{
			name:     "placeholders repeated and mixed with text over several lines",
			template: `Work on {id}: {title}\n{id} is {status} at {priority}.`,
			keys:     "lj",
			want:     "Work on seed-a.2: Payment providers\nseed-a.2 is open at P2.",
		},
		{name: "braces around anything but a placeholder name stay as typed", template: `{ "id": "{id}" }`, keys: "", want: `{ "id": "seed-a" }`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			config := "[[copy]]\nname = \"custom\"\nkeys = [\"x\"]\ntemplate = '''" + tt.template + "'''\n"
			if strings.Contains(tt.template, `\n`) {
				config = "[[copy]]\nname = \"custom\"\nkeys = [\"x\"]\ntemplate = \"" + strings.ReplaceAll(tt.template, `"`, `\"`) + "\"\n"
			}
			s := launchWithConfig(t, bdtest.SeededReplay(t), config)
			s.press(tt.keys)

			s.press("x")

			if want := []string{tt.want}; !slices.Equal(s.copied, want) {
				t.Errorf("the template %q copied %q, want %q", tt.template, s.copied, want)
			}
		})
	}
}

func TestCopyingMakesNoBdCall(t *testing.T) {
	t.Parallel()
	replay := bdtest.SeededReplay(t)
	config := "[[copy]]\nname = \"all\"\nkeys = [\"x\"]\ntemplate = \"{id} {title} {status} {type} {priority} {assignee} {parent}\"\n"
	s := launchWithConfig(t, replay, config)
	s.press("ljl")
	before := len(replay.Calls())

	s.press("xyY")

	if calls := replay.Calls()[before:]; len(calls) != 0 {
		t.Errorf("copying ran bd: %q", calls)
	}
	if len(s.copied) != 3 {
		t.Errorf("three copies copied %q", s.copied)
	}
}

func TestACopyEntryNamedForADefaultReplacesIt(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, config string
		// keys are pressed with seed-a.2 under the cursor.
		keys string
		want []string
	}{
		{
			name:   "a new template",
			config: "[[copy]]\nname = \"prompt\"\nkeys = [\"Y\"]\ntemplate = \"/implement {id} {title}\"\n",
			keys:   "Y", want: []string{"/implement seed-a.2 Payment providers"},
		},
		{
			name:   "a template alone keeps the default keys",
			config: "[[copy]]\nname = \"prompt\"\ntemplate = \"/go {id}\"\n",
			keys:   "Y", want: []string{"/go seed-a.2"},
		},
		{
			name:   "new keys free the default key",
			config: "[[copy]]\nname = \"id\"\nkeys = [\"i\"]\n",
			keys:   "yi", want: []string{"seed-a.2"},
		},
		{
			name:   "no keys removes it",
			config: "[[copy]]\nname = \"id\"\nkeys = []\n",
			keys:   "yY", want: []string{"/implement-spec seed-a.2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), tt.config)
			s.resize(200, 30)
			s.press("lj")

			s.press(tt.keys)

			if !slices.Equal(s.copied, tt.want) {
				t.Errorf("with the config\n%s\n%s copied %q, want %q", tt.config, tt.keys, s.copied, tt.want)
			}
			if s.line("config.toml") != "" {
				t.Errorf("with the config\n%s\nthe screen shows a warning:\n%s", tt.config, s.screen())
			}
		})
	}
}

func TestARemovedDefaultCopyActionLeavesHelp(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), "[[copy]]\nname = \"prompt\"\nkeys = []\n")
	s.resize(120, 50)

	s.press("?")

	if line := s.bindingLine("Y"); line != "" {
		t.Errorf("help still lists Y: %q\n%s", line, s.screen())
	}
}

func TestCopyActionsShareTheKeyNamespaceWithOtherActions(t *testing.T) {
	t.Parallel()
	t.Run("a copy action takes its key over from a default action", func(t *testing.T) {
		t.Parallel()
		s := launchWithConfig(t, bdtest.SeededReplay(t), "[[copy]]\nname = \"title\"\nkeys = [\"q\"]\ntemplate = \"{title}\"\n")

		s.press("q")

		if s.quit {
			t.Fatal("q quit lazybd although a copy action was configured on it")
		}
		if want := []string{"Checkout redesign"}; !slices.Equal(s.copied, want) {
			t.Errorf("q copied %q, want %q", s.copied, want)
		}
	})
	t.Run("an action takes its key over from a default copy action", func(t *testing.T) {
		t.Parallel()
		s := launchWithConfig(t, bdtest.SeededReplay(t), "[keys]\nquit = [\"y\"]\n")

		s.press("y")

		if len(s.copied) != 0 || !s.quit {
			t.Errorf("y copied %q and quit is %v, want it to quit without copying", s.copied, s.quit)
		}
	})
	t.Run("a copy action and an action claiming one key both keep their defaults", func(t *testing.T) {
		t.Parallel()
		config := "[keys]\nhelp = [\"x\"]\n\n[[copy]]\nname = \"id\"\nkeys = [\"x\"]\n"
		s := launchWithConfig(t, bdtest.SeededReplay(t), config)
		s.resize(200, 50)

		want := `config.toml:6: actions "help" and "id" both use key "x", so both keep their default keys`
		if s.line(want) == "" {
			t.Errorf("with the config\n%s\nthe screen does not say %q:\n%s", config, want, s.screen())
		}
		s.press("xy")
		if want := []string{"seed-a"}; !slices.Equal(s.copied, want) {
			t.Errorf("x then y copied %q, want %q", s.copied, want)
		}
	})
	t.Run("two copy actions claiming one key both keep their defaults", func(t *testing.T) {
		t.Parallel()
		config := "[[copy]]\nname = \"id\"\nkeys = [\"x\"]\n[[copy]]\nname = \"title\"\nkeys = [\"x\"]\ntemplate = \"{title}\"\n"
		s := launchWithConfig(t, bdtest.SeededReplay(t), config)
		s.resize(200, 50)

		want := `config.toml:6: actions "id" and "title" both use key "x", so both keep their default keys`
		if s.line(want) == "" {
			t.Errorf("with the config\n%s\nthe screen does not say %q:\n%s", config, want, s.screen())
		}
		s.press("xy")
		if want := []string{"seed-a"}; !slices.Equal(s.copied, want) {
			t.Errorf("x then y copied %q, want %q", s.copied, want)
		}
	})
}

func TestAMistakeInACopyEntryIsAWarning(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, config, says string
		// keys are pressed with seed-a under the cursor after the warning.
		keys string
		want []string
	}{
		{
			name:   "an unknown placeholder drops a new copy action",
			config: "[[copy]]\nname = \"title\"\nkeys = [\"x\"]\ntemplate = \"{tittle}\"\n",
			says:   `config.toml:4: copy.title: unknown placeholder "{tittle}"`,
			keys:   "x",
		},
		{
			name:   "an unknown placeholder keeps a default's default template",
			config: "\n[[copy]]\nname = \"prompt\"\nkeys = [\"x\"]\ntemplate = \"/go {idd}\"\n",
			says:   `config.toml:5: copy.prompt: unknown placeholder "{idd}"`,
			keys:   "x", want: []string{"/implement-spec seed-a"},
		},
		{
			name:   "a new copy action with no template",
			config: "[[copy]]\nname = \"title\"\nkeys = [\"x\"]\n",
			says:   `config.toml:1: copy.title: a new copy action needs a template`,
			keys:   "x",
		},
		{
			name:   "a new copy action with no keys",
			config: "[[copy]]\nname = \"title\"\ntemplate = \"{title}\"\n",
			says:   `config.toml:1: copy.title: a new copy action needs keys`,
		},
		{
			name:   "an entry with no name",
			config: "[[copy]]\nkeys = [\"x\"]\ntemplate = \"{title}\"\n",
			says:   `config.toml:1: copy entry 1 needs a name`,
			keys:   "x",
		},
		{
			name:   "a name an action has",
			config: "[[copy]]\nname = \"quit\"\nkeys = [\"x\"]\ntemplate = \"{title}\"\n",
			says:   `config.toml:2: copy.quit: "quit" is the name of an action`,
			keys:   "x",
		},
		{
			name:   "a name given twice",
			config: "[[copy]]\nname = \"title\"\nkeys = [\"x\"]\ntemplate = \"{title}\"\n[[copy]]\nname = \"title\"\nkeys = [\"z\"]\ntemplate = \"{id}\"\n",
			says:   `config.toml:6: copy.title: a copy action named "title" is given already`,
			keys:   "xz", want: []string{"Checkout redesign"},
		},
		{
			name:   "an unknown setting",
			config: "[[copy]]\nname = \"title\"\nkeys = [\"x\"]\ntemplate = \"{title}\"\ntemplte = \"{id}\"\n",
			says:   `config.toml:5: unknown setting "copy.title.templte"`,
			keys:   "x", want: []string{"Checkout redesign"},
		},
		{
			name:   "a key that is not a key",
			config: "[[copy]]\nname = \"id\"\nkeys = [\"ctrl+\"]\n",
			says:   `config.toml:3: copy.id.keys: "ctrl+" is not a key`,
			keys:   "y", want: []string{"seed-a"},
		},
		{
			name:   "a template that is not a string",
			config: "[[copy]]\nname = \"prompt\"\ntemplate = 1\n",
			says:   `config.toml:3: copy.prompt.template must be a string`,
			keys:   "Y", want: []string{"/implement-spec seed-a"},
		},
		{
			name:   "copy as a table rather than entries",
			config: "[copy]\nname = \"title\"\n",
			says:   `config.toml:1: copy must be entries, each written [[copy]]`,
			keys:   "y", want: []string{"seed-a"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), tt.config)
			s.resize(200, 30)

			if s.line(tt.says) == "" {
				t.Errorf("with the config\n%s\nthe screen does not say %q:\n%s", tt.config, tt.says, s.screen())
			}
			s.press(tt.keys)
			if !slices.Equal(s.copied, tt.want) {
				t.Errorf("with the config\n%s\n%q copied %q, want %q", tt.config, tt.keys, s.copied, tt.want)
			}
		})
	}
}

func TestHelpShowsWhatEachCopyActionCopies(t *testing.T) {
	t.Parallel()
	config := "[[copy]]\nname = \"title\"\nkeys = [\"x\"]\ntemplate = \"{id}: {title}\"\n"
	tests := []struct {
		name string
		// keys are pressed before help opens.
		keys   string
		detail bool
		want   map[string]string
	}{
		{
			name: "filled in for the Issue under the cursor",
			keys: "lj",
			want: map[string]string{"y": `copy "seed-a.2"`, "Y": `copy "/implement-spec seed-a.2"`, "x": `copy "seed-a.2: Payment providers"`},
		},
		{
			name: "filled in for the Issue on the detail page", keys: "lj", detail: true,
			want: map[string]string{"y": `copy "seed-a.2"`, "x": `copy "seed-a.2: Payment providers"`},
		},
		{
			name: "the raw template on the No-epic Issues entry",
			keys: "j",
			want: map[string]string{"y": `copy "{id}"`, "Y": `copy "/implement-spec {id}"`, "x": `copy "{id}: {title}"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := launchWithConfig(t, bdtest.SeededReplay(t), config)
			s.resize(120, 50)
			s.press(tt.keys)
			if tt.detail {
				s.pressKey(enter)
			}

			s.press("?")

			for key, says := range tt.want {
				if line := s.bindingLine(key); !strings.Contains(line, says) {
					t.Errorf("help line for %s is %q, want one saying %q\n%s", key, line, says, s.screen())
				}
			}
		})
	}
}

func TestHelpShowsANewlineInATemplateAsBackslashN(t *testing.T) {
	t.Parallel()
	s := launchWithConfig(t, bdtest.SeededReplay(t), "[[copy]]\nname = \"two\"\nkeys = [\"x\"]\ntemplate = \"{id}\\n{title}\"\n")
	s.resize(120, 50)

	s.press("?")

	if want := `copy "seed-a\nCheckout redesign"`; !strings.Contains(s.bindingLine("x"), want) {
		t.Errorf("help line for x is %q, want one saying %q\n%s", s.bindingLine("x"), want, s.screen())
	}
}
