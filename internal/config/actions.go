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

// The names of the actions, as the [keys] table spells them. TopAction is
// the one action that accepts a doubled key, such as gg.
const (
	DownAction           = "down"
	UpAction             = "up"
	TopAction            = "top"
	BottomAction         = "bottom"
	HalfPageDownAction   = "half_page_down"
	HalfPageUpAction     = "half_page_up"
	DetailDownAction     = "detail_down"
	DetailUpAction       = "detail_up"
	DetailHalfDownAction = "detail_half_page_down"
	DetailHalfUpAction   = "detail_half_page_up"
	DrillInAction        = "drill_in"
	GoUpAction           = "go_up"
	BackAction           = "back"
	OpenDetailAction     = "open_detail"
	CloseOverlayAction   = "close_overlay"

	AssignToMeAction    = "assign_to_me"
	PickAssigneeAction  = "pick_assignee"
	SetStatusAction     = "set_status"
	SetPriorityAction   = "set_priority"
	CloseOrReopenAction = "close_or_reopen"

	FilterTextAction   = "filter_text"
	FilterReadyAction  = "filter_ready"
	FilterMineAction   = "filter_mine"
	FilterStatusAction = "filter_status"
	ToggleClosedAction = "toggle_closed"

	RefreshAction      = "refresh"
	ReloadConfigAction = "reload_config"
	HelpAction         = "help"
	QuitAction         = "quit"
)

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
			{DownAction, []string{"j"}, "move the cursor down, or scroll the detail page down"},
			{UpAction, []string{"k"}, "move the cursor up, or scroll the detail page up"},
			{TopAction, []string{"gg"}, "move to the first row, or the top of the detail page"},
			{BottomAction, []string{"G"}, "move to the last row, or the bottom of the detail page"},
			{HalfPageDownAction, []string{"ctrl+d"}, "move down half a page"},
			{HalfPageUpAction, []string{"ctrl+u"}, "move up half a page"},
			{DetailDownAction, []string{"J"}, "scroll the detail beside the listing down"},
			{DetailUpAction, []string{"K"}, "scroll the detail beside the listing up"},
			{DetailHalfDownAction, []string{}, "scroll the detail beside the listing down half a page"},
			{DetailHalfUpAction, []string{}, "scroll the detail beside the listing up half a page"},
			{DrillInAction, []string{"l"}, "drill into the row under the cursor"},
			{GoUpAction, []string{"h", "-"}, "go up one level"},
			{BackAction, []string{"-"}, "back from the detail page"},
			{OpenDetailAction, []string{"enter"}, "open the detail page of the row under the cursor"},
			{CloseOverlayAction, []string{"esc"}, "close what is open on top, or clear the text filter"},
		}},
		{Heading: IssueActionsHeading, Actions: []Action{
			{AssignToMeAction, []string{"a"}, "assign to Me, or unassign when assigned to Me"},
			{PickAssigneeAction, []string{"A"}, "pick an Assignee"},
			{SetStatusAction, []string{"t"}, "set the status"},
			{SetPriorityAction, []string{"p"}, "set the priority"},
			{CloseOrReopenAction, []string{"d"}, "close, or reopen a Closed Issue"},
		}},
		{Heading: "Filters", Actions: []Action{
			{FilterTextAction, []string{"/"}, "filter by id and title; Enter keeps it, Esc clears it"},
			{FilterReadyAction, []string{"e"}, "show only Ready Issues"},
			{FilterMineAction, []string{"m"}, "show only Issues assigned to Me"},
			{FilterStatusAction, []string{"f"}, "show only one status, or any status again"},
			{ToggleClosedAction, []string{"c"}, "show or hide Closed Issues"},
		}},
		{Heading: "General", Actions: []Action{
			{RefreshAction, []string{"r"}, "refresh now"},
			{ReloadConfigAction, []string{"R"}, "reload the config file"},
			{HelpAction, []string{"?"}, "show or close this help"},
			{QuitAction, []string{"q"}, "quit"},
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
