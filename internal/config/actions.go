package config

// Action is something a key does: its name in the [keys] table, the keys it
// is bound to by default, and what it does, as the help screen and the
// default file say.
type Action struct {
	Name string
	Keys []string
	Does string
}

// ActionGroup is a headed group of actions, as the help screen and the
// default file list them.
type ActionGroup struct {
	Heading string
	Actions []Action
}

// IssueActionsHeading is the heading of the group of actions on an Issue,
// which the help screen lists the copy actions under.
const IssueActionsHeading = "Actions"

// TopAction is the one action that accepts a doubled key, such as gg.
const TopAction = "top"

// ActionGroups returns every action lazybd has, in the order the help screen
// lists them, with its default keys. A key is spelled as Bubble Tea names a
// key press; a doubled character, as for top, is that character pressed
// twice in a row.
//
// Enter, Esc and Backspace inside overlays and the text filter, the digits of
// the priority prompt and ctrl+c, which always quits, are not actions: no
// binding can take them away.
func ActionGroups() []ActionGroup {
	return []ActionGroup{
		{Heading: "Navigation", Actions: []Action{
			{"down", []string{"j"}, "move the cursor down, or scroll the detail page down"},
			{"up", []string{"k"}, "move the cursor up, or scroll the detail page up"},
			{TopAction, []string{"gg"}, "move to the first row, or the top of the detail page"},
			{"bottom", []string{"G"}, "move to the last row, or the bottom of the detail page"},
			{"half_page_down", []string{"ctrl+d"}, "move down half a page"},
			{"half_page_up", []string{"ctrl+u"}, "move up half a page"},
			{"drill_in", []string{"l"}, "drill into the row under the cursor"},
			{"go_up", []string{"h", "-"}, "go up one level"},
			{"back", []string{"-"}, "back from the detail page"},
			{"open_detail", []string{"enter"}, "open the detail page of the row under the cursor"},
			{"close_overlay", []string{"esc"}, "close what is open on top, or clear the text filter"},
		}},
		{Heading: IssueActionsHeading, Actions: []Action{
			{"assign_to_me", []string{"a"}, "assign to Me, or unassign when assigned to Me"},
			{"pick_assignee", []string{"A"}, "pick an Assignee"},
			{"set_status", []string{"t"}, "set the status"},
			{"set_priority", []string{"p"}, "set the priority"},
			{"close_or_reopen", []string{"d"}, "close, or reopen a Closed Issue"},
		}},
		{Heading: "Filters", Actions: []Action{
			{"filter_text", []string{"/"}, "filter by id and title; Enter keeps it, Esc clears it"},
			{"filter_ready", []string{"e"}, "show only Ready Issues"},
			{"filter_mine", []string{"m"}, "show only Issues assigned to Me"},
			{"filter_status", []string{"f"}, "show only one status, or any status again"},
			{"toggle_closed", []string{"c"}, "show or hide Closed Issues"},
		}},
		{Heading: "General", Actions: []Action{
			{"refresh", []string{"r"}, "refresh now"},
			{"reload_config", []string{"R"}, "reload the config file"},
			{"help", []string{"?"}, "show or close this help"},
			{"quit", []string{"q"}, "quit"},
		}},
	}
}

// defaultKeys returns the keys each action is bound to by default.
func defaultKeys() map[string][]string {
	keys := map[string][]string{}
	for _, group := range ActionGroups() {
		for _, a := range group.Actions {
			keys[a.Name] = a.Keys
		}
	}
	return keys
}
