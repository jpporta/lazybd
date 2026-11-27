package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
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
	// offset is the index in helpLines of the first line shown.
	offset int
}

func (h helpOverlay) update(p press, sz size) (overlay, tea.Cmd) {
	if p.key == "?" {
		return nil, nil
	}
	rows := helpRows(sz)
	if to, ok := motion(p, h.offset, len(helpLines), max(rows/2, 1)); ok {
		h.offset = clampHelpOffset(to, rows)
	}
	return h, nil
}

func (h helpOverlay) view(sz size) string {
	rows := helpRows(sz)
	title := "Help"
	if rows < len(helpLines) {
		title += " · j/k scroll"
	}
	offset := clampHelpOffset(h.offset, rows)
	shown := helpLines[offset:min(offset+rows, len(helpLines))]
	// inner is the columns left inside the box's border and padding.
	inner := max(sz.width-boxStyle.GetHorizontalFrameSize(), 1)
	lines := []string{ansi.Truncate(headingStyle.Render(title), inner, "…")}
	for _, l := range shown {
		lines = append(lines, ansi.Truncate(l, inner, "…"))
	}
	return boxStyle.MaxWidth(sz.width).Render(strings.Join(lines, "\n"))
}

// helpRows returns how many lines of helpLines the help box shows in a
// terminal of size sz: the rows left below its border and title. It is at
// least one.
func helpRows(sz size) int {
	return max(sz.height-3, 1)
}

// clampHelpOffset returns offset, or the nearest offset that shows rows
// lines without running past the end of helpLines.
func clampHelpOffset(offset, rows int) int {
	return max(min(offset, len(helpLines)-rows), 0)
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
