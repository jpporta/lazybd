package config

import (
	"fmt"
	"strings"
)

// DefaultFile returns the default config file: every setting at its
// built-in default, each explained by the comment above it. Redirected into
// place, it is a working config file to start from.
func DefaultFile() string {
	d := Default()
	return fmt.Sprintf(`# lazybd's config file.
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

# The filters lazybd launches with. They apply only at launch: their keys still
# toggle them afterwards.
[startup]
# Show Closed Issues too.
show_closed = %t
# Show only Ready Issues.
ready = %t
# Show only the Issues assigned to Me.
mine = %t
%s`, d.RefreshInterval.String(), tomlStrings(d.Clipboard), d.Startup.ShowClosed, d.Startup.Ready, d.Startup.Mine, keysTable(d.Keys))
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
# have "-": they act in different views, so both keep it.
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
