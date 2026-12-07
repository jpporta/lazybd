package config

import (
	"regexp"
	"slices"
	"strconv"
)

// CopyAction is a copy action: its name, the keys it is bound to, and the
// template of the text it copies.
type CopyAction struct {
	Name     string
	Keys     []string
	Template string
}

// defaultCopyActions returns the copy actions lazybd has without a config
// file, in the order the help screen lists them.
func defaultCopyActions() []CopyAction {
	return []CopyAction{
		{Name: "id", Keys: []string{"y"}, Template: "{id}"},
		{Name: "prompt", Keys: []string{"Y"}, Template: "/implement-spec {id}"},
	}
}

// Fields are what a template's placeholders stand for: the attributes of
// the Issue a copy action copies from, each as lazybd shows it, or "" when
// the Issue has none.
type Fields struct {
	ID, Title, Status, Type, Priority, Assignee, Parent string
}

// placeholder is a name a template can hold between braces: what it stands
// for, as the default file says, and its value in Fields.
type placeholder struct {
	name, means string
	value       func(Fields) string
}

// placeholders are every placeholder, in the order the default file lists
// them.
var placeholders = []placeholder{
	{"id", "the Issue's id", func(f Fields) string { return f.ID }},
	{"title", "its title", func(f Fields) string { return f.Title }},
	{"status", "its status, such as open", func(f Fields) string { return f.Status }},
	{"type", "its type, such as task or epic", func(f Fields) string { return f.Type }},
	{"priority", "its priority as lazybd shows it, such as P2", func(f Fields) string { return f.Priority }},
	{"assignee", "its Assignee, or nothing when it has none", func(f Fields) string { return f.Assignee }},
	{"parent", "the id of the Issue it is a Child of, or nothing when it has none", func(f Fields) string { return f.Parent }},
}

// placeholderPattern matches a name between braces. Braces around anything
// else, such as a space, are text.
var placeholderPattern = regexp.MustCompile(`\{([A-Za-z0-9_]+)\}`)

// Render returns template with each placeholder replaced by its value in f.
// A template the Config holds has only known placeholders; any other name
// between braces is left as it is.
func Render(template string, f Fields) string {
	return placeholderPattern.ReplaceAllStringFunc(template, func(match string) string {
		name := match[1 : len(match)-1]
		if i := slices.IndexFunc(placeholders, func(p placeholder) bool { return p.name == name }); i >= 0 {
			return placeholders[i].value(f)
		}
		return match
	})
}

// unknownPlaceholder returns the first name between braces in template that
// is not a placeholder, braces included, and false when there is none.
func unknownPlaceholder(template string) (string, bool) {
	for _, m := range placeholderPattern.FindAllStringSubmatch(template, -1) {
		if !slices.ContainsFunc(placeholders, func(p placeholder) bool { return p.name == m[1] }) {
			return m[0], true
		}
	}
	return "", false
}

// copyEntries applies the [[copy]] entries, whose value is value. An entry
// named for a default copy action replaces what it gives of that action; an
// entry with any other name adds a copy action. The keys an entry gives are
// collected for resolveKeys like those of the [keys] table.
func (p *parser) copyEntries(value any) {
	entries, ok := value.([]any)
	if !ok || !isTable(value) {
		p.warn(joinPath([]string{"copy"}), "copy must be entries, each written [[copy]]")
		return
	}
	actions := defaultKeys()
	seen := map[string]bool{}
	for i, e := range entries {
		at := []string{"copy", strconv.Itoa(i)}
		entry := e.(map[string]any)
		name, ok := entry["name"].(string)
		if !ok || name == "" {
			p.warn(joinPath(at), "copy entry %d needs a name", i+1)
			continue
		}
		label := joinPath([]string{"copy", name})
		nameAt := joinPath(append(slices.Clip(at), "name"))
		if _, isAction := actions[name]; isAction {
			p.warn(nameAt, "%s: %q is the name of an action", label, name)
			continue
		}
		if seen[name] {
			p.warn(nameAt, "%s: a copy action named %q is given already", label, name)
			continue
		}
		seen[name] = true
		p.copyEntry(at, label, name, entry)
	}
}

// copyEntry applies the [[copy]] entry at path, labelled label in Warnings,
// that names the copy action name.
func (p *parser) copyEntry(path []string, label, name string, entry map[string]any) {
	i := slices.IndexFunc(p.config.Copy, func(c CopyAction) bool { return c.Name == name })
	isNew := i < 0
	action := CopyAction{Name: name}
	if !isNew {
		action = p.config.Copy[i]
	}
	var keys []string
	hasKeys, valid := false, true
	for _, field := range p.inFileOrder(path, entry) {
		at := joinPath(append(slices.Clip(path), field))
		switch field {
		case "name":
		case "keys":
			var ok bool
			if keys, ok = p.keyList(at, label+".keys", name, entry[field]); ok {
				hasKeys = true
			} else {
				valid = false
			}
		case "template":
			template, ok := entry[field].(string)
			if !ok {
				p.warn(at, "%s.template must be a string", label)
				valid = false
				continue
			}
			if unknown, ok := unknownPlaceholder(template); ok {
				p.warn(at, "%s: unknown placeholder %q", label, unknown)
				valid = false
				continue
			}
			action.Template = template
		default:
			p.warn(at, "unknown setting %q", label+"."+field)
		}
	}
	switch {
	case !isNew:
		// A mistake leaves what it concerns at its default.
		p.config.Copy[i] = action
	case !valid:
		// A new copy action with a mistake is left out.
		return
	case action.Template == "":
		p.warn(joinPath(path), "%s: a new copy action needs a template", label)
		return
	case !hasKeys:
		p.warn(joinPath(path), "%s: a new copy action needs keys", label)
		return
	default:
		p.config.Copy = append(p.config.Copy, action)
	}
	if hasKeys {
		p.bound = append(p.bound, boundKeys{name: name, keys: keys, path: joinPath(append(slices.Clip(path), "keys"))})
	}
}
