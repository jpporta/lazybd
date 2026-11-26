// Package bdtest provides lazybd's test doubles for the bd runner seam: a
// throwaway seeded beads database, a runner executing the real bd against it,
// and a replay runner serving output recorded from it.
package bdtest

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd"
)

// MeName is the string bd writes as assignee when Me claims an Issue in the
// seeded database: the seed repository's git user.name. It must match ME_NAME
// in scripts/seed-db.sh.
const MeName = "Dana Seed"

// seededEnv keeps the caller's environment from redirecting bd to another
// database or overriding the seeded identity, and keeps bd from prompting or
// colouring its output. bd treats an empty variable as unset.
//
// scripts/seed-db.sh must also run on its own, so it isolates itself the same
// way: it unsets every variable emptied here and exports every other one.
// TestSeededEnvMatchesTheSeedScript pins the two together.
var seededEnv = []string{"BEADS_DIR=", "BEADS_DB=", "BEADS_ACTOR=", "BD_NON_INTERACTIVE=1", "NO_COLOR=1"}

// SeededExec returns a runner executing the real bd in a seeded directory.
func SeededExec(dir string) bd.Exec {
	return bd.Exec{Dir: dir, Env: seededEnv}
}

// NoDatabaseExec returns a runner executing the real bd in dir, a directory
// with no beads database, isolated from the caller's environment as
// SeededExec is.
func NoDatabaseExec(dir string) bd.Exec {
	return bd.Exec{Dir: dir, Env: seededEnv}
}

// NoDatabase returns an empty temporary directory, with no beads database in
// it or above it, removed when the test ends. It skips the test under -short
// or when bd is not installed, as Seed does.
func NoDatabase(t testing.TB) string {
	t.Helper()
	if testing.Short() {
		t.Skip("running the real bd is slow; skipped under -short")
	}
	if _, err := exec.LookPath("bd"); err != nil {
		t.Skip("bd is not installed")
	}
	return t.TempDir()
}

// Seed creates a fresh seeded database in a temporary directory removed when
// the test ends, and returns that directory. It skips the test under -short or
// when bd is not installed.
func Seed(t testing.TB) string {
	t.Helper()
	if testing.Short() {
		t.Skip("seeding a real bd database is slow; skipped under -short")
	}
	if _, err := exec.LookPath("bd"); err != nil {
		t.Skip("bd is not installed")
	}
	dir := filepath.Join(t.TempDir(), "seed")
	if _, err := SeedInto(context.Background(), dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

// SeedInto runs scripts/seed-db.sh to create the seeded database in dir, which
// must not exist or be empty, and returns the resolved directory.
func SeedInto(ctx context.Context, dir string) (string, error) {
	res, err := bd.Exec{Path: "sh", Env: seededEnv}.Run(ctx, repoFile(seedScriptPath), dir)
	if err != nil {
		return "", fmt.Errorf("seeding bd database in %s: %w", dir, err)
	}
	if res.ExitCode != 0 {
		return "", fmt.Errorf("seeding bd database in %s: %s exited with status %d\n%s", dir, seedScriptPath, res.ExitCode, res.Stderr)
	}
	lines := strings.Split(strings.TrimSpace(string(res.Stdout)), "\n")
	return lines[len(lines)-1], nil
}

// seedScriptPath is the seed script, relative to the repository root.
const seedScriptPath = "scripts/seed-db.sh"

// SeededRecordingsFile returns the path of the committed recordings file that
// SeededReplay serves, for the command that regenerates it.
func SeededRecordingsFile() string {
	return repoFile(filepath.Join("internal", "bd", "bdtest", seededRecordingsPath))
}

// NoDatabaseRecordingsFile returns the path of the committed recordings file
// that NoDatabaseReplay serves, for the command that regenerates it.
func NoDatabaseRecordingsFile() string {
	return repoFile(filepath.Join("internal", "bd", "bdtest", noDatabaseRecordingsPath))
}

// repoFile returns the path of a file given relative to the repository root,
// located from this source file.
func repoFile(rel string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", rel)
}
