package app

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// actedOn returns the id of the Issue under the cursor, which actions
// change, and false on the No-epic Issues entry or an empty listing, where
// there is no Issue to act on.
func (m Model) actedOn() (string, bool) {
	entry, ok := m.cursorEntry()
	if !ok || entry.NoEpic {
		return "", false
	}
	return entry.Issue.ID, true
}

// openStatusSetter opens the status menu for the Issue under the cursor,
// its cursor on the Issue's status. Picking a status sets it at once.
func (m Model) openStatusSetter() Model {
	id, ok := m.actedOn()
	if !ok {
		return m
	}
	entry, _ := m.cursorEntry()
	menu := statusMenu{title: "Set the status of " + id, statuses: m.snapshot.Statuses, pick: func(status string) tea.Cmd {
		return m.write(fmt.Sprintf("%s status set to %s", id, status), func(ctx context.Context) error {
			return m.gateway.SetStatus(ctx, id, status)
		})
	}}
	m.overlay = menu.at(entry.Issue.Status)
	return m
}

// openPriorityPrompt asks for the priority of the Issue under the cursor.
func (m Model) openPriorityPrompt() Model {
	if id, ok := m.actedOn(); ok {
		m.overlay = priorityPrompt{id: id, set: func(priority int) tea.Cmd {
			return m.write(fmt.Sprintf("%s priority set to P%d", id, priority), func(ctx context.Context) error {
				return m.gateway.SetPriority(ctx, id, priority)
			})
		}}
	}
	return m
}

// priorityPrompt asks for the priority of the Issue with id. A digit from 0
// to 4 sets it at once; any other key closes the prompt with nothing set.
type priorityPrompt struct {
	id  string
	set func(priority int) tea.Cmd
}

func (p priorityPrompt) update(k press, _ size) (overlay, tea.Cmd) {
	if len(k.key) == 1 && k.key[0] >= '0' && k.key[0] <= '4' {
		return nil, p.set(int(k.key[0] - '0'))
	}
	return nil, nil
}

func (p priorityPrompt) view(sz size) string {
	inner := max(sz.width-boxStyle.GetHorizontalFrameSize(), 1)
	lines := wrap(fmt.Sprintf("Priority of %s: 0-4, 0 most urgent", p.id), inner)
	lines = append(renderLines(headingStyle, lines), ansi.Truncate("Esc cancels", inner, "…"))
	return boxStyle.MaxWidth(sz.width).Render(strings.Join(lines, "\n"))
}
