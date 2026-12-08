package config

import (
	"slices"
	"strconv"
	"strings"
)

// Colour is a colour as the config file spells it: an ANSI colour number
// from "0" to "255", or a hex colour such as "#ff5f87" or "#f58". "" is no
// colour: the part of the screen keeps the look it has without one.
type Colour string

// Theme is the colour of each part of the screen. A role whose Colour is ""
// keeps the look it has without a config file.
type Theme struct {
	// Agent draws an Assignee that is an Agent.
	Agent Colour
	// Failure draws a failure's message and the config file's warnings.
	Failure Colour
	// Heading draws headings: the header, a detail page's title and
	// sections, and the title of what is open on top.
	Heading Colour
	// StatusLine draws the status line, which is faint when it has no
	// colour.
	StatusLine Colour
	// Cursor draws the row under the cursor, which is in reverse video
	// unless it has a colour.
	Cursor Cursor
	// Unassigned draws "unassigned", which is faint when it has no colour.
	Unassigned Colour
	// Secondary draws secondary text, such as a detail page's field names
	// and the tag marking an Agent, which is faint when it has no colour.
	Secondary Colour
	// Border draws the box around what is open on top, and the border
	// between columns.
	Border Colour
	// Status gives a status, built-in or custom, its colour. A status it
	// does not name is drawn in the terminal's default colour.
	Status map[string]Colour
}

// Cursor is the colours of the row under the cursor.
type Cursor struct {
	Foreground, Background Colour
}

// HasColour reports whether c gives the cursor row any colour.
func (c Cursor) HasColour() bool {
	return c.Foreground != "" || c.Background != ""
}

// defaultTheme returns the colours lazybd draws in without a config file.
// The statuses' colours come from the terminal's 16-colour palette, so that
// they follow the user's terminal theme.
func defaultTheme() Theme {
	return Theme{
		Agent:   "14", // bright cyan, which no status uses
		Failure: "1",  // red
		Status: map[string]Colour{
			"open":        "4",  // blue
			"in_progress": "3",  // yellow
			"blocked":     "1",  // red
			"deferred":    "5",  // magenta
			"closed":      "2",  // green
			"pinned":      "6",  // cyan
			"hooked":      "13", // bright magenta
		},
	}
}

// role is a [colors] setting holding one Colour: its name, as the file
// spells it, what it colours, and where the Theme holds it.
type role struct {
	name, colours string
	colour        func(*Theme) *Colour
}

// roles are the [colors] settings holding one Colour each, in the order the
// default file lists them.
var roles = []role{
	{"agent", "an Assignee that is an Agent", func(t *Theme) *Colour { return &t.Agent }},
	{"failure", "a failure's message and the config file's warnings", func(t *Theme) *Colour { return &t.Failure }},
	{"heading", "headings, which are bold", func(t *Theme) *Colour { return &t.Heading }},
	{"status_line", "the status line at the bottom, which is faint without a colour", func(t *Theme) *Colour { return &t.StatusLine }},
	{"unassigned", `"unassigned", which is faint without a colour`, func(t *Theme) *Colour { return &t.Unassigned }},
	{"secondary", "secondary text, such as field names, faint without a colour", func(t *Theme) *Colour { return &t.Secondary }},
	{"border", "the border of the box around help, menus and prompts, and between columns", func(t *Theme) *Colour { return &t.Border }},
}

// colors applies the [colors] table at path, whose value is value.
func (p *parser) colors(path []string, value any) {
	table, ok := p.table(path, value)
	if !ok {
		return
	}
	for _, name := range p.inFileOrder(path, table) {
		at := append(slices.Clip(path), name)
		switch i := slices.IndexFunc(roles, func(r role) bool { return r.name == name }); {
		case name == "status":
			p.statusColours(at, table[name])
		case name == "cursor":
			p.cursor(at, table[name])
		case i >= 0:
			c := roles[i].colour(&p.config.Theme)
			*c = p.colour(at, table[name], *c)
		default:
			p.warn(joinPath(at), "unknown setting %q", joinPath(at))
		}
	}
}

// statusColours applies the [colors.status] table at path, whose value is
// value: each status it names, built-in or custom, gets its colour.
func (p *parser) statusColours(path []string, value any) {
	table, ok := p.table(path, value)
	if !ok {
		return
	}
	statuses := p.config.Theme.Status
	for _, name := range p.inFileOrder(path, table) {
		if c := p.colour(append(slices.Clip(path), name), table[name], statuses[name]); c != "" {
			statuses[name] = c
		}
	}
}

// cursor applies the cursor table at path, whose value is value.
func (p *parser) cursor(path []string, value any) {
	table, ok := p.table(path, value)
	if !ok {
		return
	}
	cur := &p.config.Theme.Cursor
	for _, name := range p.inFileOrder(path, table) {
		at := append(slices.Clip(path), name)
		switch name {
		case "foreground":
			cur.Foreground = p.colour(at, table[name], cur.Foreground)
		case "background":
			cur.Background = p.colour(at, table[name], cur.Background)
		default:
			p.warn(joinPath(at), "unknown setting %q", joinPath(at))
		}
	}
}

// table returns the value at path as a table, or false, with a Warning,
// when it is not one.
func (p *parser) table(path []string, value any) (map[string]any, bool) {
	table, ok := value.(map[string]any)
	if !ok {
		p.warn(joinPath(path), "%s must be a table", joinPath(path))
	}
	return table, ok
}

// colour returns the Colour value at path spells, or def, with a Warning,
// when value is not one.
func (p *parser) colour(path []string, value any, def Colour) Colour {
	at := joinPath(path)
	s, ok := value.(string)
	if !ok {
		p.warn(at, "%s must be a colour such as %s", at, colourExamples)
		return def
	}
	if !isColour(s) {
		p.warn(at, "%s %q is not a colour such as %s", at, s, colourExamples)
		return def
	}
	return Colour(s)
}

// colourExamples is how a Warning shows what a colour looks like.
const colourExamples = `"1" or "#ff5f87"`

// isColour reports whether s is an ANSI colour number from 0 to 255, or a
// hex colour of three or six digits after a #.
func isColour(s string) bool {
	digits, base, maxValue := s, 10, uint64(255)
	if hex, ok := strings.CutPrefix(s, "#"); ok {
		if len(hex) != 3 && len(hex) != 6 {
			return false
		}
		digits, base, maxValue = hex, 16, 1<<24-1
	}
	// ParseUint takes no sign, so "-1" and "+1" are not colours.
	n, err := strconv.ParseUint(digits, base, 32)
	return err == nil && n <= maxValue
}
