// Command rerecord regenerates the bd recordings served by
// bdtest.SeededReplay and bdtest.NoDatabaseReplay: it seeds a throwaway
// database and runs every command in bdtest.RecordedCommands against it with
// the real bd, runs every command in bdtest.NoDatabaseCommands in a throwaway
// directory with no database, and writes the output.
//
// Usage, from the repository root:
//
//	go run ./internal/bd/bdtest/rerecord
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func main() {
	out := flag.String("out", bdtest.SeededRecordingsFile(), "file to write the seeded database's recordings to")
	noDatabaseOut := flag.String("no-database-out", bdtest.NoDatabaseRecordingsFile(), "file to write the recordings taken with no database to")
	flag.Parse()
	if err := run(context.Background(), *out, *noDatabaseOut); err != nil {
		fmt.Fprintln(os.Stderr, "rerecord:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out, noDatabaseOut string) error {
	tmp, err := os.MkdirTemp("", "lazybd-rerecord-")
	if err != nil {
		return fmt.Errorf("creating throwaway directory: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }() // best-effort cleanup of a temp dir

	dir, err := bdtest.SeedInto(ctx, filepath.Join(tmp, "seed"))
	if err != nil {
		return err
	}
	if err := record(ctx, bdtest.IsolatedExec(dir), bdtest.RecordedCommands, out); err != nil {
		return err
	}

	empty := filepath.Join(tmp, "no-database")
	if err := os.Mkdir(empty, 0o755); err != nil {
		return fmt.Errorf("creating directory with no database: %w", err)
	}
	return record(ctx, bdtest.IsolatedExec(empty), bdtest.NoDatabaseCommands, noDatabaseOut)
}

// record runs commands through runner and writes what they produced to out.
func record(ctx context.Context, runner bd.Runner, commands [][]string, out string) error {
	recs, err := bdtest.Record(ctx, runner, commands)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(recs, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding recordings: %w", err)
	}
	if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("writing recordings: %w", err)
	}
	fmt.Printf("wrote %d recordings to %s\n", len(recs), out)
	return nil
}
