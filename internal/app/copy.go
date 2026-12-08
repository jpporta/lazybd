package app

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/beads"
	"github.com/jpporta/lazybd/internal/config"
)

// Clipboard puts text on the system clipboard by running command, the
// configured clipboard command: the program, then its arguments. ctx bounds
// the command.
type Clipboard func(ctx context.Context, command []string, text string) error

// RunClipboard is the Clipboard that runs command with text on its standard
// input. Its error names the program and carries what it printed.
func RunClipboard(ctx context.Context, command []string, text string) error {
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Stdin = strings.NewReader(text)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w %s", command[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}

// copied carries the outcome of a copy: text is what was copied, id the Issue
// it was copied from, and err why the clipboard refused it.
type copied struct {
	text, id string
	err      error
}

// copyKey returns the command copying what the copy action p triggers
// copies from issue: its template filled in from issue's fields. It returns
// nil and false when p triggers no copy action.
func (m Model) copyKey(p press, issue beads.Issue) (tea.Cmd, bool) {
	i := slices.IndexFunc(m.config.Copy, func(c config.CopyAction) bool { return p.is(action(c.Name)) })
	if i < 0 {
		return nil, false
	}
	text := config.Render(m.config.Copy[i].Template, fields(issue))
	command := m.config.Clipboard
	return func() tea.Msg {
		return copied{text: text, id: issue.ID, err: m.clipboard(m.ctx, command, text)}
	}, true
}

// fields returns issue's fields as a template's placeholders stand for
// them, each as lazybd shows it.
func fields(issue beads.Issue) config.Fields {
	return config.Fields{
		ID: issue.ID, Title: issue.Title, Status: issue.Status, Type: issue.Type,
		Priority: priorityLabel(issue.Priority), Assignee: issue.Assignee, Parent: issue.Parent,
	}
}

// priorityLabel returns priority as lazybd shows it, as P2.
func priorityLabel(priority int) string {
	return fmt.Sprintf("P%d", priority)
}

// detailIssue returns the Issue whose detail page is open, as the snapshot
// holds it, or an Issue with only its id when the snapshot no longer holds
// it.
func (m Model) detailIssue() beads.Issue {
	if i := slices.IndexFunc(m.snapshot.Issues, func(issue beads.Issue) bool { return issue.ID == m.detail.id }); i >= 0 {
		return m.snapshot.Issues[i]
	}
	return beads.Issue{ID: m.detail.id}
}

// helpGroups returns the groups of actions help lists: every action, with
// the copy actions after the other actions on an Issue. Each copy action
// says what it would copy from the Issue lazybd would act on, or shows its
// template when there is no such Issue.
func (m Model) helpGroups() []config.ActionGroup {
	issue, ok := m.actedOn()
	if m.detailOpen() {
		issue, ok = m.detailIssue(), true
	}
	groups := config.ActionGroups()
	for i := range groups {
		if groups[i].Heading != config.IssueActionsHeading {
			continue
		}
		for _, c := range m.config.Copy {
			text := c.Template
			if ok {
				text = config.Render(text, fields(issue))
			}
			groups[i].Actions = append(groups[i].Actions, config.Action{Name: c.Name, Keys: c.Keys, Does: "copy " + strconv.Quote(text)})
		}
	}
	return groups
}

// showCopy reports a copy's outcome.
func (m Model) showCopy(msg copied) Model {
	if msg.err != nil {
		return m.say(message{text: fmt.Sprintf("Could not copy %s: %v", msg.id, msg.err), failed: true})
	}
	return m.say(message{text: "Copied " + msg.text})
}
