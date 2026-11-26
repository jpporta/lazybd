# All access to beads goes through the bd CLI

lazybd reads by running `bd ... --json` and writes by running ordinary `bd` commands; it never opens the embedded Dolt database under `.beads/` and does not use `bd serve`. The CLI is beads' supported interface, so lazybd survives storage changes and cannot contend for Dolt locks with the agents working in the same repository, at the cost of roughly 0.36s per call (measured on bd 1.3.4).

## Consequences

- There is no push channel, so lazybd polls every few seconds and re-queries after its own writes. Watching files under `.beads/` is not an option: bd's read commands also modify them. `bd events tail` would give incremental changes but requires enabling `events-journal` in each repository's config, which lazybd does not do.
- An Agent is stored as a plain assignee name, because beads has no separate agent field. Anything that routes work by an `agent:<name>` label will not see assignments made in lazybd.
