// Package bdtest provides lazybd's test doubles for the bd runner seam: a
// throwaway seeded beads database, a runner executing the real bd against it,
// and a replay runner serving output recorded from it.
package bdtest

import (
	"bytes"
	"context"
	"fmt"
	"os"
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
// database or overriding the seeded identity.
var seededEnv = []string{"BEADS_DIR=", "BEADS_DB=", "BEADS_ACTOR=", "NO_COLOR=1"}

// SeededExec returns a runner executing the real bd in a seeded directory.
func SeededExec(dir string) bd.Exec {
	return bd.Exec{Dir: dir, Env: seededEnv}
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
	cmd := exec.CommandContext(ctx, "sh", seedScript(), dir)
	cmd.Env = append(os.Environ(), seededEnv...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("seeding bd database in %s: %w\n%s", dir, err, stderr.String())
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	return lines[len(lines)-1], nil
}

func seedScript() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "scripts", "seed-db.sh")
}
