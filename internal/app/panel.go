package app

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/config"
)

// columnLayout is a layout that shows the listing in columns beside the
// detail column: the panel and miller layouts.
type columnLayout struct {
	// minWidth is the narrowest terminal, in columns, the layout is shown in.
	minWidth int
	// listingWidth returns the columns the layout gives the listing in a
	// terminal width columns wide.
	listingWidth func(m Model, width int) int
	// box renders the layout into the body's box.
	box func(m Model, box size) []string
}

// columnLayouts holds each layout but single, which shows one view at a
// time in any terminal.
var columnLayouts = map[config.Layout]columnLayout{
	config.PanelLayout: {
		minWidth: config.MinPanelWidth,
		listingWidth: func(m Model, width int) int {
			listing, _ := m.panelWidths(width)
			return listing
		},
		box: Model.panelBox,
	},
	config.MillerLayout: {
		minWidth: config.MinMillerWidth,
		listingWidth: func(m Model, width int) int {
			_, listing, _ := m.millerWidths(width)
			return listing
		},
		box: Model.millerBox,
	},
}

// layout returns the layout shown: the configured one, or the single
// layout while the terminal is narrower than the configured one's minimum
// width or would leave the listing fewer than config.MinListingWidth
// columns beside the detail column. Where the user is lives in the listing,
// which every layout shows, so falling back keeps the cursor, filters and
// drill path.
func (m Model) layout() config.Layout {
	l, ok := columnLayouts[m.config.Layout]
	width := m.size().width
	if !ok || width < l.minWidth || l.listingWidth(m, width) < config.MinListingWidth {
		return config.SingleLayout
	}
	return m.config.Layout
}

// panelWidths returns the columns the listing and the detail column take in
// a terminal width columns wide, one column being left for the border
// between them. The detail column takes the configured share of the width.
func (m Model) panelWidths(width int) (listing, detail int) {
	detail = width * m.config.DetailWidth / 100
	return max(width-detail-1, 0), detail
}

// panelBox renders into box the listing and the detail column beside it, on
// the configured side, with the border between them.
func (m Model) panelBox(box size) []string {
	listingWidth, detailWidth := m.panelWidths(box.width)
	listing := columnLines{lines: m.listingBox(size{width: listingWidth, height: box.height}), width: listingWidth}
	detail := columnLines{lines: m.detailColumnBox(size{width: detailWidth, height: box.height}, m.config.DetailPosition), width: detailWidth}
	if m.config.DetailPosition == config.Left {
		return m.besideEachOther(detail, listing)
	}
	return m.besideEachOther(listing, detail)
}

// columnLines is the lines of one column of a layout and its width.
type columnLines struct {
	lines []string
	width int
}

// besideEachOther joins columns, left to right, into rows, each column's
// line padded to its width and a border between each. Every column has as
// many lines as the first.
func (m Model) besideEachOther(columns ...columnLines) []string {
	border := m.theme().border.Render("│")
	rows := make([]string, len(columns[0].lines))
	for i := range rows {
		parts := make([]string, len(columns))
		for j, c := range columns {
			parts[j] = padded(c.lines[i], c.width)
		}
		rows[i] = strings.Join(parts, border)
	}
	return rows
}

// padded returns line, cut to width, with spaces after it to fill width
// columns, so that what is drawn beside it lines up.
func padded(line string, width int) string {
	line = ansi.Truncate(line, width, "…")
	return line + strings.Repeat(" ", max(width-ansi.StringWidth(line), 0))
}
