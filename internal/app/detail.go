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
	issue  beads.Detail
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
	m.detail.loaded, m.detail.issue, m.detail.err = true, msg.detail, msg.err
	return m.layoutDetail()
}

// detailKey handles the keys that belong to the detail pane, given the key
// pressed and whether it completes gg. Enter zooms the pane and Esc or q
// leaves the zoom. While the pane is focused or zoomed, j and k scroll it by
// a line, ctrl-d and ctrl-u by half a page, and gg and G go to its top and
// bottom. A zoomed pane takes every key but ? and ctrl+c, so that no key acts
// on the panes it hides. handled is false for every key the detail pane does
// not take in its current state.
func (m Model) detailKey(key string, gg bool) (next Model, handled bool) {
	if key == "enter" && !m.detail.zoomed {
		m.detail.zoomed = true
		return m.layoutDetail(), true
	}
	if (key == "esc" || key == "q") && m.detail.zoomed {
		m.detail.zoomed = false
		return m.layoutDetail(), true
	}
	if !m.detail.zoomed && m.focus != detailPane {
		return m, false
	}
	switch {
	case key == "j":
		return m.scrollDetail(m.detail.offset + 1), true
	case key == "k":
		return m.scrollDetail(m.detail.offset - 1), true
	case key == "ctrl+d":
		return m.scrollDetail(m.detail.offset + m.halfPage()), true
	case key == "ctrl+u":
		return m.scrollDetail(m.detail.offset - m.halfPage()), true
	case key == "g" && gg:
		return m.scrollDetail(0), true
	case key == "G":
		return m.scrollDetail(len(m.detail.lines)), true
	}
	return m, m.detail.zoomed && key != "?" && key != "ctrl+c"
}

// scrollDetail makes offset the detail's first line shown, or the nearest
// offset that keeps the pane within the detail.
func (m Model) scrollDetail(offset int) Model {
	m.detail.offset = max(min(offset, len(m.detail.lines)-m.paneRows()), 0)
	return m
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
	ids, selected := m.list()
	if *selected >= len(ids) {
		return ""
	}
	return ids[*selected]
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
	if m.markdown.term == nil || m.markdown.width != width {
		m.markdown = newMarkdownRenderer(width)
	}
	d := m.detail
	switch {
	case !d.loaded:
		d.lines = nil
	case d.err != nil:
		d.lines = wrap(fmt.Sprintf("Could not load %s: %v", d.id, d.err), width)
	default:
		d.lines = detailLines(d.issue, width, m.markdown)
	}
	m.detail = d
	return m.scrollDetail(d.offset)
}

// detailShown returns how many lines of the detail the pane shows.
func (m Model) detailShown() int {
	return min(len(m.detail.lines)-m.detail.offset, m.paneRows())
}

// detailView renders the detail pane, height lines tall including its
// borders.
func (m Model) detailView(height int) string {
	lines := m.detail.lines[m.detail.offset:][:m.detailShown()]
	return pane("Detail", lines, height, m.detail.zoomed || m.focus == detailPane)
}

// detailLines lays out d in width columns, rendering markdown with md: title,
// then id, status and Assignee, then each section that has content.
func detailLines(d beads.Detail, width int, md markdownRenderer) []string {
	plain := lipgloss.NewStyle()
	lines := wrap(headingStyle.Render(d.Title), width)
	lines = append(lines, fmt.Sprintf("%s  %s  %s", d.ID, statusStyle(d.Status, plain).Render(d.Status), assigneeText(d.Assignee, plain)))

	section := func(heading string, body []string) {
		if len(body) > 0 {
			lines = append(lines, "", headingStyle.Render(heading))
			lines = append(lines, body...)
		}
	}
	if d.Description != "" {
		lines = append(lines, "")
		lines = append(lines, md.lines(d.Description)...)
	}
	section("Blocked by", relatedLines(d.BlockedBy, width))
	section("Blocks", relatedLines(d.Blocks, width))
	var comments []string
	for i, c := range d.Comments {
		if i > 0 {
			comments = append(comments, "")
		}
		comments = append(comments, faintStyle.Render(c.Author+"  "+formatTime(c.CreatedAt)))
		comments = append(comments, md.lines(c.Text)...)
	}
	section("Comments", comments)
	if d.Notes != "" {
		section("Notes", md.lines(d.Notes))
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

// markdownRenderer renders markdown in width columns. Building a Glamour
// renderer is costly, so the detail pane keeps one per width rather than one
// per text it renders.
type markdownRenderer struct {
	width int
	// term is nil when Glamour could not build a renderer.
	term *glamour.TermRenderer
}

// newMarkdownRenderer returns a renderer for width columns.
func newMarkdownRenderer(width int) markdownRenderer {
	term, err := glamour.NewTermRenderer(glamour.WithStandardStyle("dark"), glamour.WithWordWrap(width))
	if err != nil {
		term = nil
	}
	return markdownRenderer{width: width, term: term}
}

// lines renders source as markdown, without the blank lines Glamour puts
// around a document. Should Glamour fail, the source is shown as it is.
func (r markdownRenderer) lines(source string) []string {
	if r.term == nil {
		return wrap(source, r.width)
	}
	out, err := r.term.Render(source)
	if err != nil {
		return wrap(source, r.width)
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
