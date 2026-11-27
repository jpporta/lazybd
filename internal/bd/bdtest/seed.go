// Package bdtest provides lazybd's test doubles for the bd runner seam: a
// throwaway seeded beads database, a runner executing the real bd against it,
// and a replay runner serving output recorded from it.
package bdtest

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/jpporta/lazybd/internal/bd"
)

// MeName is the string bd writes as assignee when Me claims an Issue in the
// seeded database: the seed repository's git user.name. It must match ME_NAME
// in scripts/seed-db.sh.
const MeName = "Dana Seed"

// isolatedEnv keeps the caller's environment from redirecting bd to another
// database or overriding the seeded identity, and keeps bd from prompting or
// colouring its output. bd treats an empty variable as unset.
//
// scripts/seed-db.sh must also run on its own, so it isolates itself the same
// way: it unsets every variable emptied here and exports every other one.
// TestIsolatedEnvMatchesTheSeedScript pins the two together.
var isolatedEnv = []string{"BEADS_DIR=", "BEADS_DB=", "BEADS_ACTOR=", "BD_NON_INTERACTIVE=1", "NO_COLOR=1"}

// IsolatedExec returns a runner executing the real bd in dir (a seeded
// directory, or one with no beads database) isolated from the caller's
// environment by isolatedEnv.
func IsolatedExec(dir string) bd.Exec {
	return bd.Exec{Dir: dir, Env: isolatedEnv}
}

// NoDatabase returns an empty temporary directory, with no beads database in
// it or above it, removed when the test ends. It skips the test under -short
// or when bd is not installed.
func NoDatabase(t testing.TB) string {
	t.Helper()
	skipWithoutRealBd(t)
	return t.TempDir()
}

// Seed creates a fresh seeded database in a temporary directory removed when
// the test ends, and returns that directory. It skips the test under -short or
// when bd is not installed.
//
// Running the seed script takes many seconds, so the first Seed in a test
// binary runs it once into a template directory, and every Seed copies that
// template, git repository and .beads alike. bd keeps no absolute path in
// either, so each copy is a database of its own. TestMain removes the
// template through RemoveSeedTemplate.
func Seed(t testing.TB) string {
	t.Helper()
	skipWithoutRealBd(t)
	seedOnce.Do(func() {
		seedTemplate.dir, seedTemplate.err = os.MkdirTemp("", "lazybd-seed-template-")
		if seedTemplate.err == nil {
			_, seedTemplate.err = SeedInto(context.Background(), filepath.Join(seedTemplate.dir, "seed"))
		}
	})
	if seedTemplate.err != nil {
		t.Fatal(seedTemplate.err)
	}
	dir := filepath.Join(t.TempDir(), "seed")
	if err := copyTree(dir, filepath.Join(seedTemplate.dir, "seed")); err != nil {
		t.Fatalf("copying the seeded database: %v", err)
	}
	return dir
}

// copyTree copies the directory src to dst, which must not exist, keeping
// every file's and directory's permissions: bd warns when .beads is readable
// by others, and that warning would change its output.
func copyTree(dst, src string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		to := filepath.Join(dst, rel)
		switch {
		case d.IsDir():
			if err := os.Mkdir(to, 0o700); err != nil {
				return err
			}
			// Set after creating, so the umask does not apply.
			return os.Chmod(to, info.Mode().Perm())
		case info.Mode().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := os.WriteFile(to, data, 0o600); err != nil {
				return err
			}
			return os.Chmod(to, info.Mode().Perm())
		}
		return fmt.Errorf("copying %s: not a regular file or directory", path)
	})
}

var (
	seedOnce sync.Once
	// seedTemplate is the directory holding the seeded database Seed copies,
	// in its subdirectory "seed", or why it could not be created.
	seedTemplate struct {
		dir string
		err error
	}
)

// RemoveSeedTemplate removes the template Seed copies, if a Seed in this test
// binary created one. A package whose tests call Seed calls it from TestMain
// once its tests have run.
func RemoveSeedTemplate() {
	if seedTemplate.dir != "" {
		_ = os.RemoveAll(seedTemplate.dir)
	}
}

// skipWithoutRealBd skips the test under -short, since running the real bd is
// slow, or when bd is not installed.
func skipWithoutRealBd(t testing.TB) {
	t.Helper()
	if testing.Short() {
		t.Skip("running the real bd is slow; skipped under -short")
	}
	if _, err := exec.LookPath("bd"); err != nil {
		t.Skip("bd is not installed")
	}
}

// SeedInto runs scripts/seed-db.sh to create the seeded database in dir, which
// must not exist or be empty, and returns the resolved directory.
func SeedInto(ctx context.Context, dir string) (string, error) {
	res, err := bd.Exec{Path: "sh", Env: isolatedEnv}.Run(ctx, repoFile(seedScriptPath), dir)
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
