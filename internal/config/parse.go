package config

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

// Parse parses text, the config file's TOML, into a Config. It never fails:
// a setting text leaves out or gets wrong keeps its default, and each mistake
// is reported as a Warning, in the order of the lines they are on. Text that
// is not valid TOML yields Default and a single Warning.
func Parse(text string) (Config, []Warning) {
	var doc map[string]any
	if err := toml.Unmarshal([]byte(text), &doc); err != nil {
		return Default(), []Warning{invalidTOML(err)}
	}
	p := parser{lines: keyLines(text), config: Default()}
	for _, name := range p.inFileOrder(nil, doc) {
		p.setting(name, doc[name])
	}
	p.resolveKeys()
	slices.SortStableFunc(p.warnings, func(a, b Warning) int { return cmp.Compare(a.Line, b.Line) })
	return p.config, p.warnings
}

// invalidTOML returns the Warning for text that is not valid TOML.
func invalidTOML(err error) Warning {
	var line int
	if decodeErr, ok := errors.AsType[*toml.DecodeError](err); ok {
		line, _ = decodeErr.Position()
	}
	return Warning{Line: line, Message: "invalid TOML, so every setting keeps its default: " + strings.TrimPrefix(err.Error(), "toml: ")}
}

// parser applies a decoded file's settings to config, collecting a Warning
// for each mistake.
type parser struct {
	// lines maps each key path in the file, as joinPath spells it, to the
	// line it is first on.
	lines    map[string]int
	config   Config
	warnings []Warning
	// bound are the actions the [keys] table binds, in file order.
	bound []boundKeys
}

// setting applies the top-level setting name, whose value is value.
func (p *parser) setting(name string, value any) {
	path := joinPath([]string{name})
	switch name {
	case "refresh_interval":
		p.config.RefreshInterval = p.duration(path, value, p.config.RefreshInterval)
	case "keys":
		p.keysTable(value)
	case "clipboard":
		p.config.Clipboard = p.command(path, value, p.config.Clipboard)
	case "startup":
		p.startup(path, value)
	case "colors":
		p.colors([]string{name}, value)
	case "copy":
		p.copyEntries(value)
	case "layout":
		p.config.Layout = oneOf(p, path, value, p.config.Layout, SingleLayout, PanelLayout, MillerLayout)
	case "detail_position":
		p.config.DetailPosition = oneOf(p, path, value, p.config.DetailPosition, Left, Right)
	case "detail_width":
		p.config.DetailWidth = p.percentage(path, value, p.config.DetailWidth)
	default:
		kind := "setting"
		if isTable(value) {
			kind = "table"
		}
		p.warn(path, "unknown %s %q", kind, name)
	}
}

// duration returns the positive duration value at path, as joinPath spells
// it, spells, or def, with a Warning, when value is not one.
func (p *parser) duration(path string, value any, def time.Duration) time.Duration {
	s, ok := value.(string)
	if !ok {
		p.warn(path, "%s must be a duration such as %q", path, def.String())
		return def
	}
	d, err := time.ParseDuration(s)
	switch {
	case err != nil:
		p.warn(path, "%s %q is not a duration such as %q", path, s, def.String())
		return def
	case d <= 0:
		p.warn(path, "%s %q must be longer than zero", path, s)
		return def
	}
	return d
}

// startup applies the [startup] table at path, as joinPath spells it, whose
// value is value.
func (p *parser) startup(path string, value any) {
	table, ok := value.(map[string]any)
	if !ok {
		p.warn(path, "%s must be a table of show_closed, ready and mine", path)
		return
	}
	filters := map[string]*bool{
		"show_closed": &p.config.Startup.ShowClosed,
		"ready":       &p.config.Startup.Ready,
		"mine":        &p.config.Startup.Mine,
	}
	for name, v := range table {
		at := joinPath([]string{"startup", name})
		filter, known := filters[name]
		if !known {
			p.warn(at, "unknown setting %q", at)
			continue
		}
		*filter = p.boolean(at, v, *filter)
	}
}

// oneOf returns the value at path, as joinPath spells it, when it is one of
// the strings choices, or def, with a Warning, when it is not.
func oneOf[T ~string](p *parser, path string, value any, def T, choices ...T) T {
	quoted := make([]string, len(choices))
	for i, c := range choices {
		quoted[i] = strconv.Quote(string(c))
	}
	allowed := strings.Join(quoted[:len(quoted)-1], ", ") + " or " + quoted[len(quoted)-1]
	s, ok := value.(string)
	if !ok {
		p.warn(path, "%s must be %s", path, allowed)
		return def
	}
	if !slices.Contains(choices, T(s)) {
		p.warn(path, "%s %q must be %s", path, s, allowed)
		return def
	}
	return T(s)
}

// percentage returns the value at path, as joinPath spells it, when it is
// a whole number from MinDetailWidth to MaxDetailWidth, or def, with a
// Warning, when it is not.
func (p *parser) percentage(path string, value any, def int) int {
	n, ok := value.(int64)
	if !ok || n < MinDetailWidth || n > MaxDetailWidth {
		p.warn(path, "%s must be a percentage from %d to %d, such as %d", path, MinDetailWidth, MaxDetailWidth, def)
		return def
	}
	return int(n)
}

// boolean returns the boolean value at path, as joinPath spells it, or def,
// with a Warning, when value is not one.
func (p *parser) boolean(path string, value any, def bool) bool {
	b, ok := value.(bool)
	if !ok {
		p.warn(path, "%s must be true or false", path)
		return def
	}
	return b
}

// command returns the command value at path, as joinPath spells it, spells:
// an array of strings, the program first, whose program is not empty. It
// returns def, with a Warning, when value is not one.
func (p *parser) command(path string, value any, def []string) []string {
	values, _ := value.([]any)
	argv := make([]string, 0, len(values))
	for _, v := range values {
		s, ok := v.(string)
		if !ok {
			break
		}
		argv = append(argv, s)
	}
	if len(argv) == 0 || len(argv) != len(values) || argv[0] == "" {
		p.warn(path, "%s must be a command and its arguments, such as %s", path, tomlStrings(def))
		return def
	}
	return argv
}

// tomlStrings spells values as a TOML array of strings, as
// ["xclip", "-selection"].
func tomlStrings(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = strconv.Quote(v)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// warn adds a Warning about the key at path, as joinPath spells it.
func (p *parser) warn(path, format string, args ...any) {
	p.warnings = append(p.warnings, Warning{Line: p.lines[path], Message: fmt.Sprintf(format, args...)})
}

// inFileOrder returns the keys of table, the table at path, in the order of
// the lines they are first on, so that settings apply in file order.
func (p *parser) inFileOrder(path []string, table map[string]any) []string {
	names := make([]string, 0, len(table))
	for name := range table {
		names = append(names, name)
	}
	line := func(name string) int { return p.lines[joinPath(append(slices.Clip(path), name))] }
	slices.SortFunc(names, func(a, b string) int {
		lineA, lineB := line(a), line(b)
		return cmp.Or(cmp.Compare(lineA, lineB), cmp.Compare(a, b))
	})
	return names
}

// isTable reports whether value is a TOML table or array of tables.
func isTable(value any) bool {
	switch v := value.(type) {
	case map[string]any:
		return true
	case []any:
		return len(v) > 0 && !slices.ContainsFunc(v, func(e any) bool { return !isTable(e) })
	}
	return false
}

// keyLines maps each key path in text, valid TOML, to the line it is first
// on. A path joins its keys with dots, quoting any key that is not bare, and
// an array of tables' entries are numbered from 0, as colors.status.open or
// copy.1.name.
func keyLines(text string) map[string]int {
	lines := map[string]int{}
	p := unstable.Parser{}
	p.Reset([]byte(text))
	// arrays counts the entries of each array of tables so far.
	arrays := map[string]int{}
	var table []string
	for p.NextExpression() {
		expr := p.Expression()
		switch expr.Kind {
		case unstable.Table, unstable.ArrayTable:
			key := expr.Key()
			table = recordKey(lines, &p, nil, &key)
			if expr.Kind == unstable.ArrayTable {
				at := joinPath(table)
				table = append(table, strconv.Itoa(arrays[at]))
				arrays[at]++
				record(lines, table, p.Shape(expr.Child().Raw).Start.Line)
			}
		case unstable.KeyValue:
			recordKeyValue(lines, &p, table, expr)
		}
	}
	return lines
}

// recordKeyValue records the line of the key-value expr under the path
// prefix, and of every key in an inline table it holds.
func recordKeyValue(lines map[string]int, p *unstable.Parser, prefix []string, expr *unstable.Node) {
	key := expr.Key()
	path := recordKey(lines, p, prefix, &key)
	if value := expr.Value(); value.Kind == unstable.InlineTable {
		for it := value.Children(); it.Next(); {
			recordKeyValue(lines, p, path, it.Node())
		}
	}
}

// recordKey records the line of each part of the dotted key under prefix
// that has none yet, and returns the key's whole path.
func recordKey(lines map[string]int, p *unstable.Parser, prefix []string, key *unstable.Iterator) []string {
	path := slices.Clone(prefix)
	for key.Next() {
		part := key.Node()
		path = append(path, string(part.Data))
		record(lines, path, p.Shape(part.Raw).Start.Line)
	}
	return path
}

// record records that path is on line, unless it was on an earlier one.
func record(lines map[string]int, path []string, line int) {
	if _, ok := lines[joinPath(path)]; !ok {
		lines[joinPath(path)] = line
	}
}

// joinPath joins the keys of a path with dots, quoting any key that is not
// bare.
func joinPath(path []string) string {
	parts := make([]string, len(path))
	for i, key := range path {
		parts[i] = key
		if key == "" || strings.ContainsFunc(key, func(r rune) bool { return !isBare(r) }) {
			parts[i] = strconv.Quote(key)
		}
	}
	return strings.Join(parts, ".")
}

// isBare reports whether r may appear in a bare TOML key.
func isBare(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_'
}
