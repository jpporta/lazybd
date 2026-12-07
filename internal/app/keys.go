package app

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jpporta/lazybd/internal/config"
)

// action is something a key does, named as the help screen groups it. Each
// view decides what an action means there: back, for instance, acts only on
// the detail page.
type action string

// The actions a key can be bound to.
const (
	actDown         action = "down"
	actUp           action = "up"
	actTop          action = "top"
	actBottom       action = "bottom"
	actHalfPageDown action = "half_page_down"
	actHalfPageUp   action = "half_page_up"
	actDrillIn      action = "drill_in"
	actGoUp         action = "go_up"
	actBack         action = "back"
	actOpenDetail   action = "open_detail"
	actCloseOverlay action = "close_overlay"

	actAssignToMe    action = "assign_to_me"
	actPickAssignee  action = "pick_assignee"
	actSetStatus     action = "set_status"
	actSetPriority   action = "set_priority"
	actCloseOrReopen action = "close_or_reopen"
	actCopyID        action = "id"
	actCopyPrompt    action = "prompt"

	actFilterText   action = "filter_text"
	actFilterReady  action = "filter_ready"
	actFilterMine   action = "filter_mine"
	actFilterStatus action = "filter_status"
	actToggleClosed action = "toggle_closed"

	actRefresh      action = "refresh"
	actReloadConfig action = "reload_config"
	actHelp         action = "help"
	actQuit         action = "quit"
)

// keyMap is the keys each action is bound to.
type keyMap map[action][]string

// newKeyMap returns the key map of keys, the keys the Config binds each
// action to by name.
func newKeyMap(keys map[string][]string) keyMap {
	k := keyMap{}
	for name, bound := range keys {
		k[action(name)] = bound
	}
	return k
}

// press is a key press as the views handle it.
type press struct {
	key string
	// text is what the key types, or "" for a key that types nothing.
	text string
	// actions are the actions the press triggers, each view acting on those
	// it has a meaning for.
	actions []action
}

// is reports whether p triggers a.
func (p press) is(a action) bool {
	for _, b := range p.actions {
		if b == a {
			return true
		}
	}
	return false
}

// press returns the press of key, typing text, given the key pressed just
// before it when that began a doubled key, or "" when it did not. It also
// returns what to keep as pending for the next press: key when it begins a
// doubled key and does not complete one.
func (k keyMap) press(key, text, pending string) (p press, nextPending string) {
	p = press{key: key, text: text}
	completes, begins := false, false
	for _, group := range config.ActionGroups() {
		for _, a := range group.Actions {
			name := action(a.Name)
			for _, bound := range k[name] {
				single, isDoubled := doubledOf(bound)
				switch {
				case bound == key:
					p.actions = append(p.actions, name)
				case isDoubled && single == key:
					begins = true
					if pending == key {
						completes = true
						p.actions = append(p.actions, name)
					}
				}
			}
		}
	}
	if begins && !completes {
		nextPending = key
	}
	return p, nextPending
}

// doubledOf returns the character a doubled key such as gg repeats, and
// false when key is not one character pressed twice.
func doubledOf(key string) (string, bool) {
	r, size := utf8.DecodeRuneInString(key)
	if size == 0 || key[size:] != string(r) {
		return "", false
	}
	return string(r), true
}

// keyLabel returns key as the help screen spells it: ctrl+d as ctrl-d, a
// named key such as enter capitalised, and a character or a doubled
// character as it is.
func keyLabel(key string) string {
	if _, ok := doubledOf(key); ok || utf8.RuneCountInString(key) <= 1 {
		return key
	}
	// The last character is the key itself even when it is a +.
	if i := strings.LastIndex(key[:len(key)-1], "+"); i >= 0 {
		return strings.ReplaceAll(key[:i], "+", "-") + "-" + key[i+1:]
	}
	r, size := utf8.DecodeRuneInString(key)
	return string(unicode.ToUpper(r)) + key[size:]
}
