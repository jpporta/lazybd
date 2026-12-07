package config_test

import (
	"reflect"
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

func TestTheDefaultFileSetsEverySetting(t *testing.T) {
	file := config.DefaultFile()

	for _, setting := range []string{
		`refresh_interval = "3s"`,
		`clipboard = ["pbcopy"]`,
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
