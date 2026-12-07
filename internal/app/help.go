package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/config"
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
		{"Esc", "close what is open on top, or clear the text filter"},
	}},
	{heading: "Actions", bindings: []binding{
		{"a", "assign to Me, or unassign when assigned to Me"},
		{"A", "pick an Assignee"},
		{"t", "set the status"},
		{"p", "set the priority"},
		{"d", "close, or reopen a Closed Issue"},
		{"y", "copy the id"},
		{"Y", "copy /implement-spec and the id"},
	}},
	{heading: "Filters", bindings: []binding{
		{"/", "filter by id and title; Enter keeps it, Esc clears it"},
		{"R", "show only Ready Issues"},
		{"m", "show only Issues assigned to Me"},
		{"f", "show only one status, or any status again"},
		{"c", "show or hide Closed Issues"},
	}},
	{heading: "General", bindings: []binding{
		{"r", "refresh now"},
		{"?", "show or close this help"},
		{"q", "quit"},
	}},
}

// helpOverlay lists every key binding in a box. Esc or ? closes it. When
// the list is taller than the terminal, the motion keys scroll it.
type helpOverlay struct {
	// offset is the index in lines of the first line shown.
	offset int
	// warnings are the mistakes in the config file, listed at the top.
	warnings []config.Warning
}

func (h helpOverlay) update(p press, sz size) (overlay, tea.Cmd) {
	if p.key == "?" {
		return nil, nil
	}
	rows, lines := helpRows(sz), h.lines(sz)
	if to, ok := motion(p, h.offset, len(lines), max(rows/2, 1)); ok {
		h.offset = clampHelpOffset(to, rows, len(lines))
	}
	return h, nil
}

func (h helpOverlay) view(sz size) string {
	rows, lines := helpRows(sz), h.lines(sz)
	title := "Help"
	if rows < len(lines) {
		title += " · j/k scroll"
	}
	offset := clampHelpOffset(h.offset, rows, len(lines))
	shown := lines[offset:min(offset+rows, len(lines))]
	return boxed(sz, append([]string{headingStyle.Render(title)}, shown...)...)
}

// lines returns the lines the help box lists below its title in a terminal
// of size sz: the config file's warnings, then helpLines.
func (h helpOverlay) lines(sz size) []string {
	return append(warningLines(h.warnings, innerWidth(sz)), helpLines...)
}

// helpRows returns how many of its lines the help box shows in a
// terminal of size sz: the rows left below its border and title.
func helpRows(sz size) int {
	return boxRows(sz, 1)
}

// clampHelpOffset returns offset, or the nearest offset that shows rows
// lines without running past the end of the n lines help lists.
func clampHelpOffset(offset, rows, n int) int {
	return max(min(offset, n-rows), 0)
}

// helpLines are the lines the help box lists below its title: each group of
// bindings under its heading, then how to close help.
var helpLines = func() []string {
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
	return append(lines, "", "Esc or ? closes help")
}()
