package status

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"dst-tui/internal/systemd"
)

type StatusMsg []systemd.Service
type ErrMsg struct{ Err error }
type tickMsg time.Time

type Model struct {
	services []systemd.Service
	checker  systemd.StatusChecker
	names    []string
	err      error
}

func New(checker systemd.StatusChecker, serviceNames []string) Model {
	return Model{
		checker: checker,
		names:   serviceNames,
	}
}

func (m Model) Services() []systemd.Service { return m.services }
func (m Model) HasError() bool              { return m.err != nil }

func (m Model) Init() tea.Cmd {
	return tea.Batch(fetchStatus(m.checker, m.names), tick())
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case StatusMsg:
		m.services = []systemd.Service(msg)
		m.err = nil
		return m, nil
	case ErrMsg:
		m.err = msg.Err
		return m, nil
	case tickMsg:
		return m, fetchStatus(m.checker, m.names)
	}
	return m, nil
}

func (m Model) View() string {
	if m.err != nil {
		return errorStyle.Render("error: " + m.err.Error())
	}
	if len(m.services) == 0 {
		return dimStyle.Render("loading...")
	}

	cards := make([]string, len(m.services))
	for i, svc := range m.services {
		cards[i] = renderCard(svc)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, cards...)
}

func fetchStatus(checker systemd.StatusChecker, names []string) tea.Cmd {
	return func() tea.Msg {
		services := make([]systemd.Service, 0, len(names))
		for _, name := range names {
			svc, err := checker.Check(name)
			if err != nil {
				return ErrMsg{err}
			}
			services = append(services, svc)
		}
		return StatusMsg(services)
	}
}

func tick() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func renderCard(svc systemd.Service) string {
	indicator, style := statusIndicator(svc.Status)
	header := style.Render(fmt.Sprintf("%s %s", indicator, svc.Name))
	sub := dimStyle.Render(svc.Sub)
	return cardStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, sub))
}

func statusIndicator(s systemd.Status) (string, lipgloss.Style) {
	switch s {
	case systemd.StatusActive:
		return "●", activeStyle
	case systemd.StatusFailed:
		return "✗", failedStyle
	case systemd.StatusInactive:
		return "○", inactiveStyle
	default:
		return "?", dimStyle
	}
}

var (
	cardStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2).MarginRight(2)
	activeStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true)
	failedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
	inactiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
)
