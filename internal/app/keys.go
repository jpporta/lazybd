package app

import (
	"strings"
	"unicode"
	"unicode/utf8"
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

	actRefresh action = "refresh"
	actHelp    action = "help"
	actQuit    action = "quit"
)

// actionDef is one row of the action table: an action, the keys it is bound
// to by default, and what the help screen says it does.
type actionDef struct {
	name action
	keys []string
	does string
}

// actionGroup is a headed group of actions on the help screen.
type actionGroup struct {
	heading string
	actions []actionDef
}

// actionTable is every action lazybd has, in the order the help screen lists
// them, with its default keys. Key handling and the help screen both read
// it. A key is spelled as Bubble Tea names a key press; a doubled character,
// as for top, is that character pressed twice in a row.
//
// Enter, Esc and Backspace inside overlays and the text filter, the digits of
// the priority prompt and ctrl+c, which always quits, are not actions: no
// binding can take them away.
var actionTable = []actionGroup{
	{heading: "Navigation", actions: []actionDef{
		{actDown, []string{"j"}, "move the cursor down, or scroll the detail page down"},
		{actUp, []string{"k"}, "move the cursor up, or scroll the detail page up"},
		{actTop, []string{"gg"}, "move to the first row, or the top of the detail page"},
		{actBottom, []string{"G"}, "move to the last row, or the bottom of the detail page"},
		{actHalfPageDown, []string{"ctrl+d"}, "move down half a page"},
		{actHalfPageUp, []string{"ctrl+u"}, "move up half a page"},
		{actDrillIn, []string{"l"}, "drill into the row under the cursor"},
		{actGoUp, []string{"h", "-"}, "go up one level"},
		{actBack, []string{"-"}, "back from the detail page"},
		{actOpenDetail, []string{"enter"}, "open the detail page of the row under the cursor"},
		{actCloseOverlay, []string{"esc"}, "close what is open on top, or clear the text filter"},
	}},
	{heading: "Actions", actions: []actionDef{
		{actAssignToMe, []string{"a"}, "assign to Me, or unassign when assigned to Me"},
		{actPickAssignee, []string{"A"}, "pick an Assignee"},
		{actSetStatus, []string{"t"}, "set the status"},
		{actSetPriority, []string{"p"}, "set the priority"},
		{actCloseOrReopen, []string{"d"}, "close, or reopen a Closed Issue"},
		{actCopyID, []string{"y"}, "copy the id"},
		{actCopyPrompt, []string{"Y"}, "copy /implement-spec and the id"},
	}},
	{heading: "Filters", actions: []actionDef{
		{actFilterText, []string{"/"}, "filter by id and title; Enter keeps it, Esc clears it"},
		{actFilterReady, []string{"R"}, "show only Ready Issues"},
		{actFilterMine, []string{"m"}, "show only Issues assigned to Me"},
		{actFilterStatus, []string{"f"}, "show only one status, or any status again"},
		{actToggleClosed, []string{"c"}, "show or hide Closed Issues"},
	}},
	{heading: "General", actions: []actionDef{
		{actRefresh, []string{"r"}, "refresh now"},
		{actHelp, []string{"?"}, "show or close this help"},
		{actQuit, []string{"q"}, "quit"},
	}},
}

// keyMap is the keys each action is bound to.
type keyMap map[action][]string

// defaultKeys returns the keys the action table binds each action to.
func defaultKeys() keyMap {
	keys := keyMap{}
	for _, group := range actionTable {
		for _, a := range group.actions {
			keys[a.name] = a.keys
		}
	}
	return keys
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
	for _, group := range actionTable {
		for _, a := range group.actions {
			for _, bound := range k[a.name] {
				switch {
				case bound == key:
					p.actions = append(p.actions, a.name)
				case doubled(bound) && bound[:1] == key:
					begins = true
					if pending == key {
						completes = true
						p.actions = append(p.actions, a.name)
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

// doubled reports whether key is one character pressed twice, such as gg.
func doubled(key string) bool {
	return len(key) == 2 && key[0] == key[1]
}

// keyLabel returns key as the help screen spells it: ctrl+d as ctrl-d, a
// named key such as enter capitalised, and a character or a doubled
// character as it is.
func keyLabel(key string) string {
	switch {
	case strings.Contains(key, "+") && len(key) > 1:
		return strings.ReplaceAll(key, "+", "-")
	case utf8.RuneCountInString(key) <= 1 || doubled(key):
		return key
	}
	r, size := utf8.DecodeRuneInString(key)
	return string(unicode.ToUpper(r)) + key[size:]
}
