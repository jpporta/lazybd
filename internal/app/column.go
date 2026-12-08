package app

import (
	"maps"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jpporta/lazybd/internal/beads"
	"github.com/jpporta/lazybd/internal/config"
)

// detailColumn is the detail column of the panel and miller layouts: the
// detail of the Issue under the listing's cursor. It is a view of that
// Issue, never a focus of its own: keys drive the listing.
type detailColumn struct {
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

// columnDetailLoaded carries the result of loading the detail of the Issue
// with id for the detail column.
type columnDetailLoaded struct {
	id     string
	detail beads.Detail
	err    error
}

// followDelay is how long the cursor must rest on a row before the detail
// column loads its Issue, so that a quick run of cursor moves loads only the
// row where the cursor settles.
const followDelay = 150 * time.Millisecond

// detailColumnShown reports whether the detail column is on screen: a
// layout other than single is shown and the detail page is not open.
func (m Model) detailColumnShown() bool {
	return m.layout() != config.SingleLayout && !m.detailOpen()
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
	m, load := m.pointDetailColumn()
	if !load {
		return m, nil
	}
	return m, m.loadColumnDetail(m.column.detail.id)
}

// followCursorLater is followCursor for a cursor motion: a detail that is
// not cached is loaded only once the cursor has rested on its row for
// followDelay, when the clock's timer sends a Tick.
func (m Model) followCursorLater() (Model, tea.Cmd) {
	m, load := m.pointDetailColumn()
	if !load {
		return m, nil
	}
	m.column.due = m.clock.Now().Add(followDelay)
	return m, m.clock.After(followDelay)
}

// pointDetailColumn points the detail column at the Issue under the cursor,
// as followCursor describes, and reports whether its detail must be loaded.
func (m Model) pointDetailColumn() (Model, bool) {
	id := ""
	if m.detailColumnShown() {
		id = m.cursorIssue()
	}
	if id == m.column.detail.id {
		return m, false
	}
	m.column.detail, m.column.due, m.column.laidOut = detailState{id: id}, time.Time{}, false
	if id == "" {
		return m, false
	}
	if d, ok := m.column.cache[id]; ok {
		m.column.detail.loaded, m.column.detail.issue = true, d
		return m, false
	}
	return m, true
}

// loadDue loads the detail column's Issue when the load put off by
// followCursorLater is due.
func (m Model) loadDue() (Model, tea.Cmd) {
	if m.column.due.IsZero() || m.clock.Now().Before(m.column.due) {
		return m, nil
	}
	m.column.due = time.Time{}
	return m, m.loadColumnDetail(m.column.detail.id)
}

// reloadDetailColumn returns the command reloading the detail column's
// Issue, for a reload of the snapshot, or nil when the column shows none or
// its load is still put off.
func (m Model) reloadDetailColumn() tea.Cmd {
	if !m.detailColumnShown() || m.column.detail.id == "" || !m.column.due.IsZero() {
		return nil
	}
	return m.loadColumnDetail(m.column.detail.id)
}

// loadColumnDetail returns the command loading the detail of the Issue with
// id for the detail column.
func (m Model) loadColumnDetail(id string) tea.Cmd {
	return func() tea.Msg {
		d, err := m.gateway.LoadDetail(m.ctx, id)
		return columnDetailLoaded{id: id, detail: d, err: err}
	}
}

// showColumnDetail shows a detail loaded for the detail column and caches
// it. A result for an Issue the cursor has left since is dropped.
func (m Model) showColumnDetail(msg columnDetailLoaded) Model {
	if msg.id != m.column.detail.id {
		return m
	}
	m.column.detail.loaded, m.column.detail.issue, m.column.detail.err = true, msg.detail, msg.err
	m.column.laidOut = false
	if msg.err == nil {
		// Cloned, so that models sharing the cache are unaffected.
		m.column.cache = maps.Clone(m.column.cache)
		if m.column.cache == nil {
			m.column.cache = map[string]beads.Detail{}
		}
		m.column.cache[msg.id] = msg.detail
	}
	return m
}

// scrollDetailColumn scrolls the detail column by lines, down when lines is
// positive and up when it is negative, keeping the column within the
// detail. Without a detail column it does nothing: the listing's cursor
// never moves.
func (m Model) scrollDetailColumn(lines int) Model {
	if !m.detailColumnShown() {
		return m
	}
	d := &m.column.detail
	d.offset = max(min(d.offset+lines, len(d.lines)-m.pageHeight()), 0)
	return m
}

// layoutDetailColumn lays the detail column out at its width in the current
// theme, keeping its first line shown as layout does. Rendering the
// detail's markdown is costly, so it lays the column out only when the
// detail, the width or the theme has changed since it last did.
func (m Model) layoutDetailColumn() Model {
	if !m.detailColumnShown() {
		return m
	}
	_, column := m.panelWidths(m.size().width)
	width := max(column-gutter, 0)
	if m.column.laidOut && m.column.markdown.width == width {
		return m
	}
	m.column.markdown = m.column.markdown.at(width)
	m.column.detail = m.column.detail.layout(width, m.theme(), m.column.markdown)
	m.column.laidOut = true
	return m
}

// gutter is the blank columns between the border and the detail column's
// text.
const gutter = 1

// loadingDetail is what the detail column shows while its Issue's detail
// loads.
const loadingDetail = "loading…"

// detailColumnBox renders into box the detail column: the detail of the
// Issue under the cursor, a loading line while it loads, or nothing when the
// row under the cursor is no Issue. Each line fills the box's width, its
// text set off by the gutter from the border, which is on the far side from
// on, the side of the screen the column is on.
func (m Model) detailColumnBox(box size, on config.Side) []string {
	text := size{width: max(box.width-gutter, 0), height: box.height}
	var lines []string
	switch d := m.column.detail; {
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
