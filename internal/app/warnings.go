package app

import (
	"fmt"

	"github.com/jpporta/lazybd/internal/config"
)

// warningMessage returns the message reporting warnings, the mistakes in the
// config file: the first, with a count of the others, which help lists. It
// returns no message when there are none.
func warningMessage(warnings []config.Warning) message {
	if len(warnings) == 0 {
		return message{}
	}
	text := warnings[0].String()
	if more := len(warnings) - 1; more > 0 {
		text += fmt.Sprintf(" (+%d more, see ?)", more)
	}
	return message{text: text, failed: true}
}

// warningLines returns the lines help lists at its top for warnings, each
// wrapped to width columns, or none when there are no warnings.
func (th theme) warningLines(warnings []config.Warning, width int) []string {
	if len(warnings) == 0 {
		return nil
	}
	lines := []string{"", th.heading.Render("Config warnings")}
	for _, w := range warnings {
		lines = append(lines, renderLines(th.failure, wrap(w.String(), width))...)
	}
	return lines
}
