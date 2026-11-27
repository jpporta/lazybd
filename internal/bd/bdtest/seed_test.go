package bdtest_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func TestMain(m *testing.M) {
	code := m.Run()
	bdtest.RemoveSeedTemplate()
	os.Exit(code)
}

// Seed copies one seeded database; each copy must be a database of its own,
// which bd finds inside the copy and whose writes no other copy sees.
func TestEachSeedIsADatabaseOfItsOwn(t *testing.T) {
	first, second := bdtest.Seed(t), bdtest.Seed(t)
	ctx := context.Background()
	run := func(dir string, args ...string) string {
		t.Helper()
		res, err := bdtest.IsolatedExec(dir).Run(ctx, args...)
		if err != nil || res.ExitCode != 0 {
			t.Fatalf("bd %s in %s: %v %s", strings.Join(args, " "), dir, err, res.Stderr)
		}
		return string(res.Stdout)
	}

	for _, dir := range []string{first, second} {
		if got := run(dir, "where"); !strings.Contains(got, dir+"/.beads") {
			t.Errorf("bd where in %s says %q, want the database in that directory", dir, got)
		}
	}

	run(first, "update", "seed-d", "--title", "Changed in the first copy")

	if got := run(second, "show", "seed-d", "--json"); strings.Contains(got, "Changed in the first copy") {
		t.Errorf("a write in one seeded copy shows in another:\n%s", got)
	}
	if got := run(first, "show", "seed-d", "--json"); !strings.Contains(got, "Changed in the first copy") {
		t.Errorf("the write in the first seeded copy does not show there:\n%s", got)
	}
}
