package app

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// assigneePicker is the picker A opens on an Issue: unassignedEntry, then
// every Assignee in the snapshot and every Agent in the catalogue. Typed
// text narrows the entries by fuzzy match; the up and down arrows, ctrl-p
// and ctrl-n, and keys of the up and down actions that type no text move the
// cursor, and Enter assigns the entry under it, or the text
// typed when no entry matches. Esc closes it without a write.
type assigneePicker struct {
	// id is the Issue being assigned.
	id      string
	entries []pickerEntry
	query   string
	// cursor is the index of the entry under the cursor among those
	// matching query.
	cursor int
	// assign returns the write assigning the Issue to name, or unassigning
	// it when name is "".
	assign func(name string) tea.Cmd
}

// pickerEntry is one entry in the Assignee picker: a name, which is an
// Agent's when agent is set, or unassignedEntry when unassign is set.
type pickerEntry struct {
	name     string
	agent    bool
	unassign bool
}

// unassignedEntry is the picker's first entry, which clears the Assignee.
const unassignedEntry = "unassigned"

// openAssigneePicker opens the Assignee picker on the Issue under the
// cursor. It does nothing on the No-epic Issues entry, which is not an
// Issue.
func (m Model) openAssigneePicker() Model {
	issue, ok := m.actedOn()
	if !ok {
		return m
	}
	names := m.catalogue.Names()
	for _, issue := range m.snapshot.Issues {
		if issue.Assignee != "" {
			names = append(names, issue.Assignee)
		}
	}
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a), strings.ToLower(b)), cmp.Compare(a, b))
	})
	entries := []pickerEntry{{name: unassignedEntry, unassign: true}}
	for _, name := range slices.Compact(names) {
		entries = append(entries, pickerEntry{name: name, agent: m.catalogue.Has(name)})
	}
	m.overlay = assigneePicker{id: issue.ID, entries: entries, assign: func(name string) tea.Cmd {
		return m.setAssignee(issue.ID, name)
	}}
	return m
}

// matches returns the entries matching the typed text, in the picker's
// order. A name matches by fuzzy match. unassignedEntry matches only while
// the text begins it, ignoring case: a new name, which Enter assigns as
// typed, often fuzzy-matches "unassigned", and Enter must not unassign
// instead.
func (p assigneePicker) matches() []pickerEntry {
	return slices.DeleteFunc(slices.Clone(p.entries), func(e pickerEntry) bool {
		if e.unassign {
			return !strings.HasPrefix(e.name, strings.ToLower(p.query))
		}
		return !fuzzyMatch(e.name, p.query)
	})
}

// fuzzyMatch reports whether the characters of query appear in name in
// order, ignoring case.
func fuzzyMatch(name, query string) bool {
	rest := []rune(strings.ToLower(name))
	for _, r := range strings.ToLower(query) {
		i := slices.Index(rest, r)
		if i < 0 {
			return false
		}
		rest = rest[i+1:]
	}
	return true
}

func (p assigneePicker) update(pr press, _ size) (overlay, tea.Cmd) {
	matches := p.matches()
	switch {
	case pr.key == "down" || pr.key == "ctrl+n" || pr.text == "" && pr.is(actDown):
		p.cursor = min(p.cursor+1, max(len(matches)-1, 0))
		return p, nil
	case pr.key == "up" || pr.key == "ctrl+p" || pr.text == "" && pr.is(actUp):
		p.cursor = max(p.cursor-1, 0)
		return p, nil
	}
	switch pr.key {
	case "enter":
		typed := strings.TrimSpace(p.query)
		switch {
		case len(matches) > 0 && matches[p.cursor].unassign:
			return nil, p.assign("")
		case len(matches) > 0:
			return nil, p.assign(matches[p.cursor].name)
		case typed != "":
			return nil, p.assign(typed)
		}
		return nil, nil
	case "backspace":
		p.query, p.cursor = dropLastRune(p.query), 0
	default:
		if pr.text != "" {
			p.query, p.cursor = p.query+pr.text, 0
		}
	}
	return p, nil
}

func (assigneePicker) takesText() {}

func (p assigneePicker) view(sz size) string {
	lines := []string{
		headingStyle.Render("Assign " + p.id + " to"),
		"> " + p.query + textCursor,
	}
	matches := p.matches()
	if len(matches) == 0 {
		lines = append(lines, unassignedStyle.Render(fmt.Sprintf("Enter assigns %q", strings.TrimSpace(p.query))))
	}
	from, to := scrolled(p.cursor, boxRows(sz, len(lines)), len(matches))
	for i := from; i < to; i++ {
		marker, style := rowMarker(i == p.cursor)
		lines = append(lines, style.Render(marker)+matches[i].render(style))
	}
	return boxed(sz, lines...)
}

// render draws the entry in base: an Agent in agentStyle and marked as one,
// and unassignedEntry set apart from a name.
func (e pickerEntry) render(base lipgloss.Style) string {
	switch {
	case e.unassign:
		return base.Inherit(unassignedStyle).Render(e.name)
	case e.agent:
		return base.Inherit(agentStyle).Render(e.name) + base.Render("  ") + base.Inherit(agentTagStyle).Render("agent")
	}
	return base.Render(e.name)
}

var (
	// agentStyle sets an Agent apart from a person, in Issue rows and in the
	// picker, in a colour no status uses.
	agentStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14")) // bright cyan
	// agentTagStyle draws the tag marking an Agent in the picker.
	agentTagStyle = lipgloss.NewStyle().Faint(true)
)
