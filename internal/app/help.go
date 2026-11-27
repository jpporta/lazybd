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
		{"j", "move the cursor down, or scroll the detail page down"},
		{"k", "move the cursor up, or scroll the detail page up"},
		{"gg", "move to the first row, or the top of the detail page"},
		{"G", "move to the last row, or the bottom of the detail page"},
		{"ctrl-d", "move down half a page"},
		{"ctrl-u", "move up half a page"},
		{"l", "drill into the row under the cursor"},
		{"h", "go up one level"},
		{"-", "go up one level, or back from the detail page"},
		{"Enter", "open the detail page of the row under the cursor"},
		{"Esc", "close what is open on top"},
	}},
	{heading: "Actions", bindings: []binding{
		{"a", "assign to Me, or unassign when assigned to Me"},
		{"A", "pick an Assignee"},
		{"t", "set the status"},
		{"p", "set the priority"},
		{"d", "close, or reopen a Closed Issue"},
	}},
	{heading: "Filters", bindings: []binding{
		{"/", "filter the listing by id and title"},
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
	return boxStyle.Render(headingStyle.Render("Help")+"\n"+strings.Join(lines, "\n")) + "\n"
}
