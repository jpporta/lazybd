// Command rerecord regenerates the bd recordings served by
// bdtest.SeededReplay: it seeds a throwaway database, runs every command in
// bdtest.RecordedCommands against it with the real bd, and writes the output.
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
	"runtime"

	"github.com/jpporta/lazybd/internal/bd/bdtest"
)

func main() {
	out := flag.String("out", defaultOut(), "file to write the recordings to")
	flag.Parse()
	if err := run(context.Background(), *out); err != nil {
		fmt.Fprintln(os.Stderr, "rerecord:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out string) error {
	tmp, err := os.MkdirTemp("", "lazybd-rerecord-")
	if err != nil {
		return fmt.Errorf("creating throwaway directory: %w", err)
	}
	defer os.RemoveAll(tmp)

	dir, err := bdtest.SeedInto(ctx, filepath.Join(tmp, "seed"))
	if err != nil {
		return err
	}
	recs, err := bdtest.Record(ctx, bdtest.SeededExec(dir), bdtest.RecordedCommands)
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

// defaultOut locates the recordings file next to the bdtest package source.
func defaultOut() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", bdtest.SeededRecordingsPath)
}
