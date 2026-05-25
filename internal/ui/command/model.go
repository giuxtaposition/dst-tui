package command

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"dst-tui/internal/pipe"
)

type CommandSentMsg struct {
	Shard   string
	Command string
}
type ErrMsg struct{ Err error }

type shard int

const (
	shardMaster shard = iota
	shardCaves
)

type Model struct {
	input      textinput.Model
	activeShard shard
	masterPipe string
	cavesPipe  string
	writer     pipe.Writer
	lastResult string
	err        error
}

func New(masterPipe, cavesPipe string, writer pipe.Writer) Model {
	ti := textinput.New()
	ti.Placeholder = "c_announce(\"Hello world\")"
	ti.Focus()
	ti.CharLimit = 256
	return Model{
		input:      ti,
		masterPipe: masterPipe,
		cavesPipe:  cavesPipe,
		writer:     writer,
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case CommandSentMsg:
		m.lastResult = fmt.Sprintf("sent to %s: %s", msg.Shard, msg.Command)
		m.err = nil
		m.input.SetValue("")
		return m, nil
	case ErrMsg:
		m.err = msg.Err
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			if m.activeShard == shardMaster {
				m.activeShard = shardCaves
			} else {
				m.activeShard = shardMaster
			}
			return m, nil
		case "enter":
			cmd := m.input.Value()
			if cmd == "" {
				return m, nil
			}
			return m, m.sendCommand(cmd)
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	masterLabel := shardLabel("Master", m.activeShard == shardMaster)
	cavesLabel := shardLabel("Caves", m.activeShard == shardCaves)
	shardSelect := lipgloss.JoinHorizontal(lipgloss.Top, masterLabel, "  ", cavesLabel)

	result := ""
	if m.err != nil {
		result = errorStyle.Render("error: " + m.err.Error())
	} else if m.lastResult != "" {
		result = successStyle.Render(m.lastResult)
	}

	help := dimStyle.Render("tab: switch shard  enter: send  ↑↓: history")

	return lipgloss.JoinVertical(lipgloss.Left,
		shardSelect,
		"",
		m.input.View(),
		"",
		result,
		"",
		help,
	)
}

func (m Model) sendCommand(cmd string) tea.Cmd {
	pipePath := m.masterPipe
	shardName := "Master"
	if m.activeShard == shardCaves {
		pipePath = m.cavesPipe
		shardName = "Caves"
	}
	writer := m.writer
	return func() tea.Msg {
		if err := writer.Write(pipePath, cmd); err != nil {
			return ErrMsg{err}
		}
		return CommandSentMsg{Shard: shardName, Command: cmd}
	}
}

func shardLabel(name string, active bool) string {
	if active {
		return activeShardStyle.Render("[" + name + "]")
	}
	return inactiveShardStyle.Render("[" + name + "]")
}

var (
	activeShardStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("4")).Bold(true).Underline(true)
	inactiveShardStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	dimStyle           = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	errorStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	successStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
)
