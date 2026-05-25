package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"dst-tui/internal/config"
	"dst-tui/internal/pipe"
	"dst-tui/internal/player"
	"dst-tui/internal/systemd"
	"dst-tui/internal/ui/command"
	"dst-tui/internal/ui/logs"
	"dst-tui/internal/ui/players"
	"dst-tui/internal/ui/status"
)

type tab int

const (
	tabStatus tab = iota
	tabLogs
	tabPlayers
	tabCommand
	tabCount
)

var tabNames = []string{"Status", "Logs", "Players", "Command"}

type Model struct {
	active  tab
	status  status.Model
	logs    logs.Model
	players players.Model
	command command.Model
	width   int
	height  int
}

func New(cfg config.Config) Model {
	checker := systemd.SystemdChecker{Runner: systemd.ExecRunner{}}
	serviceNames := []string{cfg.Services.Master, cfg.Services.Caves, cfg.Services.Update}

	logPath := fmt.Sprintf("%s/Master/server_log.txt", cfg.ClusterDir)

	deleter := player.FSDeleter{
		ClusterDir: cfg.ClusterDir,
		BackupDir:  cfg.BackupDir,
		FileOps:    player.OSFileOps{},
	}

	return Model{
		status:  status.New(checker, serviceNames),
		logs:    logs.New(cfg.Services.Master, cfg.Services.Caves),
		players: players.New(player.FileParser{}, deleter, logPath),
		command: command.New(cfg.MasterPipe, cfg.CavesPipe, pipe.FileWriter{}),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.status.Init(),
		m.logs.Init(),
		m.players.Init(),
		m.command.Init(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "1":
			m.active = tabStatus
			return m, nil
		case "2":
			m.active = tabLogs
			return m, nil
		case "3":
			m.active = tabPlayers
			return m, nil
		case "4":
			m.active = tabCommand
			return m, nil
		case "tab":
			m.active = (m.active + 1) % tabCount
			return m, nil
		case "shift+tab":
			m.active = (m.active + tabCount - 1) % tabCount
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, m.updateActive(msg)
}

func (m *Model) updateActive(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch m.active {
	case tabStatus:
		m.status, cmd = m.status.Update(msg)
	case tabLogs:
		m.logs, cmd = m.logs.Update(msg)
	case tabPlayers:
		m.players, cmd = m.players.Update(msg)
	case tabCommand:
		m.command, cmd = m.command.Update(msg)
	}
	// Always forward background messages to status (for auto-refresh)
	if _, isKey := msg.(tea.KeyMsg); !isKey {
		if _, isWindow := msg.(tea.WindowSizeMsg); !isWindow {
			m.status, _ = m.status.Update(msg)
		}
	}
	return cmd
}

func (m Model) View() string {
	header := m.renderHeader()
	content := m.renderActive()
	footer := m.renderFooter()

	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}

func (m Model) renderHeader() string {
	tabs := make([]string, len(tabNames))
	for i, name := range tabNames {
		if tab(i) == m.active {
			tabs[i] = activeTabStyle.Render(name)
		} else {
			tabs[i] = inactiveTabStyle.Render(name)
		}
	}
	tabBar := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	title := titleStyle.Render("dst-tui")
	return lipgloss.JoinHorizontal(lipgloss.Center, title, "  ", tabBar)
}

func (m Model) renderActive() string {
	contentHeight := m.height - 4
	style := contentStyle.Height(contentHeight).Width(m.width - 2)

	switch m.active {
	case tabStatus:
		return style.Render(m.status.View())
	case tabLogs:
		return style.Render(m.logs.View())
	case tabPlayers:
		return style.Render(m.players.View())
	case tabCommand:
		return style.Render(m.command.View())
	}
	return ""
}

func (m Model) renderFooter() string {
	help := "1-4/tab: switch  q: quit"
	return footerStyle.Width(m.width).Render(help)
}

var (
	titleStyle       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	activeTabStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("4")).Underline(true).Padding(0, 1)
	inactiveTabStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Padding(0, 1)
	contentStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	footerStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).BorderTop(true).BorderStyle(lipgloss.NormalBorder())
)
