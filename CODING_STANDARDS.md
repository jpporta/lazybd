# Coding Standards

Read at review time. Mechanical rules (formatting, imports, vet, staticcheck, unchecked errors) are enforced by `scripts/check.sh` via golangci-lint (`.golangci.yml`); a reviewer skips them. This file holds the judgement calls.

## Baseline: community Go style

Follow, in order of precedence when they disagree:

1. [Effective Go](https://go.dev/doc/effective_go)
2. [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments): the checklist the Go team uses in review (naming, error strings, receiver names, interfaces at the consumer, `context.Context` first, no panics for normal errors).
3. [Google Go Style Guide](https://google.github.io/styleguide/go/) (guide, decisions, best practices): clarity over cleverness, least mechanism, consistency with surrounding code.

A rule in this file or in `AGENTS.md` overrides the baseline.

## Project rules

- **Glossary terms.** Names, comments, test names and screen text use the terms in `GLOSSARY.md` (Top-level Epic, No-epic Issue, Closed, Me, ...). A synonym for a glossary term is a finding.
- **Build to the ticket.** Code serves the current ticket's acceptance criteria. Fields, parameters, key bindings or options that only a later ticket needs arrive with that ticket.
- **One reason per module.** `internal/beads` owns every bd flag and all JSON decoding; `internal/tree` is pure logic from a snapshot to what the panes list; `internal/app` renders and handles keys and talks only to the gateway and the tree. Logic in the wrong module is a finding.
- **User-style tests.** Application behaviour is tested through `internal/app` with only the runner substituted, asserting on screen text and bd commands issued (see `AGENTS.md`). A test that reaches into model state needs a comment saying why the screen and calls cannot show it.
- **Determinism.** Lists the user sees have an explicit order; code never relies on bd's output order or timestamps.
