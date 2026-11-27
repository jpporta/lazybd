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

// detailState is the detail page: the detail of one Issue, laid out as
// lines, and how far it is scrolled.
type detailState struct {
	// id is the Issue whose detail is shown or being loaded, or "" while no
	// detail page is open.
	id     string
	loaded bool
	issue  beads.Detail
	err    error
	// lines is the laid-out detail; offset is the first line shown.
	lines  []string
	offset int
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

// openDetail opens the detail page of the Issue with id and reads its
// detail.
func (m Model) openDetail(id string) (Model, tea.Cmd) {
	m.detail = detailState{id: id}
	return m.layoutDetail(), func() tea.Msg {
		d, err := m.gateway.LoadDetail(m.ctx, id)
		return detailLoaded{id: id, detail: d, err: err}
	}
}

// showDetail shows a loaded detail, unless its page has been left since it
// was requested.
func (m Model) showDetail(msg detailLoaded) Model {
	if msg.id != m.detail.id {
		return m
	}
	m.detail.loaded, m.detail.issue, m.detail.err = true, msg.detail, msg.err
	return m.layoutDetail()
}

// detailOpen reports whether the detail page is shown rather than a listing.
func (m Model) detailOpen() bool {
	return m.detail.id != ""
}

// detailKey handles a key press on the detail page, given the key and
// whether it completes gg: j and k scroll by a line, ctrl-d and ctrl-u by
// half a page, gg and G go to the top and bottom, and - returns to the
// listing. Every other key does nothing.
func (m Model) detailKey(key string, gg bool) Model {
	if to, ok := m.motion(key, gg, m.detail.offset, len(m.detail.lines)); ok {
		return m.scrollDetail(to)
	}
	if key == "-" {
		m.detail = detailState{}
	}
	return m
}

// scrollDetail makes offset the detail's first line shown, or the nearest
// offset that keeps the page within the detail.
func (m Model) scrollDetail(offset int) Model {
	m.detail.offset = max(min(offset, len(m.detail.lines)-m.pageHeight()), 0)
	return m
}

// layoutDetail lays the open detail page out at the terminal's width,
// keeping the scroll offset within the new lines.
func (m Model) layoutDetail() Model {
	if !m.detailOpen() {
		return m
	}
	width := m.width
	if width == 0 {
		width = defaultWidth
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

// detailView returns the detail page's lines that fit below the header.
func (m Model) detailView() []string {
	lines := m.detail.lines[m.detail.offset:]
	return lines[:min(len(lines), m.pageHeight())]
}

// detailLines lays out d in width columns, rendering markdown with md: title,
// then id, status and Assignee, then each section that has content.
func detailLines(d beads.Detail, width int, md markdownRenderer) []string {
	plain := lipgloss.NewStyle()
	lines := wrap(headingStyle.Render(d.Title), width)
	lines = append(lines, sideBySide(width, d.ID, statusStyle(d.Status, plain).Render(d.Status), assigneeText(d.Assignee, plain))...)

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
	var details []string
	for _, f := range fields {
		details = append(details, wrap(f, width)...)
	}
	section("Details", details)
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

// sideBySide renders parts on one line, two spaces apart, when they fit in
// width columns, and otherwise one part per line, so that no part is broken
// in two: ids and Agent names contain hyphens that wrapping would break at.
func sideBySide(width int, parts ...string) []string {
	if line := strings.Join(parts, "  "); ansi.StringWidth(line) <= width {
		return []string{line}
	}
	return parts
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
// renderer is costly, so the detail page keeps one per width rather than one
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
