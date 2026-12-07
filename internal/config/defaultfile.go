package config

import "fmt"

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
`, d.RefreshInterval.String(), tomlStrings(d.Clipboard), d.Startup.ShowClosed, d.Startup.Ready, d.Startup.Mine)
}
