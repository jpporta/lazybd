package config_test

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/config"
)

// The default file is the documentation of every setting; parsing it back
// guards against it drifting from the built-in defaults.
func TestTheDefaultFileParsesToTheDefaultConfigWithNoWarnings(t *testing.T) {
	got, warnings := config.Parse(config.DefaultFile())

	if len(warnings) != 0 {
		t.Errorf("the default file has warnings: %v", warnings)
	}
	if want := config.Default(); !reflect.DeepEqual(got, want) {
		t.Errorf("the default file parses to %+v, want the default %+v", got, want)
	}
}

// Parsing alone cannot show an action is documented: an action the file
// leaves out keeps its default keys too.
func TestTheDefaultFileListsEveryActionWithItsDefaultKeys(t *testing.T) {
	file := config.DefaultFile()
	at := strings.Index(file, "\n[keys]\n")
	if at < 0 {
		t.Fatalf("the default file has no [keys] table:\n%s", file)
	}
	keys := file[at:]

	for _, group := range config.ActionGroups() {
		for _, a := range group.Actions {
			quoted := make([]string, len(a.Keys))
			for i, k := range a.Keys {
				quoted[i] = `"` + k + `"`
			}
			if line := a.Name + " = [" + strings.Join(quoted, ", ") + "]"; !strings.Contains(keys, "\n"+line+"\n") {
				t.Errorf("the [keys] table of the default file has no line %q:\n%s", line, keys)
			}
		}
	}
}

// A colour with no default is shown commented out; uncommenting every such
// line must give each part of the screen a colour, without a warning.
func TestTheDefaultFileShowsEveryColour(t *testing.T) {
	setting := regexp.MustCompile(`^# (\S+ = .*)$`)
	var lines []string
	for l := range strings.Lines(config.DefaultFile()) {
		lines = append(lines, setting.ReplaceAllString(strings.TrimSuffix(l, "\n"), "$1"))
	}

	got, warnings := config.Parse(strings.Join(lines, "\n"))

	if len(warnings) != 0 {
		t.Errorf("the default file with its examples uncommented has warnings: %v", warnings)
	}
	theme := reflect.ValueOf(got.Theme)
	for i := range theme.NumField() {
		if theme.Field(i).IsZero() {
			t.Errorf("the default file shows no colour for %s", theme.Type().Field(i).Name)
		}
	}
	if got.Theme.Cursor.Foreground == "" || got.Theme.Cursor.Background == "" {
		t.Errorf("the default file shows the cursor colours as %+v, want both", got.Theme.Cursor)
	}
	if got.Theme.Status["shipped"] == "" {
		t.Errorf("the default file shows no custom status colour: %v", got.Theme.Status)
	}
}

// Parsing alone cannot show the copy actions are documented: a default copy
// action the file leaves out is kept too.
func TestTheDefaultFileListsEveryCopyActionAndPlaceholder(t *testing.T) {
	file := config.DefaultFile()

	for _, want := range []string{
		"[[copy]]\nname = \"id\"\nkeys = [\"y\"]\ntemplate = \"{id}\"\n",
		"[[copy]]\nname = \"prompt\"\nkeys = [\"Y\"]\ntemplate = \"/implement-spec {id}\"\n",
	} {
		if !containsAcrossComments(file, want) {
			t.Errorf("the default file, without its comments, has no\n%s\nin:\n%s", want, file)
		}
	}
	for _, placeholder := range []string{"{id}", "{title}", "{status}", "{type}", "{priority}", "{assignee}", "{parent}"} {
		if !strings.Contains(file, "\n#   "+placeholder+" ") {
			t.Errorf("the default file does not explain the placeholder %s:\n%s", placeholder, file)
		}
	}
}

// containsAcrossComments reports whether file holds want once the comment
// lines between its settings are left out.
func containsAcrossComments(file, want string) bool {
	var settings []string
	for l := range strings.Lines(file) {
		if !strings.HasPrefix(l, "#") {
			settings = append(settings, l)
		}
	}
	return strings.Contains(strings.Join(settings, ""), want)
}

func TestTheDefaultFileSetsEverySetting(t *testing.T) {
	file := config.DefaultFile()

	for _, setting := range []string{
		`refresh_interval = "3s"`,
		`clipboard = ["pbcopy"]`,
		`layout = "single"`,
		`detail_position = "right"`,
		"detail_width = 50",
		"[startup]",
		"show_closed = false",
		"ready = false",
		"mine = false",
	} {
		if !strings.Contains(file, "\n"+setting+"\n") {
			t.Errorf("the default file has no line %q:\n%s", setting, file)
		}
	}
}

func TestTheDefaultFileExplainsEverySetting(t *testing.T) {
	file := config.DefaultFile()

	// Every line that is not blank is a comment or a setting, and each
	// setting has a comment above it.
	lines := strings.Split(file, "\n")
	for i, l := range lines {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if i == 0 || !strings.HasPrefix(lines[i-1], "#") {
			t.Errorf("line %d, %q, has no comment above it:\n%s", i+1, l, file)
		}
	}
}
