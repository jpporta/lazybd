package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// binding is one line of the help overlay: a key and what it does.
type binding struct {
	key, does string
}

// keyGroup is a headed group of bindings in the help overlay.
type keyGroup struct {
	heading  string
	bindings []binding
}

// keyMap is every key binding lazybd has, as the help overlay lists them.
var keyMap = []keyGroup{
	{heading: "Navigation", bindings: []binding{
		{"h", "focus the pane to the left"},
		{"l", "focus the pane to the right"},
		{"j", "move the selection down, or scroll the detail down"},
		{"k", "move the selection up, or scroll the detail up"},
		{"gg", "select the first entry, or go to the top of the detail"},
		{"G", "select the last entry, or go to the bottom of the detail"},
		{"ctrl-d", "move down half a page"},
		{"ctrl-u", "move up half a page"},
		{"Enter", "zoom the detail pane to the full screen"},
		{"Esc", "close what is open on top, or go back"},
	}},
	{heading: "Actions", bindings: []binding{
		{"a", "assign to Me, or unassign when assigned to Me"},
		{"A", "pick an Assignee"},
		{"t", "set the status"},
		{"p", "set the priority"},
		{"d", "close, or reopen a Closed Issue"},
	}},
	{heading: "Filters", bindings: []binding{
		{"/", "filter the focused pane by id and title"},
		{"R", "show only Ready Issues"},
		{"m", "show only Issues assigned to Me"},
		{"f", "show only one status"},
		{"c", "show or hide Closed Issues"},
	}},
	{heading: "General", bindings: []binding{
		{"r", "refresh now"},
		{"?", "show or close this help"},
		{"q", "quit"},
	}},
}

// helpOverlay lists every key binding. Esc or ? closes it.
type helpOverlay struct{}

func (h helpOverlay) update(key tea.KeyPressMsg) (overlay, tea.Cmd) {
	if key.String() == "?" {
		return nil, nil
	}
	return h, nil
}

func (helpOverlay) view() string {
	width := 0
	for _, group := range keyMap {
		for _, b := range group.bindings {
			width = max(width, len(b.key))
		}
	}
	var lines []string
	for _, group := range keyMap {
		lines = append(lines, "", headingStyle.Render(group.heading))
		for _, b := range group.bindings {
			lines = append(lines, fmt.Sprintf("  %-*s  %s", width, b.key, b.does))
		}
	}
	lines = append(lines, "", "Esc or ? closes help")
	return paneStyle.Render(headingStyle.Render("Help")+"\n"+strings.Join(lines, "\n")) + "\n"
}
