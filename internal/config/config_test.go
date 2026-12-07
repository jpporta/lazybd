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
