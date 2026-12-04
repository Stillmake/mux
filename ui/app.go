// Package ui implements the Bubble Tea TUI for browsing and managing tmux sessions.
package ui

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/Stillmake/mux/tmux"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	// Layout
	listWidthPercent = 2 // numerator of 5 (40%)
	listWidthDenom   = 5 // denominator
	minPanelHeight   = 5

	// Timing
	refreshInterval   = 500 * time.Millisecond
	reconcileInterval = 5 * time.Second

	// Display limits
	maxSessionNameDisplay = 18
	maxPathDisplay        = 35
	filterCharLimit       = 50
	filterInputWidth      = 30
)

type mode int

const (
	modeList mode = iota
	modeCreate
	modeRename
	modeFilter
	modeConfirmKill
)

type sortMode int

const (
	sortAlpha sortMode = iota
	sortActivity
	sortCreatedAsc
	sortCreatedDesc
)

func (s sortMode) next() sortMode {
	return (s + 1) % 4
}

func (s sortMode) label() string {
	switch s {
	case sortActivity:
		return "activity"
	case sortCreatedAsc:
		return "created ↑"
	case sortCreatedDesc:
		return "created ↓"
	default:
		return "name"
	}
}

// Model is the top-level Bubble Tea model for the session manager TUI.
type Model struct {
	monitor          *controlMonitor
	lastReconcile    time.Time
	sessions         []tmux.Session
	filtered         []tmux.Session
	cursor           int
	selectedSession  string // name of the currently selected session
	monitoredSession string // session currently targeted by controlMonitor
	sortMode         sortMode
	sortHovered      bool
	previewHover     int
	mode             mode
	width            int
	height           int
	err              error
	createModel      createModel
	renameModel      renameModel
	filterMod        filterModel
	confirmKillMod   confirmKillModel
	filterText       string
	attachTarget     string            // session name to attach to after quitting
	focusSession     string            // session name to focus cursor on after next load
	previews         map[string]string // cached capture-pane output per session
	tokenUsage       *tmux.TokenUsage  // cached token usage for current AI session
	tokenSession     string            // session name the token cache belongs to
}

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(refreshInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type sessionsLoadedMsg struct {
	sessions []tmux.Session
	err      error
}

func (m Model) loadSessions() tea.Cmd {
	monitor := m.monitor
	return func() tea.Msg {
		sessions, err := tmux.ListSessionsExcludingClientFunc(func() int64 {
			if monitor != nil {
				return monitor.pid.Load()
			}
			return 0
		})
		return sessionsLoadedMsg{sessions: sessions, err: err}
	}
}

type previewLoadedMsg struct {
	sessionName string
	content     string
}

type tokenUsageLoadedMsg struct {
	sessionName string
	usage       *tmux.TokenUsage
}

func refreshPreview(sessionName string) tea.Cmd {
	return func() tea.Msg {
		content, err := tmux.CapturePane(sessionName)
		if err != nil {
			content = "Error: " + err.Error()
		}
		return previewLoadedMsg{sessionName: sessionName, content: content}
	}
}

func loadTokenUsage(sessionName string, panePID int) tea.Cmd {
	return func() tea.Msg {
		sessionID, cwd, err := tmux.FindClaudeSession(panePID)
		if err != nil {
			return tokenUsageLoadedMsg{sessionName: sessionName}
		}
		usage, _ := tmux.LoadTokenUsage(sessionID, cwd)
		return tokenUsageLoadedMsg{sessionName: sessionName, usage: usage}
	}
}

// NewModel returns a new Model with default settings.
func NewModel() Model {
	return Model{
		monitor:       &controlMonitor{},
		lastReconcile: time.Now(),
		previews:      make(map[string]string),
	}
}

// Close terminates the control client when the TUI exits.
func (m Model) Close() {
	if m.monitor != nil {
		m.monitor.close()
	}
}

// syncMonitor switches the control-mode monitor to the currently selected session
// asynchronously so Bubble Tea's Update loop never blocks on subprocess teardown.
func (m *Model) syncMonitor() tea.Cmd {
	if m.monitor == nil {
		return nil
	}
	target := m.currentSessionName()
	if target == m.monitoredSession {
		return nil
	}
	m.monitoredSession = target
	seq := m.monitor.nextSeq()
	monitor := m.monitor
	return func() tea.Msg {
		monitor.selectSessionAsync(target, seq)
		return nil
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadSessions(), tick())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.mode != modeList {
		m.sortHovered = false
	}
	if m.mode != modeList && m.mode != modeConfirmKill {
		m.previewHover = 0
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.sortHovered = false
		m.previewHover = 0
		return m, nil

	case tickMsg:
		cmds := []tea.Cmd{tick()}
		if cmd := m.syncMonitor(); cmd != nil {
			cmds = append(cmds, cmd)
		}
		var events uint32
		if m.monitor != nil {
			events = m.monitor.events.Swap(0)
		}
		reconcile := time.Since(m.lastReconcile) >= reconcileInterval
		if reconcile {
			m.lastReconcile = time.Now()
		}
		if reconcile || events&monitorState != 0 {
			cmds = append(cmds, m.loadSessions())
		}
		if s := m.currentSession(); s != nil {
			if reconcile || events&monitorOutput != 0 {
				cmds = append(cmds, refreshPreview(s.Name))
			}
			if reconcile && tmux.IsAICommand(s.ActiveCommand) {
				cmds = append(cmds, loadTokenUsage(s.Name, s.PanePID))
			}
		}
		return m, tea.Batch(cmds...)

	case sessionsLoadedMsg:
		m.err = msg.err
		if msg.err == nil {
			previousCount := len(m.filtered)
			if m.sortMode == sortActivity {
				m.sessions = mergeSessionOrder(m.sessions, msg.sessions)
			} else {
				m.sessions = msg.sessions
				sortSessions(m.sessions, m.sortMode)
			}
			if m.focusSession != "" {
				m.selectedSession = m.focusSession
				m.focusSession = ""
			}
			m.prunePreviews()
			m.applyFilter()
			if m.mode == modeConfirmKill && m.currentSessionName() != m.confirmKillMod.sessionName {
				m.mode = modeList
				m.previewHover = 0
			}
			if len(m.filtered) != previousCount {
				m.sortHovered = false
			}
			var cmds []tea.Cmd
			if cmd := m.syncMonitor(); cmd != nil {
				cmds = append(cmds, cmd)
			}
			if s := m.currentSession(); s != nil {
				if _, ok := m.previews[s.Name]; !ok {
					cmds = append(cmds, refreshPreview(s.Name))
				}
				if tmux.IsAICommand(s.ActiveCommand) && m.tokenSession != s.Name {
					cmds = append(cmds, loadTokenUsage(s.Name, s.PanePID))
				}
			}
			if len(cmds) > 0 {
				return m, tea.Batch(cmds...)
			}
		}
		return m, nil

	case previewLoadedMsg:
		if m.previews == nil {
			m.previews = make(map[string]string)
		}
		m.previews[msg.sessionName] = msg.content
		return m, nil

	case tokenUsageLoadedMsg:
		m.tokenSession = msg.sessionName
		m.tokenUsage = msg.usage
		return m, nil

	case sessionCreatedMsg:
		m.mode = modeList
		m.focusSession = msg.name
		return m, m.loadSessions()

	case sessionRenamedMsg:
		m.mode = modeList
		return m, m.loadSessions()

	case filterAppliedMsg:
		m.mode = modeList
		m.filterText = msg.text
		m.applyFilter()
		return m, nil

	case sessionKilledMsg:
		if msg.err != nil {
			m.err = msg.err
		}
		m.mode = modeList
		if msg.name != "" {
			return m, m.loadSessions()
		}
		return m, nil
	}

	if mouse, ok := msg.(tea.MouseMsg); ok && (m.mode == modeList || m.mode == modeConfirmKill) {
		m.previewHover = 0
		headerY := 2
		if m.filterText != "" {
			headerY++
		}
		previewWidth := m.width - m.width*listWidthPercent/listWidthDenom
		if m.currentSession() != nil && mouse.Y == headerY {
			if m.mode == modeList && previewWidth-2 >= 3 && mouse.X >= m.width-4 && mouse.X < m.width-1 {
				m.previewHover = 1
			} else if m.mode == modeConfirmKill && previewWidth-2 >= 9 {
				if mouse.X >= m.width-10 && mouse.X < m.width-5 {
					m.previewHover = 2
				} else if mouse.X >= m.width-5 && mouse.X < m.width-1 {
					m.previewHover = 3
				}
			}
		}
		if mouse.Button == tea.MouseButtonLeft && mouse.Action == tea.MouseActionPress {
			switch m.previewHover {
			case 1:
				m.mode = modeConfirmKill
				m.confirmKillMod = newConfirmKillModel(m.currentSessionName())
				m.sortHovered = false
				m.previewHover = 0
				return m, nil
			case 2:
				m.previewHover = 0
				return m.updateConfirmKill(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
			case 3:
				m.mode = modeList
				m.previewHover = 0
				return m, nil
			}
		}
	}

	switch m.mode {
	case modeCreate:
		return m.updateCreate(msg)
	case modeRename:
		return m.updateRename(msg)
	case modeFilter:
		return m.updateFilter(msg)
	case modeConfirmKill:
		return m.updateConfirmKill(msg)
	default:
		return m.updateList(msg)
	}
}

func (m Model) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		start := lipgloss.Width(fmt.Sprintf("⚡ tmux sessions (%d)  •  ", len(m.filtered)))
		end := start + lipgloss.Width("sort: "+m.sortMode.label())
		m.sortHovered = msg.Y == 0 && msg.X >= start && msg.X < end && msg.X < m.width
		if m.sortHovered && msg.Button == tea.MouseButtonLeft && msg.Action == tea.MouseActionPress {
			m.selectedSession = m.currentSessionName()
			m.sortMode = m.sortMode.next()
			sortSessions(m.sessions, m.sortMode)
			m.applyFilter()
			m.sortHovered = msg.X < start+lipgloss.Width("sort: "+m.sortMode.label())
		}
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				m.selectedSession = m.currentSessionName()
				return m, m.refreshCurrentPreview()
			}
		case "down", "j":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
				m.selectedSession = m.currentSessionName()
				return m, m.refreshCurrentPreview()
			}
		case "g":
			m.cursor = 0
			m.selectedSession = m.currentSessionName()
			return m, m.refreshCurrentPreview()
		case "G":
			if len(m.filtered) > 0 {
				m.cursor = len(m.filtered) - 1
				m.selectedSession = m.currentSessionName()
				return m, m.refreshCurrentPreview()
			}

		case "enter":
			if s := m.currentSession(); s != nil {
				m.attachTarget = s.Name
				return m, tea.Quit
			}

		case "n":
			m.mode = modeCreate
			m.createModel = newCreateModel()
			return m, m.createModel.nameInput.Focus()

		case "x":
			if s := m.currentSession(); s != nil {
				m.mode = modeConfirmKill
				m.confirmKillMod = newConfirmKillModel(s.Name)
				m.previewHover = 0
			}

		case "r":
			if s := m.currentSession(); s != nil {
				m.mode = modeRename
				m.renameModel = newRenameModel(s.Name)
				return m, m.renameModel.input.Focus()
			}

		case "/":
			m.mode = modeFilter
			m.filterMod = newFilterModel(m.filterText)
			return m, nil

		case "s":
			m.selectedSession = m.currentSessionName()
			m.sortMode = m.sortMode.next()
			sortSessions(m.sessions, m.sortMode)
			m.applyFilter()
			return m, nil

		case "esc":
			if m.filterText != "" {
				m.filterText = ""
				m.applyFilter()
			}
		}
	}
	return m, nil
}

// refreshCurrentPreview returns a tea.Cmd to capture the pane of the selected
// session, switch the control monitor, and load AI token usage when moving to
// an uncached AI session.
func (m *Model) refreshCurrentPreview() tea.Cmd {
	s := m.currentSession()
	if s == nil {
		return m.syncMonitor()
	}
	cmds := []tea.Cmd{refreshPreview(s.Name)}
	if cmd := m.syncMonitor(); cmd != nil {
		cmds = append(cmds, cmd)
	}
	if tmux.IsAICommand(s.ActiveCommand) && m.tokenSession != s.Name {
		cmds = append(cmds, loadTokenUsage(s.Name, s.PanePID))
	}
	return tea.Batch(cmds...)
}

func (m Model) updateCreate(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "esc" {
			m.mode = modeList
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.createModel, cmd = m.createModel.Update(msg)
	return m, cmd
}

func (m Model) updateRename(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "esc" {
			m.mode = modeList
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.renameModel, cmd = m.renameModel.Update(msg)
	return m, cmd
}

func (m Model) updateFilter(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.filterMod, cmd = m.filterMod.Update(msg)
	// Live filter as you type
	m.filterText = m.filterMod.LiveText()
	m.applyFilter()
	return m, cmd
}

func (m Model) updateConfirmKill(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tea.KeyMsg); ok {
		m.previewHover = 0
	}
	var cmd tea.Cmd
	m.confirmKillMod, cmd = m.confirmKillMod.Update(msg)
	return m, cmd
}

func (m *Model) currentSession() *tmux.Session {
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		return &m.filtered[m.cursor]
	}
	return nil
}

func (m *Model) currentSessionName() string {
	if s := m.currentSession(); s != nil {
		return s.Name
	}
	return ""
}

func (m *Model) prunePreviews() {
	if len(m.previews) == 0 {
		return
	}
	alive := make(map[string]bool, len(m.sessions))
	for _, s := range m.sessions {
		alive[s.Name] = true
	}
	for name := range m.previews {
		if !alive[name] {
			delete(m.previews, name)
		}
	}
}

// applyFilter updates m.filtered from m.sessions while keeping the cursor on
// m.selectedSession across re-sorts and refreshes.
func (m *Model) applyFilter() {
	if m.selectedSession == "" {
		m.selectedSession = m.currentSessionName()
	}

	if m.filterText == "" {
		m.filtered = m.sessions
	} else {
		lower := strings.ToLower(m.filterText)
		m.filtered = nil
		for _, s := range m.sessions {
			if strings.Contains(strings.ToLower(s.Name), lower) ||
				strings.Contains(strings.ToLower(s.Directory), lower) {
				m.filtered = append(m.filtered, s)
			}
		}
	}

	if m.selectedSession != "" {
		for i, s := range m.filtered {
			if s.Name == m.selectedSession {
				m.cursor = i
				return
			}
		}
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
	m.selectedSession = m.currentSessionName()
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	switch m.mode {
	case modeCreate:
		return m.viewWithOverlay(m.createModel.View())
	case modeRename:
		return m.viewWithOverlay(m.renameModel.View())
	default:
		return m.viewMain()
	}
}

func (m Model) viewMain() string {
	count := fmt.Sprintf("(%d)", len(m.filtered))
	sortStyle := helpStyle
	if m.sortHovered && m.mode == modeList {
		sortStyle = helpKeyStyle.Reverse(true)
	}
	title := titleStyle.Render("⚡ tmux sessions "+count) + helpStyle.Render("  •  ") + sortStyle.Render("sort: "+m.sortMode.label())

	help := renderHelp()

	var extraBar string
	if m.mode == modeFilter {
		extraBar = m.filterMod.View()
	} else if m.filterText != "" {
		extraBar = helpStyle.Render(fmt.Sprintf("filter: %s (esc clear)", m.filterText))
	}

	// Chrome: title(1+margin1) + help(1) + extraBar(0 or 1)
	chrome := 3
	if extraBar != "" {
		chrome++
	}

	// Panel height = total height for both borders + content
	panelHeight := m.height - chrome
	if panelHeight < minPanelHeight {
		panelHeight = minPanelHeight
	}

	// Layout: list on left, preview on right
	listWidth := m.width * listWidthPercent / listWidthDenom
	previewWidth := m.width - listWidth

	// Render both panels (each returns exactly panelHeight lines)
	list := renderSessionList(m.filtered, m.cursor, m.filterText, listWidth, panelHeight)

	currentSession := m.currentSession()
	cachedContent := ""
	if currentSession != nil {
		cachedContent = m.previews[currentSession.Name]
	}
	var tokenUsage *tmux.TokenUsage
	if currentSession != nil && m.tokenSession == currentSession.Name {
		tokenUsage = m.tokenUsage
	}
	previewHover := m.previewHover
	if m.mode == modeConfirmKill && previewHover == 0 {
		previewHover = 3
		if m.confirmKillMod.selectedYes {
			previewHover = 2
		}
	}
	preview := renderPreview(currentSession, cachedContent, previewWidth, panelHeight, tokenUsage, m.mode == modeConfirmKill, previewHover)

	content := joinHorizontalFixed(list, preview)

	var b strings.Builder
	b.WriteString(title)
	b.WriteByte('\n')
	if extraBar != "" {
		b.WriteString(extraBar)
		b.WriteByte('\n')
	}
	b.WriteString(content)
	b.WriteByte('\n')
	b.WriteString(help)

	return b.String()
}

func (m Model) viewWithOverlay(overlay string) string {
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorPrimary).
		Padding(1, 2).
		Render(overlay)

	return lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		box)
}

func renderHelp() string {
	keys := []struct{ key, desc string }{
		{"↑↓/jk", "navigate"},
		{"enter", "attach"},
		{"n", "new"},
		{"x", "kill"},
		{"r", "rename"},
		{"/", "filter"},
		{"s", "sort"},
		{"q", "quit"},
	}

	var parts []string
	for _, k := range keys {
		parts = append(parts,
			helpKeyStyle.Render(k.key)+" "+helpStyle.Render(k.desc))
	}
	return strings.Join(parts, helpStyle.Render(" • "))
}

// AttachName returns the session name to attach to (if any) after the TUI
// exits. Returns empty when no attach was requested.
func (m Model) AttachName() string {
	return m.attachTarget
}

// AttachToSession switches to the target session.
// If already inside tmux, uses switch-client. Otherwise, uses attach-session.
func AttachToSession(name string) error {
	tmuxPath, err := exec.LookPath("tmux")
	if err != nil {
		return fmt.Errorf("tmux not found: %w", err)
	}

	if os.Getenv("TMUX") != "" {
		return exec.Command(tmuxPath, "switch-client", "-t", name).Run()
	}
	return syscall.Exec(tmuxPath, []string{"tmux", "attach-session", "-t", name}, os.Environ())
}

// mergeSessionOrder preserves the existing display order across refreshes so
// activity bumps (including our own control-mode monitor attaching to preview a
// session) don't jump rows out from under the cursor. Newly added sessions are
// prepended and removed sessions are dropped.
func mergeSessionOrder(existing, incoming []tmux.Session) []tmux.Session {
	if len(existing) == 0 {
		return incoming
	}
	byName := make(map[string]tmux.Session, len(incoming))
	for _, s := range incoming {
		byName[s.Name] = s
	}

	seen := make(map[string]bool, len(existing))
	kept := make([]tmux.Session, 0, len(incoming))
	for _, old := range existing {
		if updated, ok := byName[old.Name]; ok {
			kept = append(kept, updated)
			seen[old.Name] = true
		}
	}

	var added []tmux.Session
	for _, s := range incoming {
		if !seen[s.Name] {
			added = append(added, s)
		}
	}
	if len(added) == 0 {
		return kept
	}
	return append(added, kept...)
}

func sortSessions(sessions []tmux.Session, mode sortMode) {
	sort.Slice(sessions, func(i, j int) bool {
		switch mode {
		case sortActivity:
			if sessions[i].Attached != sessions[j].Attached {
				return sessions[i].Attached
			}
			if !sessions[i].Activity.Equal(sessions[j].Activity) {
				return sessions[i].Activity.After(sessions[j].Activity)
			}
		case sortCreatedAsc:
			if !sessions[i].Created.Equal(sessions[j].Created) {
				return sessions[i].Created.Before(sessions[j].Created)
			}
		case sortCreatedDesc:
			if !sessions[i].Created.Equal(sessions[j].Created) {
				return sessions[i].Created.After(sessions[j].Created)
			}
		default:
			li := strings.ToLower(sessions[i].Name)
			lj := strings.ToLower(sessions[j].Name)
			if li != lj {
				return li < lj
			}
		}
		return sessions[i].Name < sessions[j].Name
	})
}
