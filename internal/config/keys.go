package config

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// namedKeys are the keys Bubble Tea names with a word rather than the
// character they type. The config module knows nothing about Bubble Tea, so
// this copies the names lazybd accepts from Bubble Tea's own table;
// TestEveryNamedKeyIsSpelledAsBubbleTeaSpellsIt in the app package pins
// them to it.
var namedKeys = []string{
	"enter", "tab", "backspace", "esc", "space",
	"up", "down", "left", "right",
	"home", "end", "pgup", "pgdown", "insert", "delete",
	"f1", "f2", "f3", "f4", "f5", "f6", "f7", "f8", "f9", "f10", "f11", "f12",
}

// NamedKeys returns the keys a key string names with a word, such as enter,
// rather than the character they type.
func NamedKeys() []string {
	return slices.Clone(namedKeys)
}

// modifiers are the modifiers a key string can hold, in the order Bubble Tea
// spells them.
var modifiers = []string{"ctrl", "alt", "shift", "meta", "hyper", "super"}

// parseKey returns s spelled as Bubble Tea spells the key press, its
// modifiers in Bubble Tea's order, and false when s is not a key. A key is
// one character other than a space, or a named key, after any modifiers
// joined to it with +, as ctrl+a, alt+j, enter or ?.
func parseKey(s string) (string, bool) {
	base, prefix := s, ""
	switch {
	case s == "+":
	case strings.HasSuffix(s, "++") && len(s) > 2:
		base, prefix = "+", strings.TrimSuffix(s, "++")
	default:
		if i := strings.LastIndex(s, "+"); i >= 0 {
			base, prefix = s[i+1:], s[:i]
		}
	}
	if !isBaseKey(base) {
		return "", false
	}
	if prefix == "" {
		return base, true
	}
	held := strings.Split(prefix, "+")
	for _, m := range held {
		if !slices.Contains(modifiers, m) {
			return "", false
		}
	}
	var parts []string
	for _, m := range modifiers {
		if slices.Contains(held, m) {
			parts = append(parts, m)
		}
	}
	return strings.Join(append(parts, base), "+"), true
}

// isBaseKey reports whether s is a key without modifiers: a named key, or
// one printable character other than a space.
func isBaseKey(s string) bool {
	if slices.Contains(namedKeys, s) {
		return true
	}
	r, size := utf8.DecodeRuneInString(s)
	return size == len(s) && r != utf8.RuneError && unicode.IsPrint(r) && !unicode.IsSpace(r)
}

// doubledOf returns the key a doubled key such as gg repeats, and false when
// key is not one printable character pressed twice.
func doubledOf(key string) (string, bool) {
	r, size := utf8.DecodeRuneInString(key)
	if size == 0 || key[size:] != string(r) || !isBaseKey(string(r)) || slices.Contains(namedKeys, string(r)) {
		return "", false
	}
	return string(r), true
}

// conflict reports whether keys a and b cannot both act alone: they are the
// same key, or one is the doubled form of the other, as gg and g are.
func conflict(a, b string) bool {
	if a == b {
		return true
	}
	if single, ok := doubledOf(a); ok && single == b {
		return true
	}
	single, ok := doubledOf(b)
	return ok && single == a
}

// shareDefaults reports whether actions a and b share a key by default, as
// go_up and back share -: they act in different views, so they may also
// share keys the file binds them to.
func shareDefaults(defaults map[string][]string, a, b string) bool {
	for _, ka := range defaults[a] {
		for _, kb := range defaults[b] {
			if conflict(ka, kb) {
				return true
			}
		}
	}
	return false
}

// boundKeys is an action the [keys] table binds: its name, the keys it lists
// and the key path of its entry, as joinPath spells it.
type boundKeys struct {
	name string
	keys []string
	path string
}

// keysTable applies the [keys] table, whose value is value, collecting the
// actions it binds for resolveKeys.
func (p *parser) keysTable(value any) {
	table, ok := value.(map[string]any)
	if !ok {
		p.warn(joinPath([]string{"keys"}), "keys must be a table")
		return
	}
	defaults := defaultKeys()
	for _, name := range p.inFileOrder([]string{"keys"}, table) {
		path := joinPath([]string{"keys", name})
		if _, ok := defaults[name]; !ok {
			p.warn(path, "unknown action %q", name)
			continue
		}
		if keys, ok := p.keyList(path, name, table[name]); ok {
			p.bound = append(p.bound, boundKeys{name: name, keys: keys, path: path})
		}
	}
}

// keyList returns the keys value, the entry at path binding the action
// name, lists, each spelled as Bubble Tea spells it, and false, with a
// Warning, when value is not an array of keys.
func (p *parser) keyList(path, name string, value any) ([]string, bool) {
	items, ok := value.([]any)
	if !ok {
		p.warn(path, "%s must be an array of keys such as [\"j\"]", path)
		return nil, false
	}
	keys := []string{}
	for _, item := range items {
		s, ok := item.(string)
		if !ok {
			p.warn(path, "%s must be an array of keys such as [\"j\"]", path)
			return nil, false
		}
		key, ok := parseKey(s)
		if _, isDoubled := doubledOf(s); !ok && isDoubled {
			if name != TopAction {
				p.warn(path, "%s: %q is not a key; only %s accepts a doubled key such as \"gg\"", path, s, TopAction)
				return nil, false
			}
			key, ok = s, true
		}
		if !ok {
			p.warn(path, "%s: %q is not a key", path, s)
			return nil, false
		}
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys, true
}

// resolveKeys sets the keys of every action from the actions the [keys]
// table binds. An action the table binds has exactly the keys it lists. A
// key it lists is taken from any action it leaves out that holds that key
// by default. Two actions the table binds to the same key are a Warning, and
// both keep their default keys. Actions that share a key by default, such as
// go_up and back, may share keys.
func (p *parser) resolveKeys() {
	defaults := defaultKeys()
	reverted := map[string]bool{}
	for j, b := range p.bound {
		for _, a := range p.bound[:j] {
			if shareDefaults(defaults, a.name, b.name) {
				continue
			}
			if key, ok := sharedKey(a.keys, b.keys); ok {
				p.warn(b.path, "actions %q and %q both use key %q, so both keep their default keys", a.name, b.name, key)
				reverted[a.name], reverted[b.name] = true, true
			}
		}
	}
	bound := map[string][]string{}
	for _, b := range p.bound {
		if !reverted[b.name] {
			bound[b.name] = b.keys
		}
	}
	keys := map[string][]string{}
	for name, def := range defaults {
		if own, ok := bound[name]; ok {
			keys[name] = own
			continue
		}
		keys[name] = slices.DeleteFunc(slices.Clone(def), func(key string) bool {
			for other, own := range bound {
				if !shareDefaults(defaults, name, other) && slices.ContainsFunc(own, func(k string) bool { return conflict(k, key) }) {
					return true
				}
			}
			return false
		})
	}
	p.config.Keys = keys
}

// sharedKey returns a key of b that conflicts with a key of a, and false
// when there is none.
func sharedKey(a, b []string) (string, bool) {
	for _, kb := range b {
		if slices.ContainsFunc(a, func(ka string) bool { return conflict(ka, kb) }) {
			return kb, true
		}
	}
	return "", false
}
