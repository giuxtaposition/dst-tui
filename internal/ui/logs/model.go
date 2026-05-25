package logs

import (
	"bufio"
	"fmt"
	"os/exec"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type LogLineMsg struct {
	Unit string
	Line string
}

type LogErrMsg struct{ Err error }

type Model struct {
	masterViewport viewport.Model
	cavesViewport  viewport.Model
	masterLines    []string
	cavesLines     []string
	masterUnit     string
	cavesUnit      string
	width          int
	height         int
}

const maxLines = 200

func New(masterUnit, cavesUnit string) Model {
	return Model{
		masterUnit: masterUnit,
		cavesUnit:  cavesUnit,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tailLog(m.masterUnit),
		tailLog(m.cavesUnit),
	)
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case LogLineMsg:
		switch msg.Unit {
		case m.masterUnit:
			m.masterLines = appendLine(m.masterLines, msg.Line)
			m.masterViewport.SetContent(joinLines(m.masterLines))
			m.masterViewport.GotoBottom()
		case m.cavesUnit:
			m.cavesLines = appendLine(m.cavesLines, msg.Line)
			m.cavesViewport.SetContent(joinLines(m.cavesLines))
			m.cavesViewport.GotoBottom()
		}
		cmds = append(cmds, tailLog(msg.Unit))

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		half := (msg.Width - 3) / 2
		h := msg.Height - 4
		m.masterViewport = viewport.New(half, h)
		m.cavesViewport = viewport.New(half, h)
		m.masterViewport.SetContent(joinLines(m.masterLines))
		m.cavesViewport.SetContent(joinLines(m.cavesLines))
	}

	var cmd tea.Cmd
	m.masterViewport, cmd = m.masterViewport.Update(msg)
	cmds = append(cmds, cmd)
	m.cavesViewport, cmd = m.cavesViewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	masterPanel := lipgloss.JoinVertical(lipgloss.Left,
		headerStyle.Render("Master"),
		panelStyle.Render(m.masterViewport.View()),
	)
	cavesPanel := lipgloss.JoinVertical(lipgloss.Left,
		headerStyle.Render("Caves"),
		panelStyle.Render(m.cavesViewport.View()),
	)
	return lipgloss.JoinHorizontal(lipgloss.Top, masterPanel, divider, cavesPanel)
}

func tailLog(unit string) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("journalctl", "-u", unit, "-f", "--no-pager", "-n", "1", "-o", "short-iso")
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return LogErrMsg{fmt.Errorf("pipe %s: %w", unit, err)}
		}
		if err := cmd.Start(); err != nil {
			return LogErrMsg{fmt.Errorf("start %s: %w", unit, err)}
		}
		scanner := bufio.NewScanner(stdout)
		if scanner.Scan() {
			return LogLineMsg{Unit: unit, Line: scanner.Text()}
		}
		_ = cmd.Wait()
		return nil
	}
}

func appendLine(lines []string, line string) []string {
	lines = append(lines, line)
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return lines
}

func joinLines(lines []string) string {
	result := ""
	for _, l := range lines {
		result += l + "\n"
	}
	return result
}

var (
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("4")).PaddingBottom(1)
	panelStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder())
	divider     = lipgloss.NewStyle().Width(1).Render(" ")
)
