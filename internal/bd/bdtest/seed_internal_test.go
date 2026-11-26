package bdtest

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The seed script isolates its own environment because it must also run on
// its own; this pins its isolation to isolatedEnv.
func TestIsolatedEnvMatchesTheSeedScript(t *testing.T) {
	script, err := os.ReadFile(repoFile(seedScriptPath))
	if err != nil {
		t.Fatal(err)
	}
	var fromScript []string
	for line := range strings.Lines(string(script)) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "unset":
			for _, name := range fields[1:] {
				fromScript = append(fromScript, name+"=")
			}
		case "export":
			fromScript = append(fromScript, fields[1:]...)
		}
	}

	slices.Sort(fromScript)
	want := slices.Sorted(slices.Values(isolatedEnv))
	if !slices.Equal(fromScript, want) {
		t.Errorf("%s isolates its environment as %q, want %q (isolatedEnv)", seedScriptPath, fromScript, want)
	}
}
