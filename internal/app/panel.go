package app

import (
	"maps"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/beads"
	"github.com/jpporta/lazybd/internal/config"
)

// panelState is the detail column of the panel and miller layouts: the
// detail of the Issue under the listing's cursor. It is a view of that Issue, never a
// focus of its own: keys drive the listing.
type panelState struct {
	// detail is the detail shown, laid out at the column's width. Its id is
	// the Issue under the cursor, or "" when the row under the cursor is no
	// Issue, and it is loaded once that Issue's detail has been.
	detail detailState
	// laidOut is set while detail is laid out as it stands at the width
	// markdown renders at, in the current theme, so that it is laid out
	// again only when one of those changes.
	laidOut bool
	// due is when the load of the detail's Issue, put off while the cursor
	// moves, is due, or zero when no load is waiting.
	due time.Time
	// cache holds the detail of each Issue loaded so far, by id, so that
	// returning to a row shows its detail at once.
	cache map[string]beads.Detail
	// markdown renders markdown at the column's width.
	markdown markdownRenderer
}

// panelDetailLoaded carries the result of loading the detail of the Issue
// with id for the detail column.
type panelDetailLoaded struct {
	id     string
	detail beads.Detail
	err    error
}

// followDelay is how long the cursor must rest on a row before the detail
// column loads its Issue, so that a quick run of cursor moves loads only the
// row where the cursor settles.
const followDelay = 150 * time.Millisecond

// panelShown reports whether the detail column is on screen: the panel or
// miller layout is shown and the detail page is not open.
func (m Model) panelShown() bool {
	layout := m.layout()
	return (layout == config.PanelLayout || layout == config.MillerLayout) && !m.detailOpen()
}

// minWidths is the narrowest terminal, in columns, each layout is shown in.
// The single layout, absent here, is shown in any terminal.
var minWidths = map[config.Layout]int{
	config.PanelLayout:  config.MinPanelWidth,
	config.MillerLayout: config.MinMillerWidth,
}

// layout returns the layout shown: the configured one, or the single
// layout while the terminal is narrower than the configured one's minimum
// width or would leave the listing fewer than config.MinListingWidth
// columns beside the detail column. Where the user is lives in the listing,
// which every layout shows, so falling back keeps the cursor, filters and
// drill path.
func (m Model) layout() config.Layout {
	width := m.size().width
	listing, _ := m.panelWidths(width)
	if m.config.Layout == config.MillerLayout {
		_, listing, _ = m.millerWidths(width)
	}
	if width < minWidths[m.config.Layout] || listing < config.MinListingWidth {
		return config.SingleLayout
	}
	return m.config.Layout
}

// cursorIssue returns the id of the Issue under the listing's cursor, or ""
// when the listing is empty or the row is the No-epic Issues entry.
func (m Model) cursorIssue() string {
	entry, ok := m.cursorEntry()
	if !ok || entry.NoEpic {
		return ""
	}
	return entry.Issue.ID
}

// followCursor points the detail column at the Issue under the cursor and,
// unless its detail is cached, loads it at once. Every message ends with it,
// so that the column keeps up with whatever moved the cursor. A cursor
// motion goes through followCursorLater first, which puts the load off.
//
//	column                         outcome
//	not shown                      shows nothing, so that showing it again follows the cursor
//	already on the cursor's Issue  unchanged
//	no Issue under the cursor      empty, no load
//	the Issue's detail is cached   shows it, no load
//	otherwise                      shows a loading line, loads the detail now
func (m Model) followCursor() (Model, tea.Cmd) {
	m, load := m.pointPanel()
	if !load {
		return m, nil
	}
	return m, m.loadPanelDetail(m.panel.detail.id)
}

// followCursorLater is followCursor for a cursor motion: a detail that is
// not cached is loaded only once the cursor has rested on its row for
// followDelay, when the clock's timer sends a Tick.
func (m Model) followCursorLater() (Model, tea.Cmd) {
	m, load := m.pointPanel()
	if !load {
		return m, nil
	}
	m.panel.due = m.clock.Now().Add(followDelay)
	return m, m.clock.After(followDelay)
}

// pointPanel points the detail column at the Issue under the cursor, as
// followCursor describes, and reports whether its detail must be loaded.
func (m Model) pointPanel() (Model, bool) {
	id := ""
	if m.panelShown() {
		id = m.cursorIssue()
	}
	if id == m.panel.detail.id {
		return m, false
	}
	m.panel.detail, m.panel.due, m.panel.laidOut = detailState{id: id}, time.Time{}, false
	if id == "" {
		return m, false
	}
	if d, ok := m.panel.cache[id]; ok {
		m.panel.detail.loaded, m.panel.detail.issue = true, d
		return m, false
	}
	return m, true
}

// loadDue loads the detail column's Issue when the load put off by
// followCursorLater is due.
func (m Model) loadDue() (Model, tea.Cmd) {
	if m.panel.due.IsZero() || m.clock.Now().Before(m.panel.due) {
		return m, nil
	}
	m.panel.due = time.Time{}
	return m, m.loadPanelDetail(m.panel.detail.id)
}

// reloadPanel returns the command reloading the detail column's Issue, for
// a reload of the snapshot, or nil when the column shows none or its load
// is still put off.
func (m Model) reloadPanel() tea.Cmd {
	if !m.panelShown() || m.panel.detail.id == "" || !m.panel.due.IsZero() {
		return nil
	}
	return m.loadPanelDetail(m.panel.detail.id)
}

// loadPanelDetail returns the command loading the detail of the Issue with
// id for the detail column.
func (m Model) loadPanelDetail(id string) tea.Cmd {
	return func() tea.Msg {
		d, err := m.gateway.LoadDetail(m.ctx, id)
		return panelDetailLoaded{id: id, detail: d, err: err}
	}
}

// showPanelDetail shows a detail loaded for the detail column and caches
// it. A result for an Issue the cursor has left since is dropped.
func (m Model) showPanelDetail(msg panelDetailLoaded) Model {
	if msg.id != m.panel.detail.id {
		return m
	}
	m.panel.detail.loaded, m.panel.detail.issue, m.panel.detail.err = true, msg.detail, msg.err
	m.panel.laidOut = false
	if msg.err == nil {
		// Cloned, so that models sharing the cache are unaffected.
		m.panel.cache = maps.Clone(m.panel.cache)
		if m.panel.cache == nil {
			m.panel.cache = map[string]beads.Detail{}
		}
		m.panel.cache[msg.id] = msg.detail
	}
	return m
}

// scrollPanel scrolls the detail column by lines, down when lines is
// positive and up when it is negative, keeping the column within the
// detail. Without a detail column it does nothing: the listing's cursor
// never moves.
func (m Model) scrollPanel(lines int) Model {
	if !m.panelShown() {
		return m
	}
	d := &m.panel.detail
	d.offset = max(min(d.offset+lines, len(d.lines)-m.pageHeight()), 0)
	return m
}

// layoutPanel lays the detail column out at its width in the current
// theme, keeping its first line shown as layout does. Rendering the
// detail's markdown is costly, so it lays the column out only when the
// detail, the width or the theme has changed since it last did.
func (m Model) layoutPanel() Model {
	if !m.panelShown() {
		return m
	}
	_, column := m.panelWidths(m.size().width)
	width := max(column-gutter, 0)
	if m.panel.laidOut && m.panel.markdown.width == width {
		return m
	}
	m.panel.markdown = m.panel.markdown.at(width)
	m.panel.detail = m.panel.detail.layout(width, m.theme(), m.panel.markdown)
	m.panel.laidOut = true
	return m
}

// panelWidths returns the columns the listing and the detail column take in
// a terminal width columns wide, one column being left for the border
// between them. The detail column takes the configured share of the width.
func (m Model) panelWidths(width int) (listing, detail int) {
	detail = width * m.config.DetailWidth / 100
	return max(width-detail-1, 0), detail
}

// gutter is the blank columns between the border and the detail column's
// text.
const gutter = 1

// loadingDetail is what the detail column shows while its Issue's detail
// loads.
const loadingDetail = "loading…"

// panelBox renders into box the listing and the detail column beside it, on
// the configured side, with the border between them.
func (m Model) panelBox(box size) []string {
	listingWidth, detailWidth := m.panelWidths(box.width)
	listing := m.listingBox(size{width: listingWidth, height: box.height})
	detail := m.detailColumn(size{width: detailWidth, height: box.height}, m.config.DetailPosition)
	border := m.theme().border.Render("│")
	lines := make([]string, box.height)
	for i := range lines {
		if m.config.DetailPosition == config.Left {
			lines[i] = detail[i] + border + padded(listing[i], listingWidth)
		} else {
			lines[i] = padded(listing[i], listingWidth) + border + detail[i]
		}
	}
	return lines
}

// detailColumn renders into box the detail column: the detail of the Issue
// under the cursor, a loading line while it loads, or nothing when the row
// under the cursor is no Issue. Each line fills the box's width, its text
// set off by the gutter from the border, which is on the far side from on,
// the side of the screen the column is on.
func (m Model) detailColumn(box size, on config.Side) []string {
	text := size{width: max(box.width-gutter, 0), height: box.height}
	var lines []string
	switch d := m.panel.detail; {
	case d.id == "":
		lines = filled(nil, text)
	case !d.loaded:
		lines = filled([]string{m.theme().secondary.Render(loadingDetail)}, text)
	default:
		lines = d.view(text)
	}
	space := strings.Repeat(" ", box.width-text.width)
	for i, l := range lines {
		if on == config.Left {
			lines[i] = padded(l, text.width) + space
		} else {
			lines[i] = space + padded(l, text.width)
		}
	}
	return lines
}

// padded returns line, cut to width, with spaces after it to fill width
// columns, so that what is drawn beside it lines up.
func padded(line string, width int) string {
	line = ansi.Truncate(line, width, "…")
	return line + strings.Repeat(" ", max(width-ansi.StringWidth(line), 0))
}
