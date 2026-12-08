package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// DefaultFile returns the default config file: every setting at its
// built-in default, each explained by the comment above it. A setting with
// no default, such as a colour lazybd does not set, is shown commented out
// with an example value. Redirected into place, it is a working config file
// to start from.
func DefaultFile() string {
	d := Default()
	var b strings.Builder
	fmt.Fprintf(&b, `# lazybd's config file.
#
# lazybd reads it from $XDG_CONFIG_HOME/lazybd/config.toml, or from
# ~/.config/lazybd/config.toml when XDG_CONFIG_HOME is unset. Every setting is
# optional: one left out keeps the default shown here. A mistake never stops
# lazybd from starting: that setting keeps its default, and lazybd shows a
# warning, which the help screen (?) lists in full.

# How often lazybd reloads the Issues from bd on its own, as a duration such as
# "500ms", "3s" or "1m". It must be longer than zero.
refresh_interval = %q

# The command every copy runs, with the copied text on its standard input: the
# program, then its arguments, such as ["wl-copy"] on Wayland or
# ["xclip", "-selection", "clipboard"] on X11.
clipboard = %s

# How the screen is arranged: "single" shows one view at a time, a listing or
# the detail page of one Issue; "panel" shows the listing with the detail of
# the Issue under the cursor in a column beside it; "miller" shows the level
# drilled in from, the listing and the detail of the Issue under the cursor in
# three columns. A terminal narrower than %d columns for "panel", or %d for
# "miller", or one leaving the listing fewer than %d columns beside the detail
# column at detail_width, shows "single" until it widens. R reloads this file
# and switches layout at once.
layout = %q

# The side of the listing the detail column is on in the panel layout: "left"
# or "right".
detail_position = %q

# The share of the screen's width the detail column takes in the panel and
# miller layouts, as a percentage from %d to %d.
detail_width = %d

# The filters lazybd launches with. They apply only at launch: their keys still
# toggle them afterwards.
[startup]
# Show Closed Issues too.
show_closed = %t
# Show only Ready Issues.
ready = %t
# Show only the Issues assigned to Me.
mine = %t
`, d.RefreshInterval.String(), tomlStrings(d.Clipboard), MinPanelWidth, MinMillerWidth, MinListingWidth, d.Layout, d.DetailPosition, MinDetailWidth, MaxDetailWidth, d.DetailWidth,
		d.Startup.ShowClosed, d.Startup.Ready, d.Startup.Mine)
	b.WriteString(keysTable(d.Keys))
	writeCopyActions(&b, d.Copy)
	writeColors(&b, d.Theme)
	return b.String()
}

// keysTable returns the default file's [keys] table, listing every action
// with keys, its default keys.
func keysTable(keys map[string][]string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `
# The keys each action is bound to. An action listed here has exactly the keys
# listed, any number of them; an action left out keeps its default keys. A key
# listed here is taken from any action left out that has it by default. Two
# listed actions given the same key both keep their default keys instead. The
# one exception is a key two actions both have by default, as go_up and back
# have "-": they act in different views, so both keep it. The keys of the copy
# actions, after this table, count as listed here when an entry gives them.
#
# A key is a character, such as "j", "G" or "?", or a named key, after any of
# the modifiers ctrl, alt, shift, meta, hyper and super, each followed by +,
# as in "ctrl+a" or "alt+j". A character is written as it is typed: "M", not
# "shift+m". After a modifier, an upper-case letter is its lower-case letter
# with shift, as in "alt+shift+g". top also accepts one character pressed
# twice in a row, such as "gg". The named keys are:
%s#
# Whatever is bound here, Enter and Esc keep working in menus, pickers and the
# text filter, and ctrl+c always quits.
[keys]
`, commentLines(strings.Join(namedKeys, ", ")+"."))
	for _, group := range ActionGroups() {
		fmt.Fprintf(&b, "\n# %s\n#\n", group.Heading)
		for _, a := range group.Actions {
			quoted := make([]string, len(keys[a.Name]))
			for i, k := range keys[a.Name] {
				quoted[i] = fmt.Sprintf("%q", k)
			}
			fmt.Fprintf(&b, "# %s\n%s = [%s]\n", capitalise(a.Does), a.Name, strings.Join(quoted, ", "))
		}
	}
	return b.String()
}

// writeCopyActions writes the [[copy]] entries of the default file for the
// copy actions copies.
func writeCopyActions(b *strings.Builder, copies []CopyAction) {
	b.WriteString(`
# The copy actions. Each copies a text about the Issue under the cursor, or the
# Issue whose detail page is open, built from its template: any text, newlines
# included, in which each placeholder below, written between braces, is
# replaced by the Issue's own value. A placeholder can appear any number of
# times. One whose value the Issue lacks is replaced by nothing.
#
`)
	for _, p := range placeholders {
		b.WriteString(strings.Replace(commentLines("{"+p.name+"} "+p.means), "# ", "#   ", 1))
	}
	b.WriteString(`#
# An entry named for one of the copy actions below changes what it gives of
# that action, and an entry giving it no keys, as in keys = [], removes it. An
# entry with any other name adds a copy action, which needs keys and a
# template.
`)
	for _, c := range copies {
		fmt.Fprintf(b, "\n# A copy action.\n[[copy]]\n# The copy action's name.\nname = %q\n", c.Name)
		fmt.Fprintf(b, "# The keys it is bound to, written as in the [keys] table.\nkeys = %s\n", tomlStrings(c.Keys))
		fmt.Fprintf(b, "# The text it copies.\ntemplate = %q\n", c.Template)
	}
}

// commentLines returns text as comment lines of at most 79 columns, each
// ending in a newline.
func commentLines(text string) string {
	var b strings.Builder
	line := "#"
	for _, word := range strings.Fields(text) {
		if len(line)+1+len(word) > 79 {
			b.WriteString(line + "\n")
			line = "#"
		}
		line += " " + word
	}
	b.WriteString(line + "\n")
	return b.String()
}

// capitalise returns s with its first letter upper case.
func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// exampleColour is the value a colour setting with no default is shown
// with, commented out.
const exampleColour = "6"

// writeColors writes the [colors] and [colors.status] tables of the default
// file for the theme t.
func writeColors(b *strings.Builder, t Theme) {
	b.WriteString(`
# The colour of each part of the screen, as an ANSI colour number from "0" to
# "255", or a hex colour such as "#ff5f87". The numbers 0 to 15 are your
# terminal theme's own colours. A part with no colour keeps lazybd's usual look.
[colors]
`)
	for _, r := range roles {
		fmt.Fprintf(b, "# The colour of %s.\n", r.colours)
		writeColour(b, r.name, *r.colour(&t))
	}
	b.WriteString("# The colours of the row under the cursor, which is in reverse video unless it\n")
	b.WriteString("# has a colour.\n")
	if t.Cursor.HasColour() {
		fmt.Fprintf(b, "cursor = { foreground = %q, background = %q }\n", t.Cursor.Foreground, t.Cursor.Background)
	} else {
		b.WriteString(`# cursor = { foreground = "0", background = "6" }` + "\n")
	}
	b.WriteString(`
# The colour of each status, by name. A custom status has no colour until it is
# given one here, as "shipped" is in the example at the end.
[colors.status]
`)
	for _, name := range slices.Sorted(maps.Keys(t.Status)) {
		fmt.Fprintf(b, "# The colour of the status %s.\n", name)
		writeColour(b, name, t.Status[name])
	}
	b.WriteString("# A custom status, coloured.\n")
	writeColour(b, "shipped", "")
}

// writeColour writes the colour setting name, set to c, or commented out
// with an example value when c is no colour.
func writeColour(b *strings.Builder, name string, c Colour) {
	if c == "" {
		fmt.Fprintf(b, "# %s = %q\n", name, exampleColour)
		return
	}
	fmt.Fprintf(b, "%s = %q\n", name, c)
}
