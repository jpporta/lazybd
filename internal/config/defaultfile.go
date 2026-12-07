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
`, d.RefreshInterval.String())
}
