package app

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/beads"
)

// message is a short report shown above the status line until the next key
// press: what an action changed, or why it failed.
type message struct {
	text   string
	failed bool
}

// maxMessageLines is the most lines a message takes; a longer one is cut.
const maxMessageLines = 3

// wrote carries the outcome of a write: done says what changed, and err why
// bd refused the change.
type wrote struct {
	done string
	err  error
}

// write returns the command applying change, a write through the gateway,
// at once and without confirmation. Every action writes through it: done
// says what the change does to which Issue, as the message shown once it is
// made.
func (m Model) write(done string, change func(context.Context) error) tea.Cmd {
	return func() tea.Msg {
		return wrote{done: done, err: change(m.ctx)}
	}
}

// showWrite reports a write's outcome. A change made reloads the snapshot at
// once to show it; a change refused shows bd's reason and leaves the view
// as it is.
func (m Model) showWrite(msg wrote) (Model, tea.Cmd) {
	if msg.err != nil {
		return m.say(message{text: failureText(msg.err), failed: true}), nil
	}
	return m.say(message{text: msg.done}).reload()
}

// failureText says why a write failed: bd's own message when bd refused it.
func failureText(err error) string {
	if refused, ok := errors.AsType[*beads.WriteError](err); ok {
		return refused.Message
	}
	return err.Error()
}

// say shows msg, or clears the message when msg is empty, keeping the
// cursor's row on screen in the rows left to the listing.
func (m Model) say(msg message) Model {
	if m.message == msg {
		return m
	}
	m.message = msg
	return m.moveTo(m.cursor)
}

// messageLines renders the message in width columns, wrapped onto at most
// maxMessageLines lines, or nil when there is none.
func (m Model) messageLines(width int) []string {
	if m.message.text == "" {
		return nil
	}
	lines := wrap(m.message.text, width)
	if len(lines) > maxMessageLines {
		lines = lines[:maxMessageLines]
		last := lines[maxMessageLines-1]
		lines[maxMessageLines-1] = ansi.Truncate(last+" …", width, "…")
	}
	style := lipgloss.NewStyle()
	if m.message.failed {
		style = failureStyle
	}
	return renderLines(style, lines)
}

// failureStyle draws a failure's message.
var failureStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))

// toggleAssignedToMe assigns the Issue under the cursor to Me, replacing any
// other Assignee, or unassigns it when it is assigned to Me already. It does
// nothing on the No-epic Issues entry, which is not an Issue.
func (m Model) toggleAssignedToMe() (Model, tea.Cmd) {
	issue, ok := m.actedOn()
	if !ok {
		return m, nil
	}
	me := m.filter.Me
	if me == "" {
		return m.say(message{text: "lazybd does not know who Me is: bd has not named its identity", failed: true}), nil
	}
	if issue.Assignee == me {
		return m, m.setAssignee(issue.ID, "")
	}
	return m, m.setAssignee(issue.ID, me)
}

// setAssignee returns the write assigning the Issue with id to name, or
// unassigning it when name is "".
func (m Model) setAssignee(id, name string) tea.Cmd {
	if name == "" {
		return m.write(id+" unassigned", func(ctx context.Context) error {
			return m.gateway.Unassign(ctx, id)
		})
	}
	return m.write(fmt.Sprintf("%s assigned to %s", id, name), func(ctx context.Context) error {
		return m.gateway.Assign(ctx, id, name)
	})
}

// actedOn returns the Issue under the cursor, which actions change, and
// false on the No-epic Issues entry or an empty listing, where there is no
// Issue to act on.
func (m Model) actedOn() (beads.Issue, bool) {
	entry, ok := m.cursorEntry()
	if !ok || entry.NoEpic {
		return beads.Issue{}, false
	}
	return entry.Issue, true
}
