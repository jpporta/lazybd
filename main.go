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
	"os/signal"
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
	model := app.New(ctx, bd.Exec{}, time.Now, refreshEvery)
	if _, err := tea.NewProgram(model, tea.WithContext(ctx)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "lazybd:", err)
		os.Exit(1)
	}
}
