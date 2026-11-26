// Package app is lazybd's Bubble Tea application model. It talks to beads only
// through the gateway and shapes what it shows only through the issue tree.
package app

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/beads"
	"github.com/jpporta/lazybd/internal/tree"
)

// Model is the lazybd application.
type Model struct {
	ctx     context.Context
	gateway beads.Gateway

	snapshot beads.Snapshot
	err      error
	filters  tree.Filters
}

// New returns the application reading beads through runner. ctx bounds every
// bd call the application makes.
func New(ctx context.Context, runner bd.Runner) Model {
	return Model{ctx: ctx, gateway: beads.NewGateway(runner)}
}

// snapshotLoaded carries the result of loading a snapshot.
type snapshotLoaded struct {
	snapshot beads.Snapshot
	err      error
}

// Init loads the first snapshot.
func (m Model) Init() tea.Cmd {
	return m.loadSnapshot
}

func (m Model) loadSnapshot() tea.Msg {
	snap, err := m.gateway.LoadSnapshot(m.ctx)
	return snapshotLoaded{snapshot: snap, err: err}
}

// Update applies msg to the model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case snapshotLoaded:
		m.snapshot, m.err = msg.snapshot, msg.err
	}
	return m, nil
}

// View renders the screen.
func (m Model) View() tea.View {
	if m.err != nil {
		return tea.NewView(fmt.Sprintf("Error: %v\n", m.err))
	}
	var b strings.Builder
	for _, entry := range tree.Epics(m.snapshot, m.filters) {
		if entry.NoEpic {
			fmt.Fprintf(&b, "(no epic)  %d/%d\n", entry.Closed, entry.Total)
			continue
		}
		fmt.Fprintf(&b, "%s  %s  %d/%d\n", entry.Epic.Title, entry.Epic.Status, entry.Closed, entry.Total)
	}
	return tea.NewView(b.String())
}
