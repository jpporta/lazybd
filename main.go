// Command lazybd is a terminal dashboard over beads (bd) for the repository
// it is launched in, from its root or any subdirectory.
//
// Install with:
//
//	go install github.com/jpporta/lazybd@latest
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/app"
	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/config"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs lazybd with the command-line arguments args and returns its exit
// code. --default-config prints the default config file to stdout and
// returns before anything runs bd.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("lazybd", flag.ContinueOnError)
	flags.SetOutput(stderr)
	defaultConfig := flags.Bool("default-config", false, "print the default config file, with every setting explained, and exit")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *defaultConfig {
		if _, err := io.WriteString(stdout, config.DefaultFile()); err != nil {
			_, _ = fmt.Fprintln(stderr, "lazybd:", err)
			return 1
		}
		return 0
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// An empty Dir runs bd in the launch directory, so bd finds the
	// repository's database from there as it does on the command line.
	model := app.New(ctx, bd.Exec{}, pbcopy(ctx), app.SystemClock{}, configFile(configPath()), agentDirs(ctx)...)
	if _, err := tea.NewProgram(model, tea.WithContext(ctx)).Run(); err != nil {
		_, _ = fmt.Fprintln(stderr, "lazybd:", err)
		return 1
	}
	return 0
}

// configPath returns where lazybd's config file is:
// $XDG_CONFIG_HOME/lazybd/config.toml, or ~/.config/lazybd/config.toml when
// XDG_CONFIG_HOME is unset, or "" when neither can be found.
func configPath() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "lazybd", config.FileName)
}

// configFile returns the config source reading the file at path. No file
// there, or no path, is no config file.
func configFile(path string) config.Source {
	return func() (string, bool, error) {
		if path == "" {
			return "", false, nil
		}
		text, err := os.ReadFile(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return "", false, nil
		case err != nil:
			// The error names the path and what went wrong.
			return "", true, err
		}
		return string(text), true, nil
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
