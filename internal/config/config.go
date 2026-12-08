// Package config owns lazybd's config file: the settings' names and types,
// their built-in defaults, parsing the file's TOML text into a Config with a
// Warning for each mistake, and printing the commented default file. The
// default file and the help screen describe the actions alike, so this
// package also holds the actions' help wording and groups, and spells keys
// as Bubble Tea names key presses. It imports neither the application nor
// Bubble Tea: the application applies the Config.
package config

import (
	"time"
)

// FileName is the config file's name, as Warnings cite it.
const FileName = "config.toml"

// Config is every setting lazybd reads from its config file.
type Config struct {
	// RefreshInterval is how often lazybd reloads the snapshot on its own.
	RefreshInterval time.Duration
	// Clipboard is the command every copy runs with the copied text on its
	// standard input: the program, then its arguments.
	Clipboard []string
	// Startup is the filters lazybd launches with.
	Startup Startup
	// Keys are the keys each action, by the name ActionGroups gives it, is
	// bound to.
	Keys map[string][]string
	// Copy are the copy actions, in the order the help screen lists them.
	Copy []CopyAction
	// Theme is the colour of each part of the screen.
	Theme Theme
	// Layout is how the screen is arranged.
	Layout Layout
	// DetailPosition is the side of the listing the detail column is on in
	// the panel layout.
	DetailPosition Side
	// DetailWidth is the share of the terminal's width, as a percentage from
	// MinDetailWidth to MaxDetailWidth, the detail column takes in the panel
	// and miller layouts.
	DetailWidth int
}

// Layout is how the screen is arranged.
type Layout string

const (
	// SingleLayout shows one view at a time, filling the screen: a listing,
	// or the detail page of one Issue.
	SingleLayout Layout = "single"
	// PanelLayout shows the listing with the detail of the Issue under the
	// cursor in a column beside it.
	PanelLayout Layout = "panel"
	// MillerLayout shows three columns: the listing of the level drilled in
	// from, the current listing, and the detail of the Issue under the
	// cursor.
	MillerLayout Layout = "miller"
)

// Side is a side of the screen.
type Side string

const (
	// Left is the screen's left side.
	Left Side = "left"
	// Right is the screen's right side.
	Right Side = "right"
)

// MinDetailWidth and MaxDetailWidth bound DetailWidth, so that both the
// listing and the detail column keep room to show something.
const MinDetailWidth, MaxDetailWidth = 10, 90

// MinPanelWidth and MinMillerWidth are the narrowest terminals, in columns,
// the panel and miller layouts are shown in. MinListingWidth is the fewest
// columns either leaves the listing beside a detail column of DetailWidth:
// room for a row's marker, status, id, priority and a cut title, and what
// the miller layout leaves it at its narrowest at the default DetailWidth. A
// terminal too narrow for either shows the single layout until it widens.
const MinPanelWidth, MinMillerWidth, MinListingWidth = 80, 100, 32

// Startup is the filters lazybd launches with. Their keys still toggle them
// afterwards.
type Startup struct {
	// ShowClosed shows Closed Issues too.
	ShowClosed bool
	// Ready shows only Ready Issues.
	Ready bool
	// Mine shows only the Issues assigned to Me.
	Mine bool
}

// Default returns the built-in Config: what lazybd uses with no config
// file, and for each setting a file leaves out or gets wrong.
func Default() Config {
	return Config{
		RefreshInterval: 3 * time.Second, Clipboard: []string{"pbcopy"}, Keys: defaultKeys(), Copy: defaultCopyActions(), Theme: defaultTheme(),
		Layout: SingleLayout, DetailPosition: Right, DetailWidth: 50,
	}
}

// Source reads the config file. It returns the file's text, found false when
// there is no file, and err when there is a file it cannot read.
type Source func() (text string, found bool, err error)

// Load reads the config file through src and parses it. A nil src, or one
// finding no file, yields Default and no Warnings; a file src cannot read
// yields Default and a Warning saying why.
func Load(src Source) (Config, []Warning) {
	if src == nil {
		return Default(), nil
	}
	text, found, err := src()
	switch {
	case err != nil:
		return Default(), []Warning{{Message: "cannot read: " + err.Error()}}
	case !found:
		return Default(), nil
	}
	return Parse(text)
}
