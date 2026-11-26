// Package app is lazybd's Bubble Tea application model. It talks to beads only
// through the gateway and shapes what it shows only through the issue tree.
package app

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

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
	// selected is the index of the selected Epics pane entry.
	selected int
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
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "j", "down":
			// The outer max keeps the selection on the first entry while
			// the Epics pane is empty, as it is before the snapshot loads.
			m.selected = max(min(m.selected+1, len(m.epics())-1), 0)
		case "k", "up":
			m.selected = max(m.selected-1, 0)
		}
	}
	return m, nil
}

// epics returns the Epics pane's entries under the active filters.
func (m Model) epics() []tree.EpicEntry {
	return tree.Epics(m.snapshot, m.filters)
}

// View renders the screen.
func (m Model) View() tea.View {
	if m.err != nil {
		return tea.NewView(fmt.Sprintf("Error: %v\n", m.err))
	}
	var b strings.Builder
	b.WriteString(headingStyle.Render("Epics") + "\n")
	for i, entry := range m.epics() {
		marker, style := "  ", lipgloss.NewStyle()
		if i == m.selected {
			marker, style = "▸ ", selectedStyle
		}
		b.WriteString(style.Render(marker+epicLine(entry)) + "\n")
	}
	return tea.NewView(b.String())
}

var (
	headingStyle  = lipgloss.NewStyle().Bold(true)
	selectedStyle = lipgloss.NewStyle().Bold(true).Reverse(true)
)

// epicLine renders one Epics pane entry: title, status and how many of its
// descendants are Closed out of the total.
func epicLine(entry tree.EpicEntry) string {
	if entry.NoEpic {
		return fmt.Sprintf("(no epic)  %d/%d", entry.Closed, entry.Total)
	}
	return fmt.Sprintf("%s  %s  %d/%d", entry.Epic.Title, entry.Epic.Status, entry.Closed, entry.Total)
}
