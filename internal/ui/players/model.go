package players

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"dst-tui/internal/player"
)

type PlayersLoadedMsg []player.Player
type DeletedMsg struct {
	Player  player.Player
	Results []player.DeleteResult
}
type ErrMsg struct{ Err error }

type state int

const (
	stateBrowse state = iota
	stateConfirm
	stateResult
)

type Model struct {
	players  []player.Player
	cursor   int
	state    state
	message  string
	logPath  string
	parser   player.Parser
	deleter  player.Deleter
	err      error
}

func New(parser player.Parser, deleter player.Deleter, logPath string) Model {
	return Model{
		parser:  parser,
		deleter: deleter,
		logPath: logPath,
	}
}

func (m Model) Players() []player.Player { return m.players }
func (m Model) Cursor() int              { return m.cursor }
func (m Model) HasError() bool           { return m.err != nil }

func (m Model) Init() tea.Cmd {
	return loadPlayers(m.parser, m.logPath)
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case PlayersLoadedMsg:
		m.players = []player.Player(msg)
		m.err = nil
		return m, nil

	case DeletedMsg:
		m.state = stateResult
		m.message = formatDeleteResult(msg.Player, msg.Results)
		return m, loadPlayers(m.parser, m.logPath)

	case ErrMsg:
		m.err = msg.Err
		m.state = stateBrowse
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch m.state {
	case stateBrowse:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.players)-1 {
				m.cursor++
			}
		case "d":
			if len(m.players) > 0 {
				m.state = stateConfirm
			}
		case "r":
			return m, loadPlayers(m.parser, m.logPath)
		}
	case stateConfirm:
		switch msg.String() {
		case "y", "Y":
			p := m.players[m.cursor]
			return m, deletePlayer(m.deleter, p)
		case "n", "N", "esc":
			m.state = stateBrowse
		}
	case stateResult:
		m.state = stateBrowse
		m.message = ""
	}
	return m, nil
}

func (m Model) View() string {
	if m.err != nil {
		return errorStyle.Render("error: " + m.err.Error())
	}

	switch m.state {
	case stateConfirm:
		p := m.players[m.cursor]
		return confirmStyle.Render(fmt.Sprintf(
			"Delete data for %s (%s)?\n\n[y] yes  [n] no",
			p.Name, p.KUID,
		))
	case stateResult:
		return resultStyle.Render(m.message)
	}

	if len(m.players) == 0 {
		return dimStyle.Render("no players found in log")
	}

	lines := make([]string, len(m.players))
	for i, p := range m.players {
		prefix := "  "
		if i == m.cursor {
			prefix = cursorStyle.Render("▶ ")
		}
		lines[i] = fmt.Sprintf("%s%-24s %s", prefix, p.Name, dimStyle.Render(p.KUID))
	}

	list := ""
	for _, l := range lines {
		list += l + "\n"
	}

	help := dimStyle.Render("↑/↓: move  d: delete  r: refresh")
	return lipgloss.JoinVertical(lipgloss.Left, list, "", help)
}

func loadPlayers(parser player.Parser, logPath string) tea.Cmd {
	return func() tea.Msg {
		players, err := parser.ParseFromLog(logPath)
		if err != nil {
			return ErrMsg{err}
		}
		return PlayersLoadedMsg(players)
	}
}

func deletePlayer(d player.Deleter, p player.Player) tea.Cmd {
	return func() tea.Msg {
		results, err := d.Delete(p)
		if err != nil {
			return ErrMsg{err}
		}
		return DeletedMsg{Player: p, Results: results}
	}
}

func formatDeleteResult(p player.Player, results []player.DeleteResult) string {
	msg := fmt.Sprintf("Deleted %s (%s)\n", p.Name, p.KUID)
	for _, r := range results {
		if r.Skipped {
			msg += fmt.Sprintf("  %s: no session data\n", r.Shard)
		} else {
			msg += fmt.Sprintf("  %s: deleted, backup at %s\n", r.Shard, r.BackupDest)
		}
	}
	msg += "\nPress any key to continue."
	return msg
}

var (
	cursorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("4")).Bold(true)
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	confirmStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	resultStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Padding(1, 0)
)
