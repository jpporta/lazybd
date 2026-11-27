package app

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/beads"
)

// detailState is what the detail pane shows: the detail of one Issue, laid
// out as lines, and how far it is scrolled.
type detailState struct {
	// id is the Issue whose detail is shown or being loaded, or "" when the
	// selection is not an Issue.
	id     string
	loaded bool
	detail beads.Detail
	err    error
	// lines is the laid-out detail; offset is the first line shown.
	lines  []string
	offset int
	// zoomed reports whether the detail pane fills the screen.
	zoomed bool
}

// detailLoaded carries the result of loading one Issue's detail.
type detailLoaded struct {
	id     string
	detail beads.Detail
	err    error
}

// Until the terminal reports its size, lazybd lays out for a terminal of
// defaultWidth by defaultHeight.
const defaultWidth, defaultHeight = 80, 24

// detailWidth is how wide the detail pane's content is beside the other two
// panes.
const detailWidth = 60

// paneChrome is how many columns a pane's border and padding take.
const paneChrome = 4

// showDetail shows a loaded detail, unless the selection has moved on to
// another Issue since it was requested.
func (m Model) showDetail(msg detailLoaded) Model {
	if msg.id != m.detail.id {
		return m
	}
	m.detail.loaded, m.detail.detail, m.detail.err = true, msg.detail, msg.err
	return m.layoutDetail()
}

// detailKey handles the keys that belong to the detail pane: Enter zooms it,
// Esc or q leaves the zoom, and j and k scroll while it is focused or zoomed.
// handled is false for any other key, and for every key the detail pane does
// not take in its current state.
func (m Model) detailKey(key tea.KeyPressMsg) (next Model, handled bool) {
	switch k := key.String(); {
	case k == "enter" && !m.detail.zoomed:
		m.detail.zoomed = true
		return m.layoutDetail(), true
	case (k == "esc" || k == "q") && m.detail.zoomed:
		m.detail.zoomed = false
		return m.layoutDetail(), true
	case (k == "j" || k == "k") && (m.detail.zoomed || m.focus == detailPane):
		delta := 1
		if k == "k" {
			delta = -1
		}
		m.detail.offset = max(min(m.detail.offset+delta, len(m.detail.lines)-m.detailRows()), 0)
		return m, true
	}
	return m, false
}

// followSelection loads the detail of the selected Issue when it is not the
// one the detail pane already shows: the selected Epic while the Epics pane
// is focused, otherwise the selected Issues pane row.
func (m Model) followSelection() (Model, tea.Cmd) {
	id := m.selectedID()
	if id == m.detail.id {
		return m, nil
	}
	m.detail = detailState{id: id, zoomed: m.detail.zoomed}
	if id == "" {
		return m, nil
	}
	return m, func() tea.Msg {
		d, err := m.gateway.LoadDetail(m.ctx, id)
		return detailLoaded{id: id, detail: d, err: err}
	}
}

// selectedID returns the id of the Issue whose detail the selection calls
// for, or "" when it calls for none, as on the "(no epic)" entry.
func (m Model) selectedID() string {
	if m.focus == epicsPane {
		epics := m.epics()
		if m.selectedEpic >= len(epics) || epics[m.selectedEpic].NoEpic {
			return ""
		}
		return epics[m.selectedEpic].Epic.ID
	}
	rows := m.issues()
	if m.selectedIssue >= len(rows) {
		return ""
	}
	return rows[m.selectedIssue].Issue.ID
}

// detailRows is how many lines of the detail the pane shows at once: the
// screen's height less the pane's borders and heading.
func (m Model) detailRows() int {
	height := m.height
	if height == 0 {
		height = defaultHeight
	}
	return max(height-3, 1)
}

// layoutDetail lays the detail out at the width the pane has now, keeping the
// scroll offset within the new lines.
func (m Model) layoutDetail() Model {
	width := detailWidth
	if m.detail.zoomed {
		width = m.width
		if width == 0 {
			width = defaultWidth
		}
		width -= paneChrome
	}
	d := m.detail
	switch {
	case !d.loaded:
		d.lines = nil
	case d.err != nil:
		d.lines = wrap(fmt.Sprintf("Could not load %s: %v", d.id, d.err), width)
	default:
		d.lines = detailLines(d.detail, width)
	}
	d.offset = max(min(d.offset, len(d.lines)-m.detailRows()), 0)
	m.detail = d
	return m
}

// detailShown returns how many lines of the detail the pane shows.
func (m Model) detailShown() int {
	return min(len(m.detail.lines)-m.detail.offset, m.detailRows())
}

// detailView renders the detail pane, height lines tall including its
// borders.
func (m Model) detailView(height int) string {
	lines := m.detail.lines[m.detail.offset:][:m.detailShown()]
	return pane("Detail", lines, height, m.detail.zoomed || m.focus == detailPane)
}

// detailLines lays out d in width columns: title, then id, status and
// Assignee, then each section that has content.
func detailLines(d beads.Detail, width int) []string {
	assignee := d.Assignee
	if assignee == "" {
		assignee = unassignedStyle.Render("unassigned")
	}
	status := d.Status
	if colour, ok := statusColours[d.Status]; ok {
		status = lipgloss.NewStyle().Foreground(lipgloss.Color(colour)).Render(status)
	}
	lines := wrap(headingStyle.Render(d.Title), width)
	lines = append(lines, fmt.Sprintf("%s  %s  %s", d.ID, status, assignee))

	section := func(heading string, body []string) {
		if len(body) > 0 {
			lines = append(lines, "", headingStyle.Render(heading))
			lines = append(lines, body...)
		}
	}
	if d.Description != "" {
		lines = append(lines, "")
		lines = append(lines, markdown(d.Description, width)...)
	}
	section("Blocked by", relatedLines(d.BlockedBy, width))
	section("Blocks", relatedLines(d.Blocks, width))
	var comments []string
	for i, c := range d.Comments {
		if i > 0 {
			comments = append(comments, "")
		}
		comments = append(comments, faintStyle.Render(c.Author+"  "+formatTime(c.CreatedAt)))
		comments = append(comments, markdown(c.Text, width)...)
	}
	section("Comments", comments)
	if d.Notes != "" {
		section("Notes", markdown(d.Notes, width))
	}

	fields := []string{
		field("Priority", fmt.Sprintf("P%d", d.Priority)),
		field("Type", d.Type),
	}
	if len(d.Labels) > 0 {
		fields = append(fields, field("Labels", strings.Join(d.Labels, ", ")))
	}
	if d.ExternalRef != "" {
		fields = append(fields, field("External ref", d.ExternalRef))
	}
	fields = append(fields,
		field("Created", formatTime(d.CreatedAt)),
		field("Updated", formatTime(d.UpdatedAt)),
	)
	section("Details", fields)
	return lines
}

// relatedLines renders one line per related Issue: id, title and status.
func relatedLines(related []beads.Related, width int) []string {
	var lines []string
	for _, r := range related {
		lines = append(lines, wrap(fmt.Sprintf("%s  %s  %s", r.ID, r.Title, r.Status), width)...)
	}
	return lines
}

// field renders one line of the Details section.
func field(name, value string) string {
	return faintStyle.Render(fmt.Sprintf("%-14s", name)) + value
}

// formatTime renders t to the minute in the time zone bd reported it in.
func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04 MST")
}

// wrap word-wraps text to width columns and splits it into lines.
func wrap(text string, width int) []string {
	return strings.Split(lipgloss.NewStyle().Width(width).Render(text), "\n")
}

// markdown renders source as markdown in width columns, without the blank
// lines Glamour puts around a document. Should Glamour fail, the source is
// shown as it is.
func markdown(source string, width int) []string {
	r, err := glamour.NewTermRenderer(glamour.WithStandardStyle("dark"), glamour.WithWordWrap(width))
	if err != nil {
		return wrap(source, width)
	}
	out, err := r.Render(source)
	if err != nil {
		return wrap(source, width)
	}
	lines := strings.Split(out, "\n")
	blank := func(l string) bool { return strings.TrimSpace(ansi.Strip(l)) == "" }
	for len(lines) > 0 && blank(lines[0]) {
		lines = lines[1:]
	}
	for len(lines) > 0 && blank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return lines
}

var faintStyle = lipgloss.NewStyle().Faint(true)
