// Command lazybd is a terminal dashboard over beads (bd) for the repository
// it is launched in, from its root or any subdirectory.
//
// Install with:
//
//	go install github.com/jpporta/lazybd@latest
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/app"
	"github.com/jpporta/lazybd/internal/bd"
)

// refreshEvery is how often lazybd reloads the snapshot on its own.
const refreshEvery = 3 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// An empty Dir runs bd in the launch directory, so bd finds the
	// repository's database from there as it does on the command line.
	model := app.New(ctx, bd.Exec{}, pbcopy(ctx), time.Now, refreshEvery, agentDirs(ctx)...)
	if _, err := tea.NewProgram(model, tea.WithContext(ctx)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "lazybd:", err)
		os.Exit(1)
	}
}

// pbcopy returns the clipboard lazybd copies to: macOS's, through pbcopy.
func pbcopy(ctx context.Context) app.Clipboard {
	return func(text string) error {
		cmd := exec.CommandContext(ctx, "pbcopy")
		cmd.Stdin = strings.NewReader(text)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("pbcopy: %w %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
}

// agentDirs returns the Claude Code agent definition directories the agent
// catalogue is read from: the user-level one, under $CLAUDE_CONFIG_DIR or
// else ~/.claude, then the repository-level one, under the root of the git
// repository lazybd is launched in, or else the launch directory.
func agentDirs(ctx context.Context) []string {
	var dirs []string
	if config := os.Getenv("CLAUDE_CONFIG_DIR"); config != "" {
		dirs = append(dirs, filepath.Join(config, "agents"))
	} else if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".claude", "agents"))
	}
	root := "."
	if out, err := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel").Output(); err == nil {
		root = strings.TrimSpace(string(out))
	}
	return append(dirs, filepath.Join(root, ".claude", "agents"))
}
