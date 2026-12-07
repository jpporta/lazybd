// Package config owns lazybd's config file: the settings' names and types,
// their built-in defaults, parsing the file's TOML text into a Config with a
// Warning for each mistake, and printing the commented default file. It
// knows nothing about the application that applies the Config.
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
	// Keys are the keys each action, by the name ActionGroups gives it, is
	// bound to.
	Keys map[string][]string
}

// Default returns the built-in Config: what lazybd uses with no config
// file, and for each setting a file leaves out or gets wrong.
func Default() Config {
	return Config{RefreshInterval: 3 * time.Second, Keys: defaultKeys()}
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
