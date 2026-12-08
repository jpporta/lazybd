// Package app is lazybd's Bubble Tea application model. It talks to beads only
// through the gateway and shapes what it shows only through the issue tree.
package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jpporta/lazybd/internal/agents"
	"github.com/jpporta/lazybd/internal/bd"
	"github.com/jpporta/lazybd/internal/beads"
	"github.com/jpporta/lazybd/internal/config"
	"github.com/jpporta/lazybd/internal/tree"
)

// Model is the lazybd application. In the single layout it shows one view at
// a time, filling the window: a listing, or the detail page of one Issue. In
// the panel layout the listing has the detail of the Issue under its cursor
// in a column beside it. The miller layout also shows, left of the listing,
// the listing of the level drilled in from. A terminal too narrow for the
// configured layout shows the single layout until it widens.
type Model struct {
	ctx     context.Context
	gateway beads.Gateway
	// clipboard is how copy actions copy: it runs the configured clipboard
	// command.
	clipboard Clipboard
	// clock reads the time and runs the refresh timer.
	clock Clock
	// source is the config source, read at launch and again on
	// reload_config. config is the Config last read from it, and warnings
	// the mistakes found in it.
	source   config.Source
	config   config.Config
	warnings []config.Warning

	snapshot beads.Snapshot
	err      error
	// loadedAt is when the last snapshot loaded successfully, or zero before
	// one has.
	loadedAt time.Time
	// stale is set when the latest reload failed after a snapshot had
	// loaded: the snapshot shown is the last one that loaded.
	stale bool
	// reloads counts the reloads requested since launch; only the result of
	// the latest is shown.
	reloads int
	// requestedAt is when the latest snapshot load was requested: the timer
	// reloads once the refresh interval has passed since.
	requestedAt time.Time
	// timerDue is when the refresh timer last set will fire. A Tick before
	// it comes from a timer since replaced, and is ignored.
	timerDue time.Time
	// loading is set while the latest snapshot load, at launch or for a
	// reload, has not returned.
	loading bool
	// repository is the name of the repository shown, or "" until bd has
	// named it.
	repository string
	// message reports the outcome of the last action until the next key
	// press.
	message message
	// path holds the listings above the current one, the top level first,
	// each with the entry drilled into from it and where it was left.
	path []level
	// position is where the current listing is.
	position
	// filter decides which Issues the listings show.
	filter tree.Filter
	// typing is set while the text filter takes key presses as text.
	typing bool
	// keys are the keys each action is bound to.
	keys keyMap
	// pending is the key just pressed when it began a doubled key such as
	// gg, so that pressing it again completes it, and "" otherwise.
	pending string
	// width and height are the terminal's size in columns and rows.
	width, height int
	// overlay is the view open on top, or nil when none is.
	overlay overlay
	// detail is the detail page, shown instead of the listing while open.
	detail detailState
	// markdown renders markdown at the detail page's current width.
	markdown markdownRenderer
	// column is the detail column of the panel and miller layouts.
	column detailColumn
	// agentDirs are the agent definition directories the catalogue is read
	// from, and catalogue the Agents read from them.
	agentDirs []string
	catalogue agents.Catalogue
}

// level is a listing above the current one.
type level struct {
	// entry is the row that was drilled into.
	entry tree.Entry
	// position is where the listing was left.
	position
}

// position is where a listing is: cursor is the index of its row under the
// cursor, and offset the index of its first row shown.
type position struct {
	cursor, offset int
}

// New returns the application reading beads through runner, the time and
// the refresh timer through clock, and its Config through source, copying
// through clipboard, which runs the configured clipboard command. ctx bounds
// every bd call and clipboard command the application runs. The agent
// catalogue is read from agentDirs, the user-level and repository-level
// agent definition directories.
func New(ctx context.Context, runner bd.Runner, clipboard Clipboard, clock Clock, source config.Source, agentDirs ...string) Model {
	cfg, warnings := config.Load(source)
	// Init starts the launch's snapshot load.
	m := Model{
		ctx: ctx, gateway: beads.NewGateway(runner), clipboard: clipboard, clock: clock,
		source: source, agentDirs: agentDirs, loading: true, requestedAt: clock.Now(),
		// Init sets the first refresh timer, a refresh interval from now.
		timerDue: clock.Now().Add(cfg.RefreshInterval),
		// The startup filters apply at launch only; their keys toggle them
		// from then on, and reload_config leaves them as they are.
		filter: tree.Filter{ShowClosed: cfg.Startup.ShowClosed, Ready: cfg.Startup.Ready, Mine: cfg.Startup.Mine},
	}
	return m.applyConfig(cfg, warnings).say(warningMessage(warnings))
}

// applyConfig makes cfg, with warnings the mistakes found in it, the
// Config lazybd runs with, at launch and on reload_config. Settings read
// where they are used, such as the clipboard command and the theme, take
// effect from the next use; the rest are applied here. reloadConfig
// restarts the refresh timer when the refresh interval changes.
//
// A new setting must take effect here too, or from where it is used, so
// that reload_config applies it without a restart. Only the startup
// filters are applied by New alone, since a reload keeps where the user is.
func (m Model) applyConfig(cfg config.Config, warnings []config.Warning) Model {
	m.config, m.warnings = cfg, warnings
	m.keys, m.pending = newKeyMap(cfg), ""
	// The detail page and the detail column are laid out in the theme's
	// colours.
	m.column.laidOut = false
	return m.layoutDetail()
}

// reloadConfig reads the config source again and applies what it reads,
// keeping the filters, the cursor, the drill path and the detail page. The
// message confirms the reload, or reports the first warning. A changed
// refresh interval restarts the refresh timer, so that a shorter one need
// not wait for the timer set with the old one.
func (m Model) reloadConfig() (Model, tea.Cmd) {
	cfg, warnings := config.Load(m.source)
	interval := m.config.RefreshInterval
	m = m.applyConfig(cfg, warnings)
	var timer tea.Cmd
	if cfg.RefreshInterval != interval {
		m, timer = m.setTimer(cfg.RefreshInterval)
	}
	if len(warnings) > 0 {
		return m.say(warningMessage(warnings)), timer
	}
	return m.say(message{text: reloadedConfig}), timer
}

// reloadedConfig confirms a reload of the config file with no warnings.
const reloadedConfig = "Reloaded config"

// Clock is the time as the application reads it, and its refresh timer.
type Clock interface {
	// Now returns the current time.
	Now() time.Time
	// After returns the command sending Tick once d has passed, or nil when
	// the clock runs no timers.
	After(d time.Duration) tea.Cmd
}

// SystemClock is the computer's clock.
type SystemClock struct{}

// Now returns the current time.
func (SystemClock) Now() time.Time { return time.Now() }

// After returns the command sending Tick once d has passed.
func (SystemClock) After(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return Tick{} })
}

// Tick is the timers' message. It reloads the snapshot once the refresh
// interval has passed since the latest load was requested, unless a load is
// still in flight: a bd slower than the timer then shows each result it
// returns, rather than every result being superseded before it arrives. It
// also loads the detail column's Issue once the cursor has rested on its row
// long enough.
type Tick struct{}

// snapshotLoaded carries the result of loading a snapshot, which reload
// requested it, 0 being the load at launch, and when it finished loading.
type snapshotLoaded struct {
	reload   int
	snapshot beads.Snapshot
	err      error
	at       time.Time
}

// repositoryNamed carries the repository's name, or "" when bd could not
// name it.
type repositoryNamed struct {
	name string
}

// meIdentified carries Me, or "" when bd could not name it.
type meIdentified struct {
	name string
}

// Init loads the first snapshot, the repository's name, who Me is and the
// agent catalogue, and starts the refresh timer New set timerDue for.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadSnapshot(0), m.nameRepository, m.identifyMe, m.readCatalogue, m.clock.After(m.config.RefreshInterval))
}

// catalogueRead carries the agent catalogue.
type catalogueRead struct {
	catalogue agents.Catalogue
}

// readCatalogue reads the agent catalogue from the agent definition
// directories.
func (m Model) readCatalogue() tea.Msg {
	return catalogueRead{catalogue: agents.Read(m.agentDirs...)}
}

// identifyMe reads who Me is. Failing to read it leaves Me unknown, so that
// showing only Issues assigned to Me shows none.
func (m Model) identifyMe() tea.Msg {
	name, err := m.gateway.Me(m.ctx)
	if err != nil {
		return meIdentified{}
	}
	return meIdentified{name: name}
}

// loadSnapshot returns the command loading a snapshot for the given reload.
func (m Model) loadSnapshot(reload int) tea.Cmd {
	return func() tea.Msg {
		snap, err := m.gateway.LoadSnapshot(m.ctx)
		return snapshotLoaded{reload: reload, snapshot: snap, err: err, at: m.clock.Now()}
	}
}

// reload requests a new snapshot, superseding any reload still in flight,
// and reloads the detail column's Issue, so that the column shows the same
// changes.
func (m Model) reload() (Model, tea.Cmd) {
	m.reloads++
	m.loading = true
	m.requestedAt = m.clock.Now()
	return m, tea.Batch(m.loadSnapshot(m.reloads), m.reloadDetailColumn())
}

// setTimer sets the refresh timer to send a Tick once d has passed,
// replacing the one set before: a Tick from that one is ignored.
func (m Model) setTimer(d time.Duration) (Model, tea.Cmd) {
	m.timerDue = m.clock.Now().Add(d)
	return m, m.clock.After(d)
}

// tick handles the refresh timer's Tick: it reloads the snapshot once a
// refresh interval has passed since the latest load was requested, and sets
// the timer for the next one. A load requested since the timer was set, by
// the r key or a write, puts the next reload off until an interval after it.
// A Tick before timerDue comes from a replaced timer and changes nothing, so
// that only one timer runs.
func (m Model) tick() (Model, tea.Cmd) {
	if m.clock.Now().Before(m.timerDue) {
		return m, nil
	}
	if m.loading {
		return m.setTimer(m.config.RefreshInterval)
	}
	if wait := m.config.RefreshInterval - m.clock.Now().Sub(m.requestedAt); wait > 0 {
		return m.setTimer(wait)
	}
	m, reload := m.reload()
	m, next := m.setTimer(m.config.RefreshInterval)
	return m, tea.Batch(reload, next)
}

// nameRepository reads the repository's name. Failing to read it leaves the
// status line without one: a snapshot that fails to load says why on its
// own screen.
func (m Model) nameRepository() tea.Msg {
	name, err := m.gateway.Repository(m.ctx)
	if err != nil {
		return repositoryNamed{}
	}
	return repositoryNamed{name: name}
}

// Update applies msg to the model, then points the detail column at the
// Issue under the cursor, wherever msg left it.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	m, cmd := m.update(msg)
	m, follow := m.followCursor()
	return m.layoutDetailColumn(), tea.Batch(cmd, follow)
}

// update applies msg to the model.
func (m Model) update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case snapshotLoaded:
		m = m.showSnapshot(msg)
	case Tick:
		m, load := m.loadDue()
		m, refresh := m.tick()
		return m, tea.Batch(load, refresh)
	case repositoryNamed:
		m.repository = msg.name
	case catalogueRead:
		m.catalogue = msg.catalogue
	case meIdentified:
		m = m.refilter(func(f *tree.Filter) { f.Me = msg.name })
	case statusPicked:
		m = m.refilter(func(f *tree.Filter) { f.Status = msg.status })
	case wrote:
		return m.showWrite(msg)
	case copied:
		m = m.showCopy(msg)
	case detailLoaded:
		m = m.showDetail(msg)
	case columnDetailLoaded:
		m = m.showColumnDetail(msg)
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m = m.moveTo(m.cursor).layoutDetail()
	case tea.KeyPressMsg:
		return m.keyPress(msg)
	}
	return m, nil
}

// showSnapshot shows a loaded snapshot, keeping the cursor on the row it was
// on, or on the row now in its place when that row is no longer listed. A
// result superseded by a later reload is discarded, and a failed reload
// keeps the last snapshot that loaded, marked stale.
func (m Model) showSnapshot(msg snapshotLoaded) Model {
	if msg.reload != m.reloads {
		return m
	}
	m.loading = false
	if msg.err != nil && !m.loadedAt.IsZero() {
		m.stale = true
		return m
	}
	selected, ok := m.cursorEntry()
	m.snapshot, m.err, m.stale = msg.snapshot, msg.err, false
	if msg.err == nil {
		m.loadedAt = msg.at
	}
	if !ok {
		return m.moveTo(m.cursor)
	}
	return m.moveToEntry(selected, m.cursor)
}

// moveToEntry puts the cursor on entry's row in the current listing, or on
// the row at index when entry is not listed.
func (m Model) moveToEntry(entry tree.Entry, index int) Model {
	if i := slices.IndexFunc(m.listing(), func(e tree.Entry) bool { return sameEntry(e, entry) }); i >= 0 {
		index = i
	}
	return m.moveTo(index)
}

// sameEntry reports whether a and b are the same row: the same Issue, or
// both the No-epic Issues entry.
func sameEntry(a, b tree.Entry) bool {
	return a.NoEpic == b.NoEpic && a.Issue.ID == b.Issue.ID
}

// keyPress handles a key press: the open overlay or the text filter takes
// it, then quit, help, refresh and reload_config act in both views, and any
// other key goes to the view shown.
// ctrl+c always quits, whatever is open and whatever quit is bound to.
func (m Model) keyPress(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	key := msg.String()
	m = m.say(message{})
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	var p press
	p, m.pending = m.keys.press(key, msg.Text, m.pending)
	if m.typing {
		m.pending = ""
		return m.typeFilter(p), nil
	}
	if m.overlay != nil {
		return m.updateOverlay(p)
	}
	switch {
	case p.is(config.QuitAction):
		return m, tea.Quit
	case p.is(config.HelpAction):
		m.overlay = newHelp(m.keys, m.helpGroups(), m.warnings, m.theme())
		return m, nil
	case p.is(config.RefreshAction):
		return m.reload()
	case p.is(config.ReloadConfigAction):
		return m.reloadConfig()
	}
	if m.detailOpen() {
		return m.detailKey(p)
	}
	return m.listingKey(p)
}

// listingKey handles a key press in a listing.
func (m Model) listingKey(p press) (Model, tea.Cmd) {
	if to, ok := motion(p, m.cursor, len(m.listing())-1, m.halfPage()); ok {
		return m.moveTo(to).followCursorLater()
	}
	switch {
	case p.is(config.DetailDownAction):
		return m.scrollDetailColumn(1), nil
	case p.is(config.DetailUpAction):
		return m.scrollDetailColumn(-1), nil
	case p.is(config.DetailHalfDownAction):
		return m.scrollDetailColumn(m.halfPage()), nil
	case p.is(config.DetailHalfUpAction):
		return m.scrollDetailColumn(-m.halfPage()), nil
	}
	for _, a := range p.actions {
		if change, ok := filterChanges[a]; ok {
			return m.refilter(change), nil
		}
	}
	if issue, ok := m.actedOn(); ok {
		if cmd, ok := m.copyKey(p, issue); ok {
			return m, cmd
		}
	}
	switch {
	case p.is(config.DrillInAction):
		m = m.drillIn()
	case p.is(config.GoUpAction):
		m = m.goUp()
	case p.is(config.OpenDetailAction):
		if issue, ok := m.actedOn(); ok {
			return m.openDetail(issue.ID)
		}
	case p.is(config.AssignToMeAction):
		return m.toggleAssignedToMe()
	case p.is(config.SetStatusAction):
		m = m.openStatusSetter()
	case p.is(config.SetPriorityAction):
		m = m.openPriorityPrompt()
	case p.is(config.CloseOrReopenAction):
		return m.closeOrReopen()
	case p.is(config.PickAssigneeAction):
		m = m.openAssigneePicker()
	case p.is(config.FilterStatusAction):
		m.overlay = newStatusMenu(m.snapshot.Statuses, m.filter.Status, m.theme())
	case p.is(config.FilterTextAction):
		m.typing = true
	}
	return m, nil
}

// filterChanges are the listing's actions that change the filter at once,
// each with its change. In a listing, close_overlay clears the text filter.
var filterChanges = map[action]func(*tree.Filter){
	config.ToggleClosedAction: func(f *tree.Filter) { f.ShowClosed = !f.ShowClosed },
	config.FilterReadyAction:  func(f *tree.Filter) { f.Ready = !f.Ready },
	config.FilterMineAction:   func(f *tree.Filter) { f.Mine = !f.Mine },
	config.CloseOverlayAction: clearText,
}

// clearText clears the text filter.
func clearText(f *tree.Filter) { f.Text = "" }

// typeFilter handles a key press while the text filter is open: the
// listing narrows as each character is typed or deleted, Enter keeps the
// filter and gives keys back to the listing, and Esc clears and closes it.
func (m Model) typeFilter(p press) Model {
	switch p.key {
	case "enter":
		m.typing = false
	case "esc":
		m.typing = false
		m = m.refilter(clearText)
	case "backspace":
		m = m.refilter(func(f *tree.Filter) { f.Text = dropLastRune(f.Text) })
	default:
		if p.text != "" {
			m = m.refilter(func(f *tree.Filter) { f.Text += p.text })
		}
	}
	return m
}

// refilter changes the filter with change, keeping the cursor on the row it
// was on when that row is still listed, and otherwise on the nearest row.
func (m Model) refilter(change func(*tree.Filter)) Model {
	was, ok := m.cursorEntry()
	change(&m.filter)
	if !ok {
		return m.moveTo(m.cursor)
	}
	return m.moveToEntry(was, m.cursor)
}

// motion returns where the motion action in p moves to from index from, in
// a view whose last index is last and whose half page is halfPage rows, and
// false when p triggers no motion. Every view uses it: a listing moves its
// cursor, the detail page and help their first line shown. The target may
// lie outside the view; the caller clamps it.
//
//	action                        target
//	down / up                     from+1 / from-1
//	half_page_down / half_page_up from ± halfPage
//	top / bottom                  0 / last
func motion(p press, from, last, halfPage int) (target int, ok bool) {
	switch {
	case p.is(config.DownAction):
		return from + 1, true
	case p.is(config.UpAction):
		return from - 1, true
	case p.is(config.HalfPageDownAction):
		return from + halfPage, true
	case p.is(config.HalfPageUpAction):
		return from - halfPage, true
	case p.is(config.TopAction):
		return 0, true
	case p.is(config.BottomAction):
		return last, true
	}
	return 0, false
}

// moveTo puts the cursor on the row at index, or on the nearest end when
// index is outside the listing, and scrolls the listing just enough to show
// that row.
func (m Model) moveTo(index int) Model {
	n := len(m.listing())
	// The outer max keeps the cursor on the first row while the listing is
	// empty, as it is before the snapshot loads.
	m.cursor = max(min(index, n-1), 0)
	height := m.pageHeight()
	m.offset = min(m.offset, m.cursor)
	m.offset = max(m.offset, m.cursor-height+1)
	m.offset = max(min(m.offset, n-height), 0)
	return m
}

// drillIn replaces the listing with the Children of the row under the
// cursor, when it is Drillable.
func (m Model) drillIn() Model {
	entry, ok := m.cursorEntry()
	if !ok || !entry.Drillable {
		return m
	}
	// Clip makes append copy the path, so models sharing it are unaffected.
	m.path = append(slices.Clip(m.path), level{entry: entry, position: m.position})
	m.position = position{}
	return m
}

// goUp returns to the listing above, as it was left, when there is one.
func (m Model) goUp() Model {
	if len(m.path) == 0 {
		return m
	}
	up := m.path[len(m.path)-1]
	m.path = m.path[:len(m.path)-1]
	m.position = up.position
	// Reloads since drilling in may have moved the row drilled into.
	return m.moveToEntry(up.entry, up.cursor)
}

// listing returns the current listing's rows.
func (m Model) listing() []tree.Entry {
	return m.listingAt(len(m.path))
}

// listingAt returns the rows of the listing depth levels down the drill
// path: the top-level listing at depth 0, and below it the Children of the
// entry drilled into from the level above.
func (m Model) listingAt(depth int) []tree.Entry {
	if depth == 0 {
		return tree.Top(m.snapshot, m.filter)
	}
	return tree.Children(m.snapshot, m.path[depth-1].entry, m.filter)
}

// cursorEntry returns the row under the cursor, and false when the listing
// is empty.
func (m Model) cursorEntry() (tree.Entry, bool) {
	rows := m.listing()
	if m.cursor >= len(rows) {
		return tree.Entry{}, false
	}
	return rows[m.cursor], true
}

// pageHeight returns how many rows a view shows between its header and the
// message and status line below it. Until the terminal reports its size,
// that is for a terminal defaultHeight rows tall. It is at least one row.
func (m Model) pageHeight() int {
	sz := m.size()
	return max(sz.height-2-len(m.messageLines(sz.width)), 1)
}

// size returns the terminal's size, or defaultWidth by defaultHeight until
// the terminal reports it.
func (m Model) size() size {
	if m.width == 0 || m.height == 0 {
		return size{width: defaultWidth, height: defaultHeight}
	}
	return size{width: m.width, height: m.height}
}

// size is a terminal's size in columns and rows.
type size struct {
	width, height int
}

// halfPage returns half the rows a view shows, and at least one.
func (m Model) halfPage() int {
	return max(m.pageHeight()/2, 1)
}

// header returns the path from the top level to the current listing, as
// /seed-a/seed-a.2. On the detail page the path goes on to the page's Issue
// and ends in detailMarker, so it never reads as a listing's path.
func (m Model) header() string {
	var names []string
	for _, up := range m.path {
		names = append(names, entryName(up.entry))
	}
	if m.detailOpen() {
		return "/" + strings.Join(append(names, m.detail.id), "/") + detailMarker
	}
	return "/" + strings.Join(names, "/")
}

// detailMarker ends the detail page's header.
const detailMarker = " · detail"

// noEpicName is how the No-epic Issues entry is shown.
const noEpicName = "(no epic)"

// entryName returns how entry is named on screen: its Issue's id, or
// noEpicName for the No-epic Issues entry.
func entryName(entry tree.Entry) string {
	if entry.NoEpic {
		return noEpicName
	}
	return entry.Issue.ID
}

// View renders the screen.
func (m Model) View() tea.View {
	sz, th := m.size(), m.theme()
	switch {
	case m.overlay != nil:
		return fittedView(strings.Split(m.overlay.view(sz), "\n"), sz)
	case errors.Is(m.err, bd.ErrNotRunnable):
		return fittedView(th.errorScreen("lazybd could not run bd.",
			"Install beads (https://github.com/gastownhall/beads) and check that bd is on your PATH, then start lazybd again.",
			m.err, m.quitHint(), sz.width), sz)
	case errors.Is(m.err, beads.ErrNoDatabase):
		return fittedView(th.errorScreen("No beads database found from this directory.",
			"Run bd init here to create one, or start lazybd inside a repository that uses beads.",
			m.err, m.quitHint(), sz.width), sz)
	case m.err != nil:
		return fittedView(wrap(fmt.Sprintf("Error: %v", m.err), sz.width), sz)
	}
	// The body fills the rows between the header and the message, pushing
	// the status line down to the terminal's last row.
	body := size{width: sz.width, height: m.pageHeight()}
	var lines []string
	switch {
	case m.detailOpen():
		lines = m.detail.view(body)
	case m.detailColumnShown():
		lines = columnLayouts[m.layout()].box(m, body)
	default:
		lines = m.listingBox(body)
	}
	screen := append([]string{th.heading.Render(m.header())}, lines...)
	screen = append(screen, m.statusBox(size{width: sz.width, height: len(m.messageLines(sz.width)) + 1})...)
	return fittedView(screen, sz)
}

// statusBox renders into box the message, when there is one, above the
// status line, which is the box's last row. When the box is too short for
// both, the message's first lines are left out; when it is taller, blank
// rows fill it above them.
func (m Model) statusBox(box size) []string {
	lines := append(m.messageLines(box.width), m.theme().statusLine.Render(m.statusLine(box.width)))
	lines = lines[max(len(lines)-box.height, 0):]
	blank := make([]string, max(box.height-len(lines), 0))
	return fit(append(blank, lines...), box)
}

// filled returns lines cut into box as fit cuts them, with blank rows
// below them to the box's height.
func filled(lines []string, box size) []string {
	lines = fit(lines, box)
	for len(lines) < box.height {
		lines = append(lines, "")
	}
	return lines
}

// fittedView returns a view of lines fitted to a terminal of size sz. No
// newline ends the last line: it would add a line below the rows a view
// fills and scroll the first line off a full terminal.
func fittedView(lines []string, sz size) tea.View {
	return tea.NewView(strings.Join(fit(lines, sz), "\n"))
}

// statusLine describes what the view shows in width columns: the repository
// and the active filters on the left, and when the snapshot shown was loaded
// on the right, marked stale when the latest reload failed. When they do not
// all fit, the left part is cut so the load time stays whole.
func (m Model) statusLine(width int) string {
	loaded := "loading…"
	if !m.loadedAt.IsZero() {
		loaded = "loaded " + m.loadedAt.Format(time.TimeOnly)
	}
	if m.stale {
		loaded = "stale · " + loaded
	}
	var parts []string
	if m.repository != "" {
		parts = append(parts, m.repository)
	}
	if filters := m.activeFilters(); len(filters) > 0 {
		parts = append(parts, strings.Join(filters, ", "))
	}
	left := strings.Join(parts, " · ")
	room := width - ansi.StringWidth(loaded) - 1
	if room < 1 {
		return loaded
	}
	left = ansi.Truncate(left, room, "…")
	return left + strings.Repeat(" ", width-ansi.StringWidth(left)-ansi.StringWidth(loaded)) + loaded
}

// activeFilters names each filter narrowing the view. The text filter is
// shown as typed after a "/", and ends in textCursor while it is open.
func (m Model) activeFilters() []string {
	var names []string
	if !m.filter.ShowClosed {
		names = append(names, "Closed hidden")
	}
	if m.filter.Ready {
		names = append(names, "Ready only")
	}
	if m.filter.Mine {
		names = append(names, "assigned to Me")
	}
	if m.filter.Status != "" {
		names = append(names, "status "+m.filter.Status)
	}
	switch {
	case m.typing:
		names = append(names, "/"+m.filter.Text+textCursor)
	case m.filter.Text != "":
		names = append(names, "/"+m.filter.Text)
	}
	return names
}

// textCursor marks where typed text goes.
const textCursor = "█"

// fit cuts lines to a terminal of size: every line to its width, marking a
// cut line with an ellipsis, so that no line wraps, and the lines to its
// height, so that none scrolls the first off the top. Views lay themselves
// out to fit; this keeps a terminal too small for that layout readable from
// the top left.
func fit(lines []string, sz size) []string {
	lines = lines[:min(len(lines), sz.height)]
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = ansi.Truncate(l, sz.width, "…")
	}
	return out
}

// listingBox renders into box the current listing's rows from its offset,
// each laid out in the box's width, and blank rows below them to its
// height.
func (m Model) listingBox(box size) []string {
	rows := m.listing()
	top, th := len(m.path) == 0, m.theme()
	if len(rows) == 0 && !m.loadedAt.IsZero() {
		return filled([]string{"  " + noMatch}, box)
	}
	return th.rowsBox(rows, m.offset, box, top, m.catalogue, func(i int) (string, lipgloss.Style) {
		return th.rowMarker(i == m.cursor)
	})
}

// rowsBox renders into box rows from offset, each laid out by rowLine in the
// box's width with the marker and style mark gives its index, and blank rows
// below them to the box's height. top says whether the rows are the top
// level's.
func (th theme) rowsBox(rows []tree.Entry, offset int, box size, top bool, catalogue agents.Catalogue, mark func(i int) (string, lipgloss.Style)) []string {
	var lines []string
	for i := offset; i < min(len(rows), offset+box.height); i++ {
		marker, style := mark(i)
		lines = append(lines, th.rowLine(rows[i], marker, style, top, box.width, catalogue))
	}
	return filled(lines, box)
}

// noMatch is what an empty listing says, so it is not mistaken for a
// failure to load.
const noMatch = "no issues match"

// rowLine renders one listing row in width columns, in style: marker, then
// for an Issue its status symbol, id, title, priority and Assignee, or
// noEpicName for the No-epic Issues entry. A top-level row shows its
// progress, and a Drillable row is marked. An Assignee in catalogue is drawn
// as an Agent. When the row is too wide its title is cut first, and left out
// when too little of it would show, so the parts that tell rows apart stay
// on screen.
func (th theme) rowLine(entry tree.Entry, marker string, style lipgloss.Style, top bool, width int, catalogue agents.Catalogue) string {
	sep := style.Render("  ")
	lead, title := style.Render(marker), ""
	var tail []string
	if entry.NoEpic {
		lead += style.Render(entryName(entry))
	} else {
		issue := entry.Issue
		symbol := issue.StatusIcon
		if symbol == "" {
			symbol = "?"
		}
		lead += th.status(issue.Status, style).Render(symbol) + style.Render(" "+entryName(entry))
		title = style.Render(issue.Title)
		tail = append(tail, style.Render(priorityLabel(issue.Priority)), th.assigneeText(issue.Assignee, catalogue, style))
	}
	if top {
		tail = append(tail, style.Render(fmt.Sprintf("%d/%d", entry.Closed, entry.Total)))
	}
	if entry.Drillable {
		tail = append(tail, style.Render("›"))
	}
	line := lead
	if title != "" {
		room := width - ansi.StringWidth(lead+sep)
		for _, part := range tail {
			room -= ansi.StringWidth(sep + part)
		}
		if room >= minTitleWidth || room >= ansi.StringWidth(title) {
			line += sep + ansi.Truncate(title, room, "…")
		}
	}
	for _, part := range tail {
		line += sep + part
	}
	return line
}

// minTitleWidth is the fewest columns a cut title is shown in: fewer would
// show too little of it to recognise.
const minTitleWidth = 8

// quitHint says how to quit: with the first key quit is bound to, or with
// ctrl-c, which always quits, when quit has no key.
func (m Model) quitHint() string {
	if keys := m.keys[config.QuitAction]; len(keys) > 0 {
		return keyLabel(keys[0]) + " quit"
	}
	return keyLabel("ctrl+c") + " quit"
}

// errorScreen lays out in width columns a screen shown instead of a listing
// when lazybd cannot show anything: what went wrong, how to fix it, bd's
// error and quit, which says how to quit.
func (th theme) errorScreen(problem, fix string, err error, quit string, width int) []string {
	lines := renderLines(th.heading, wrap(problem, width))
	for _, text := range []string{fix, err.Error(), quit} {
		lines = append(append(lines, ""), wrap(text, width)...)
	}
	return lines
}

// assigneeText renders assignee in base, in the Agent style when catalogue
// names it as an Agent, or "unassigned", set apart from a name, when there is
// none.
func (th theme) assigneeText(assignee string, catalogue agents.Catalogue, base lipgloss.Style) string {
	switch {
	case assignee == "":
		return base.Inherit(th.unassigned).Render("unassigned")
	case catalogue.Has(assignee):
		return base.Inherit(th.agent).Render(assignee)
	}
	return base.Render(assignee)
}
