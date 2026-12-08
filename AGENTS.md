# Agent Instructions

Task tracking uses bd (beads); Claude's SessionStart hook loads its workflow context via `bd prime`, and any other agent runs `bd prime` before touching issues. Shell aliases may add `-i` to `cp`/`mv`/`rm`, so pass `-f`.

## Build & Test

Go module `github.com/jpporta/lazybd`, built against bd 1.3.4 on macOS. Run from the repository root:

```bash
go build ./...                          # build
scripts/check.sh                        # lint (golangci-lint, pinned in go.mod) + short tests; the pre-commit hook runs it
go test -short ./...                    # inner loop: skips tests that run the real bd
go test ./...                           # full suite, about a minute; run once before handing back
scripts/screen.sh [-C DIR] [KEY...]     # print lazybd's screen after launch and after each key (tmux)
scripts/seed-db.sh [DIR]                # create the seeded beads database in DIR (default: a new temp dir)
go run ./internal/bd/bdtest/rerecord    # regenerate internal/bd/bdtest/recordings/ (seeded.json, no-database.json)
go install .                            # install the lazybd binary
```

- Modules: `internal/bd` (runner seam), `internal/beads` (gateway: every bd flag and all JSON decoding), `internal/tree` (pure logic from a snapshot to the listings lazybd shows), `internal/agents` (the agent catalogue: Agent names read from the agent definition directories `main.go` passes in), `internal/config` (the config file: settings, defaults, parsing into a Config with Warnings, the default file), `internal/app` (the Bubble Tea model, which talks only to the gateway, the tree and the config, and runs the clipboard command through `os/exec` in `RunClipboard`).
- Application tests in `internal/app` drive lazybd as a user does: `launch` builds the whole application with only the runner substituted, `press` sends keys, and tests assert only on `screen()` text and the replay runner's `Calls()`. Follow that pattern rather than reaching into the model. Once a test calls `resize`, `screen()` fails it when the screen is taller or wider than that terminal.

- Every bd access from application code goes through the `bd.Runner` seam in `internal/bd` (docs/adr/0001). Test seeding is the exception: it runs `scripts/seed-db.sh`. Tests substitute `bdtest.SeededReplay(t)`, which serves output recorded from the seeded database and fails the test on any bd command it has no recording for.
- A test needing a new bd command adds it to `bdtest.RecordedCommands` (or, for a directory with no beads database, `bdtest.NoDatabaseCommands`, served by `bdtest.NoDatabaseReplay(t)`) and reruns `rerecord`. Never edit the files in `recordings/` by hand. Rerecording an unchanged seed must leave the file unchanged: recordings fix every timestamp, revision and comment id, and list Issues in id order, so code must not depend on bd's times or output order. `scripts/check.sh` enforces the order half: it reruns the short tests with `BDTEST_REVERSE_ORDER=1`, which reverses every JSON array the replay serves.
- Changing the shapes in `scripts/seed-db.sh` also means rerunning `rerecord`. Me in the seeded database is `bdtest.MeName`, which must match `ME_NAME` in the script.
- The seeded database always lives in a throwaway directory with its own git repository and `.beads`; never point the seed script or a test at this repository's `.beads`.
- Tests that write through bd use `bdtest.Seed(t)` for a fresh database and `bdtest.IsolatedExec(dir)` to run the real bd there.
