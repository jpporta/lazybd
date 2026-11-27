# Agent Instructions

Task tracking uses bd (beads); the SessionStart hook loads its workflow context via `bd prime`. Shell aliases may add `-i` to `cp`/`mv`/`rm`, so pass `-f`.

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

- Modules: `internal/bd` (runner seam), `internal/beads` (gateway: every bd flag and all JSON decoding), `internal/tree` (pure logic from a snapshot to the listings lazybd shows), `internal/app` (the Bubble Tea model, which talks only to the gateway and the tree).
- Application tests in `internal/app` drive lazybd as a user does: `launch` builds the whole application with only the runner substituted, `press` sends keys, and tests assert only on `screen()` text and the replay runner's `Calls()`. Follow that pattern rather than reaching into the model.

- Every bd access from application code goes through the `bd.Runner` seam in `internal/bd` (docs/adr/0001). Test seeding is the exception: it runs `scripts/seed-db.sh`. Tests substitute `bdtest.SeededReplay(t)`, which serves output recorded from the seeded database and fails the test on any bd command it has no recording for.
- A test needing a new bd command adds it to `bdtest.RecordedCommands` (or, for a directory with no beads database, `bdtest.NoDatabaseCommands`, served by `bdtest.NoDatabaseReplay(t)`) and reruns `rerecord`. Never edit the files in `recordings/` by hand. Rerecording an unchanged seed must leave the file unchanged: recordings fix every timestamp, revision and comment id, and list Issues in id order, so code must not depend on bd's times or output order.
- Changing the shapes in `scripts/seed-db.sh` also means rerunning `rerecord`. Me in the seeded database is `bdtest.MeName`, which must match `ME_NAME` in the script.
- The seeded database always lives in a throwaway directory with its own git repository and `.beads`; never point the seed script or a test at this repository's `.beads`.
- Tests that write through bd use `bdtest.Seed(t)` for a fresh database and `bdtest.IsolatedExec(dir)` to run the real bd there.

<!-- BEGIN BEADS INTEGRATION v:1 profile:minimal hash:1105d646 -->
## Beads Issue Tracker

This project uses **bd (beads)** for issue tracking. Run `bd prime` to see full workflow context and commands.

### Quick Reference

```bash
bd ready              # Find available work
bd show <id>          # View issue details
bd update <id> --claim  # Claim work
bd close <id>         # Complete work
```

### Rules

- Use `bd` for ALL task tracking — do NOT use TodoWrite, TaskCreate, or markdown TODO lists
- Run `bd prime` for detailed command reference and session close protocol
- Use `bd remember` for persistent knowledge — do NOT use MEMORY.md files

**Architecture in one line:** issues live in a local Dolt DB; sync uses `refs/dolt/data` on your git remote; `.beads/issues.jsonl` is a passive export. See https://github.com/gastownhall/beads/blob/main/docs/core-concepts/sync-concepts.md for details and anti-patterns.

## Agent Context Profiles

The managed Beads block is task-tracking guidance, not permission to override repository, user, or orchestrator instructions.

- **Conservative (default)**: Use `bd` for task tracking. Do not run git commits, git pushes, or Dolt remote sync unless explicitly asked. At handoff, report changed files, validation, and suggested next commands.
- **Minimal**: Keep tool instruction files as pointers to `bd prime`; use the same conservative git policy unless active instructions say otherwise.
- **Team-maintainer**: Only when the repository explicitly opts in, agents may close beads, run quality gates, commit, and push as part of session close. A current "do not commit" or "do not push" instruction still wins.

## Session Completion

This protocol applies when ending a Beads implementation workflow. It is subordinate to explicit user, repository, and orchestrator instructions.

1. **File issues for remaining work** - Create beads for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **Handle git/sync by active profile**:
   ```bash
   # Conservative/minimal/default: report status and proposed commands; wait for approval.
   git status

   # Team-maintainer opt-in only, unless current instructions forbid it:
   git pull --rebase
   git push
   git status
   ```
5. **Hand off** - Summarize changes, validation, issue status, and any blocked sync/commit/push step

**Critical rules:**
- Explicit user or orchestrator instructions override this Beads block.
- Do not commit or push without clear authority from the active profile or the current user request.
- If a required sync or push is blocked, stop and report the exact command and error.
<!-- END BEADS INTEGRATION -->
