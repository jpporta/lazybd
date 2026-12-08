package app

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/agents"
	"github.com/jpporta/lazybd/internal/beads"
	"github.com/jpporta/lazybd/internal/config"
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
	// starts holds the index in lines of each block's first line. A block is
	// one piece of the detail, such as the title, a section heading or a
	// field, wrapped as a whole; a resize lays each block out again.
	starts []int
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

// detailKey handles a key press on the detail page: down and up scroll by a
// line, half_page_down and half_page_up by half a page, as do
// detail_half_page_down and detail_half_page_up, top and bottom go to
// the top and bottom, copy actions copy from the page's Issue, and back
// returns to the listing. Every other key does nothing.
func (m Model) detailKey(p press) (Model, tea.Cmd) {
	if to, ok := motion(p, m.detail.offset, len(m.detail.lines), m.halfPage()); ok {
		return m.scrollDetail(to), nil
	}
	switch {
	case p.is(config.DetailHalfDownAction):
		return m.scrollDetail(m.detail.offset + m.halfPage()), nil
	case p.is(config.DetailHalfUpAction):
		return m.scrollDetail(m.detail.offset - m.halfPage()), nil
	}
	if cmd, ok := m.copyKey(p, m.detailIssue()); ok {
		return m, cmd
	}
	if p.is(config.BackAction) {
		m.detail = detailState{}
	}
	return m, nil
}

// scrollDetail makes offset the detail's first line shown, or the nearest
// offset that keeps the page within the detail.
func (m Model) scrollDetail(offset int) Model {
	m.detail.offset = max(min(offset, len(m.detail.lines)-m.pageHeight()), 0)
	return m
}

// layoutDetail lays the open detail page out at the terminal's width, as
// layout does, keeping the page within the detail.
func (m Model) layoutDetail() Model {
	if !m.detailOpen() {
		return m
	}
	width := m.width
	if width == 0 {
		width = defaultWidth
	}
	m.markdown = m.markdown.at(width)
	m.detail = m.detail.layout(width, m.theme(), m.markdown)
	return m.scrollDetail(m.detail.offset)
}

// layout lays d out in width columns in theme th, rendering markdown with
// md, which renders at that width. The line at the top stays there as far
// as the new layout allows: d keeps to the block that line belongs to, and
// to the same share of the way through that block. The offset is not kept
// within any height: the caller scrolls for the rows it shows.
func (d detailState) layout(width int, th theme, md markdownRenderer) detailState {
	block, into, of := d.topBlock()
	var blocks [][]string
	switch {
	case !d.loaded:
	case d.err != nil:
		blocks = [][]string{wrap(fmt.Sprintf("Could not load %s: %v", d.id, d.err), width)}
	default:
		blocks = th.detailBlocks(d.issue, width, md)
	}
	d.lines, d.starts = nil, nil
	for _, b := range blocks {
		d.starts = append(d.starts, len(d.lines))
		d.lines = append(d.lines, b...)
	}
	d.offset = 0
	if block < len(blocks) {
		d.offset = d.starts[block] + into*len(blocks[block])/of
	}
	return d
}

// topBlock returns the index of the block holding the first line shown, how
// many lines into the block that line is, and how many lines the block has.
// With no lines laid out, it is the start of the first block.
func (d detailState) topBlock() (block, into, of int) {
	if len(d.starts) == 0 {
		return 0, 0, 1
	}
	for block+1 < len(d.starts) && d.starts[block+1] <= d.offset {
		block++
	}
	end := len(d.lines)
	if block+1 < len(d.starts) {
		end = d.starts[block+1]
	}
	return block, d.offset - d.starts[block], max(end-d.starts[block], 1)
}

// view renders into box the laid-out lines of d from its offset, each cut
// to the box's width, and blank rows below them to its height. Laid out at
// the box's width, d's lines wrap rather than being cut.
func (d detailState) view(box size) []string {
	return filled(d.lines[min(d.offset, len(d.lines)):], box)
}

// detailBlocks lays out d in width columns as blocks, rendering markdown
// with md: title, then id, status and Assignee, then each section that has
// content.
func (th theme) detailBlocks(d beads.Detail, width int, md markdownRenderer) [][]string {
	plain := lipgloss.NewStyle()
	blocks := [][]string{
		renderLines(th.heading, wrap(d.Title, width)),
		sideBySide(width, d.ID, th.status(d.Status, plain).Render(d.Status), th.assigneeText(d.Assignee, agents.Catalogue{}, plain)),
	}

	section := func(heading string, body [][]string) {
		if len(body) > 0 {
			blocks = append(blocks, []string{"", th.heading.Render(heading)})
			blocks = append(blocks, body...)
		}
	}
	if d.Description != "" {
		blocks = append(blocks, []string{""}, md.lines(d.Description))
	}
	section("Blocked by", relatedBlocks(d.BlockedBy, width))
	section("Blocks", relatedBlocks(d.Blocks, width))
	var comments [][]string
	for i, c := range d.Comments {
		if i > 0 {
			comments = append(comments, []string{""})
		}
		comments = append(comments,
			[]string{th.secondary.Render(c.Author + "  " + formatTime(c.CreatedAt))},
			md.lines(c.Text))
	}
	section("Comments", comments)
	if d.Notes != "" {
		section("Notes", [][]string{md.lines(d.Notes)})
	}

	details := [][]string{
		th.field("Priority", priorityLabel(d.Priority), width),
		th.field("Type", d.Type, width),
	}
	if len(d.Labels) > 0 {
		details = append(details, th.field("Labels", strings.Join(d.Labels, ", "), width))
	}
	if d.ExternalRef != "" {
		details = append(details, th.field("External ref", d.ExternalRef, width))
	}
	details = append(details,
		th.field("Created", formatTime(d.CreatedAt), width),
		th.field("Updated", formatTime(d.UpdatedAt), width),
	)
	section("Details", details)
	return blocks
}

// relatedBlocks renders one block per related Issue: id, title and status.
func relatedBlocks(related []beads.Related, width int) [][]string {
	var blocks [][]string
	for _, r := range related {
		blocks = append(blocks, wrap(fmt.Sprintf("%s  %s  %s", r.ID, r.Title, r.Status), width))
	}
	return blocks
}

// sideBySide renders parts on one line, two spaces apart, when they fit in
// width columns, and otherwise one part per line, so that no part is broken
// in two: an Assignee's name has spaces that wrapping would break at.
func sideBySide(width int, parts ...string) []string {
	if line := strings.Join(parts, "  "); ansi.StringWidth(line) <= width {
		return []string{line}
	}
	return parts
}

// fieldNameWidth is the columns a field's name is padded to in the Details
// section, so that the values beside the names line up.
const fieldNameWidth = 14

// field renders one entry of the Details section in width columns: its name
// with the value beside it when they fit on one line, and otherwise the name
// above the value wrapped to the width.
func (th theme) field(name, value string, width int) []string {
	label := fmt.Sprintf("%-*s", fieldNameWidth, name)
	if ansi.StringWidth(label+value) <= width {
		return []string{th.secondary.Render(label) + value}
	}
	return append([]string{th.secondary.Render(name)}, wrap(value, width)...)
}

// formatTime renders t to the minute in the time zone bd reported it in.
func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04 MST")
}

// wrap word-wraps unstyled text to width columns and splits it into lines.
// It breaks lines only at spaces, so ids, Agent names, dates and other words
// with hyphens stay whole; a word wider than width is broken where the width
// runs out.
func wrap(text string, width int) []string {
	width = max(width, 1)
	var lines []string
	for _, paragraph := range strings.Split(text, "\n") {
		// fresh is set while line holds nothing since the last break.
		line, fresh := "", true
		for _, word := range strings.Split(paragraph, " ") {
			if !fresh {
				if ansi.StringWidth(line+" "+word) <= width {
					line += " " + word
					continue
				}
				lines = append(lines, line)
				line, fresh = "", true
				if word == "" {
					// Spaces at a break are dropped.
					continue
				}
			}
			pieces := strings.Split(ansi.Hardwrap(word, width, false), "\n")
			lines = append(lines, pieces[:len(pieces)-1]...)
			line, fresh = pieces[len(pieces)-1], false
		}
		lines = append(lines, line)
	}
	return lines
}

// renderLines renders each of lines in style.
func renderLines(style lipgloss.Style, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = style.Render(l)
	}
	return out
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

// at returns a renderer for width columns: r when it renders at that width,
// or a new one.
func (r markdownRenderer) at(width int) markdownRenderer {
	if r.term != nil && r.width == width {
		return r
	}
	return newMarkdownRenderer(width)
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
