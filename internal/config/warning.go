package config

import "fmt"

// Warning is a mistake in the config file: what is wrong, and the line it is
// on, or 0 when it concerns the whole file.
type Warning struct {
	Line    int
	Message string
}

// String cites the file and line, as config.toml:12: unknown setting
// "refresh".
func (w Warning) String() string {
	if w.Line == 0 {
		return fmt.Sprintf("%s: %s", FileName, w.Message)
	}
	return fmt.Sprintf("%s:%d: %s", FileName, w.Line, w.Message)
}
