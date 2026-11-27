// Package app is lazybd's Bubble Tea application model. It talks to beads only
// through the gateway and shapes what it shows only through the issue tree.
package app

import (
	"context"
	"errors"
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
	focus    focus
	// selectedEpic is the index of the selected Epics pane entry.
	selectedEpic int
	// selectedIssue is the index of the selected Issues pane row.
	selectedIssue int
	// pendingG is set by a g press, so that a second g completes gg.
	pendingG bool
	// width and height are the terminal's size in columns and rows.
	width, height int
	// overlay is the view open on top of the panes, or nil when none is.
	overlay overlay
	// detail is what the detail pane shows.
	detail detailState
	// markdown renders markdown at the detail pane's current width.
	markdown markdownRenderer
}

// focus is the pane that j and k act on.
type focus int

const (
	epicsPane focus = iota
	issuesPane
	detailPane
)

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
	case detailLoaded:
		m = m.showDetail(msg)
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m = m.layoutDetail()
	case tea.KeyPressMsg:
		// ctrl+c quits even from an overlay.
		if m.overlay != nil && msg.String() != "ctrl+c" {
			return m.updateOverlay(msg)
		}
		gg := m.pendingG && msg.String() == "g"
		m.pendingG = msg.String() == "g" && !gg
		if next, handled := m.detailKey(msg.String(), gg); handled {
			return next, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "h":
			m.focus = max(m.focus-1, epicsPane)
		case "l":
			m.focus = min(m.focus+1, detailPane)
		case "j":
			m = m.move(+1)
		case "k":
			m = m.move(-1)
		case "g":
			if gg {
				m = m.moveTo(0)
			}
		case "G":
			m = m.moveTo(m.paneLength() - 1)
		case "ctrl+d":
			m = m.move(m.halfPage())
		case "ctrl+u":
			m = m.move(-m.halfPage())
		case "?":
			m.overlay = helpOverlay{}
		}
	}
	return m.followSelection()
}

// move moves the selection in the list pane by delta, staying within the
// pane.
func (m Model) move(delta int) Model {
	_, selected := m.list()
	return m.moveTo(*selected + delta)
}

// moveTo selects the entry at index in the list pane, or the nearest end when
// index is outside it. A new Epics pane selection starts the Issues pane at
// its first row.
func (m Model) moveTo(index int) Model {
	epic := m.selectedEpic
	ids, selected := m.list()
	// The outer max keeps the selection on the first entry while the pane is
	// empty, as it is before the snapshot loads.
	*selected = max(min(index, len(ids)-1), 0)
	if m.selectedEpic != epic {
		m.selectedIssue = 0
	}
	return m
}

// list returns the list pane the selection is in, which is the Epics pane
// while it is focused and the Issues pane otherwise: for each of its entries
// the id of the Issue whose detail it shows, "" for "(no epic)", and a
// pointer to its selected index.
func (m *Model) list() (ids []string, selected *int) {
	if m.focus == epicsPane {
		for _, entry := range m.epics() {
			ids = append(ids, entry.Epic.ID)
		}
		return ids, &m.selectedEpic
	}
	for _, row := range m.issues() {
		ids = append(ids, row.Issue.ID)
	}
	return ids, &m.selectedIssue
}

// paneLength returns the number of entries in the list pane.
func (m Model) paneLength() int {
	ids, _ := m.list()
	return len(ids)
}

// paneRows returns how many rows a pane shows below its heading: the
// terminal's height less the pane's top border, heading and bottom border.
// Until the terminal reports its size, that is the height of a terminal
// defaultHeight rows tall. It is at least one row.
func (m Model) paneRows() int {
	height := m.height
	if height == 0 {
		height = defaultHeight
	}
	return max(height-3, 1)
}

// halfPage returns half the rows a pane shows, and at least one.
func (m Model) halfPage() int {
	return max(m.paneRows()/2, 1)
}

// epics returns the Epics pane's entries.
func (m Model) epics() []tree.EpicEntry {
	return tree.Epics(m.snapshot)
}

// issues returns the Issues pane's rows for the selected Epics pane entry.
func (m Model) issues() []tree.Row {
	epics := m.epics()
	if m.selectedEpic >= len(epics) {
		return nil
	}
	return tree.Issues(m.snapshot, epics[m.selectedEpic])
}

// View renders the screen.
func (m Model) View() tea.View {
	switch {
	case m.overlay != nil:
		return tea.NewView(m.overlay.view())
	case errors.Is(m.err, bd.ErrNotRunnable):
		return tea.NewView(errorScreen("lazybd could not run bd.",
			"Install beads (https://github.com/gastownhall/beads) and check that bd is on your PATH, then start lazybd again.",
			m.err))
	case errors.Is(m.err, beads.ErrNoDatabase):
		return tea.NewView(errorScreen("No beads database found from this directory.",
			"Run bd init here to create one, or start lazybd inside a repository that uses beads.",
			m.err))
	case m.err != nil:
		return tea.NewView(fmt.Sprintf("Error: %v\n", m.err))
	}
	epics := m.epics()
	epicLines := make([]string, 0, len(epics))
	for i, entry := range epics {
		marker, style := rowMarker(i == m.selectedEpic)
		epicLines = append(epicLines, style.Render(marker+epicLine(entry)))
	}

	rows := m.issues()
	issueLines := make([]string, 0, len(rows))
	for i, row := range rows {
		marker, style := rowMarker(i == m.selectedIssue)
		issueLines = append(issueLines, style.Render(marker)+issueLine(row, style))
	}

	// The panes are as tall as the longest one, so their borders line up: a
	// heading line, the rows, and the top and bottom borders.
	height := 1 + max(len(epicLines), len(issueLines), m.detailShown()) + 2
	if m.detail.zoomed {
		return tea.NewView(m.detailView(m.paneRows()+3) + "\n")
	}
	return tea.NewView(lipgloss.JoinHorizontal(lipgloss.Top,
		pane("Epics", epicLines, height, m.focus == epicsPane),
		pane("Issues", issueLines, height, m.focus == issuesPane),
		m.detailView(height),
	) + "\n")
}

// rowMarker returns the marker that starts a pane row and the style the row is
// drawn in: the selected row is marked and highlighted.
func rowMarker(selected bool) (marker string, style lipgloss.Style) {
	if selected {
		return "▸ ", selectedStyle
	}
	return "  ", lipgloss.NewStyle()
}

// pane renders a bordered pane: heading above lines, height lines tall
// including its borders. The focused pane has a heavy border.
func pane(heading string, lines []string, height int, focused bool) string {
	style := paneStyle
	if focused {
		style = focusedPaneStyle
	}
	content := headingStyle.Render(heading) + "\n" + strings.Join(lines, "\n")
	return style.Height(height).Render(content)
}

// errorScreen renders a screen shown instead of the panes when lazybd cannot
// show anything: what went wrong, how to fix it, bd's error and how to quit.
func errorScreen(problem, fix string, err error) string {
	return fmt.Sprintf("%s\n\n%s\n\n%v\n\nq quit\n", headingStyle.Render(problem), fix, err)
}

var (
	headingStyle     = lipgloss.NewStyle().Bold(true)
	selectedStyle    = lipgloss.NewStyle().Bold(true).Reverse(true)
	unassignedStyle  = lipgloss.NewStyle().Faint(true).Italic(true)
	paneStyle        = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	focusedPaneStyle = lipgloss.NewStyle().Border(lipgloss.ThickBorder()).Padding(0, 1)
)

// statusColours gives each of beads' built-in statuses its own colour, from
// the terminal's 16-colour palette so it follows the user's theme. A custom
// status is drawn in the default colour.
var statusColours = map[string]string{
	"open":        "4",  // blue
	"in_progress": "3",  // yellow
	"blocked":     "1",  // red
	"deferred":    "5",  // magenta
	"closed":      "2",  // green
	"pinned":      "6",  // cyan
	"hooked":      "13", // bright magenta
}

// issueLine renders one Issues pane row, indented by its depth: status
// symbol, id, title, priority and Assignee, with every part styled from base.
func issueLine(row tree.Row, base lipgloss.Style) string {
	issue := row.Issue
	symbol := issue.StatusIcon
	if symbol == "" {
		symbol = "?"
	}
	return base.Render(strings.Repeat("  ", row.Depth)) +
		statusStyle(issue.Status, base).Render(symbol) +
		base.Render(fmt.Sprintf(" %s  %s  P%d  ", issue.ID, issue.Title, issue.Priority)) +
		assigneeText(issue.Assignee, base)
}

// statusStyle returns base in status's colour, or base itself for a custom
// status.
func statusStyle(status string, base lipgloss.Style) lipgloss.Style {
	if colour, ok := statusColours[status]; ok {
		return base.Foreground(lipgloss.Color(colour))
	}
	return base
}

// assigneeText renders assignee in base, or "unassigned", set apart from a
// name, when there is none.
func assigneeText(assignee string, base lipgloss.Style) string {
	if assignee == "" {
		return base.Inherit(unassignedStyle).Render("unassigned")
	}
	return base.Render(assignee)
}

// epicLine renders one Epics pane entry: title, status and how many of its
// descendants are Closed out of the total.
func epicLine(entry tree.EpicEntry) string {
	if entry.NoEpic {
		return fmt.Sprintf("(no epic)  %d/%d", entry.Closed, entry.Total)
	}
	return fmt.Sprintf("%s  %s  %d/%d", entry.Epic.Title, entry.Epic.Status, entry.Closed, entry.Total)
}
