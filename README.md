# lazybd

A keyboard-driven terminal dashboard for [beads](https://github.com/steveyegge/beads) (`bd`), the issue tracker built for AI coding agents.

Your agents file, claim and close beads issues all day. lazybd lets you watch that happen and step in without leaving the terminal: browse epics and their children, see who (or which agent) is working on what, and reassign, re-prioritise or close issues with a single key.

```
/seed-a
▹ ○ seed-a  P1  …│▸ ◐ seed-a.1  P2  Dana Seed         │ Collapse address and payment steps
  ✓ seed-b  P3  …│  ○ seed-a.2  P2  unassigned  ›     │ seed-a.1  in_progress  Dana Seed
  (no epic)  0/2…│  ✓ seed-a.3  P2  unassigned        │
                 │  ✓ seed-a.4  P2  unassigned  ›     │ Details
                 │                                    │ Priority      P2
                 │                                    │ Type          task
                 │                                    │ Created       2026-12-08 02:04 UTC
                 │                                    │ Updated       2026-12-08 02:04 UTC
lazybd-seed                                                                    loaded 23:04:26
```

<sub>The three-column `miller` layout. lazybd also has a `single` view and a two-column `panel` view.</sub>

## Features

- **Tree navigation.** Top-level epics, their children and their children's children, plus a bucket for issues that belong to no epic. Each row shows status, priority, assignee and progress (`2/7` closed).
- **Detail pages** rendered as Markdown, either full screen or in a column beside the listing.
- **Quick edits.** Assign to yourself, pick an assignee (people and Claude Code agents), set status or priority, close or reopen.
- **Filters.** Free-text search by id and title, ready issues only, issues assigned to you only, one status only, or include closed issues.
- **Agent-aware.** Assignees whose names match a Claude Code agent definition (`~/.claude/agents`, `.claude/agents`) are highlighted as agents and offered in the assignee picker.
- **Copy actions.** Copy an issue's id, or any text built from a template such as `/implement-spec {id}`, ready to paste into an agent session.
- **Live.** Reloads every few seconds, so issues your agents change show up on their own.
- **Configurable.** Every key, colour, layout setting and copy action lives in one TOML file.

## Requirements

- [beads](https://github.com/steveyegge/beads) (`bd`) on your `PATH`. lazybd is developed against bd 1.3.4.
- Go 1.27 or later to build it.
- A clipboard command for the copy actions: `pbcopy` (the default, macOS), `wl-copy`, `xclip`, etc.

## Install

```bash
go install github.com/jpporta/lazybd@latest
```

## Usage

Run it anywhere inside a repository that has a beads database:

```bash
cd my-project
lazybd
```

lazybd finds the database the same way `bd` does from that directory. Press `?` at any time for the full list of keys.

### Default keys

| Key | Action |
| --- | --- |
| `j` / `k` | Move down / up (or scroll the detail page) |
| `gg` / `G` | First / last row |
| `ctrl+d` / `ctrl+u` | Half a page down / up |
| `l` | Drill into the row under the cursor |
| `h` / `-` | Go up one level |
| `enter` | Open the detail page |
| `J` / `K` | Scroll the detail column beside the listing |
| `esc` | Close an overlay or clear the text filter |
| `a` | Assign to me, or unassign if already mine |
| `A` | Pick an assignee |
| `t` | Set status |
| `p` | Set priority |
| `d` | Close, or reopen a closed issue |
| `/` | Filter by id and title |
| `e` | Only ready issues |
| `m` | Only issues assigned to me |
| `f` | Only one status |
| `c` | Show or hide closed issues |
| `y` | Copy the issue id |
| `Y` | Copy `/implement-spec <id>` |
| `r` | Refresh now |
| `R` | Reload the config file |
| `?` | Help |
| `q` | Quit |

## Configuration

lazybd reads `$XDG_CONFIG_HOME/lazybd/config.toml`, or `~/.config/lazybd/config.toml` when `XDG_CONFIG_HOME` is unset. Every setting is optional, and a mistake never stops lazybd from starting: the setting keeps its default and lazybd shows a warning.

The easiest way to start is to dump the fully commented default file:

```bash
mkdir -p ~/.config/lazybd
lazybd --default-config > ~/.config/lazybd/config.toml
```

A small example:

```toml
refresh_interval = "5s"
clipboard = ["wl-copy"]
layout = "miller"          # "single", "panel" or "miller"
detail_position = "right"  # panel layout only
detail_width = 45          # percent of the screen

[startup]
ready = true               # launch showing only ready issues

[keys]
quit = ["q", "ctrl+q"]

# Add a copy action of your own.
[[copy]]
name = "branch"
keys = ["b"]
template = "{type}/{id}"

[colors.status]
in_progress = "#ffaf00"
```

Templates can use `{id}`, `{title}`, `{status}`, `{type}`, `{priority}`, `{assignee}` and `{parent}`. Press `R` inside lazybd to reload the file without restarting.

## How it works

lazybd talks to beads only through the `bd` CLI: it reads with `bd … --json` and writes with ordinary `bd` commands. It never opens the database under `.beads/` directly, so it keeps working across beads storage changes and never fights your agents for database locks. Because there is no push channel, it polls (every 3 seconds by default) and re-queries after its own writes. See [docs/adr/0001](docs/adr/0001-all-access-through-the-bd-cli.md) for the reasoning.

Assigning an issue to an agent sets bd's plain assignee field, since beads has no separate agent field.

## Development

```bash
go build ./...            # build
scripts/check.sh          # lint + short tests (also the pre-commit hook)
go test ./...             # full suite, runs the real bd (about a minute)
scripts/seed-db.sh        # create a throwaway seeded beads database to play with
scripts/screen.sh [KEY…]  # print lazybd's screen after launch and after each key (needs tmux)
```

Tests drive the whole application the way a user does and replay `bd` output recorded from the seeded database, so most of the suite runs without `bd` installed. [AGENTS.md](AGENTS.md) describes the module layout and testing conventions, [CODING_STANDARDS.md](CODING_STANDARDS.md) the code style, and [GLOSSARY.md](GLOSSARY.md) the vocabulary used throughout the code.

## Acknowledgements

Built on [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss) and [Glamour](https://github.com/charmbracelet/glamour). Inspired by [lazygit](https://github.com/jesseduffield/lazygit).

## License

[MIT](LICENSE)
