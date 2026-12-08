package app

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// openStatusSetter opens the status menu for the Issue under the cursor,
// its cursor on the Issue's status. Picking a status sets it at once.
func (m Model) openStatusSetter() Model {
	issue, ok := m.actedOn()
	if !ok {
		return m
	}
	id := issue.ID
	menu := statusMenu{title: "Set the status of " + id, statuses: m.snapshot.Statuses, th: m.theme(), pick: func(status string) tea.Cmd {
		return m.write(fmt.Sprintf("%s status set to %s", id, status), func(ctx context.Context) error {
			return m.gateway.SetStatus(ctx, id, status)
		})
	}}
	m.overlay = menu.at(issue.Status)
	return m
}

// openPriorityPrompt asks for the priority of the Issue under the cursor.
func (m Model) openPriorityPrompt() Model {
	if issue, ok := m.actedOn(); ok {
		id := issue.ID
		m.overlay = priorityPrompt{id: id, th: m.theme(), set: func(priority int) tea.Cmd {
			return m.write(fmt.Sprintf("%s priority set to %s", id, priorityLabel(priority)), func(ctx context.Context) error {
				return m.gateway.SetPriority(ctx, id, priority)
			})
		}}
	}
	return m
}

// priorityPrompt asks for the priority of the Issue with id. A digit from 0
// to 4 sets it at once; any other key closes the prompt with nothing set.
type priorityPrompt struct {
	id string
	// th is the theme the prompt is drawn in.
	th  theme
	set func(priority int) tea.Cmd
}

func (p priorityPrompt) update(k press, _ size) (overlay, tea.Cmd) {
	if len(k.key) == 1 && k.key[0] >= '0' && k.key[0] <= '4' {
		return nil, p.set(int(k.key[0] - '0'))
	}
	return nil, nil
}

func (p priorityPrompt) view(sz size) string {
	lines := renderLines(p.th.heading, wrap(fmt.Sprintf("Priority of %s: 0-4, 0 most urgent", p.id), innerWidth(sz)))
	return p.th.boxed(sz, append(lines, "Esc cancels")...)
}
