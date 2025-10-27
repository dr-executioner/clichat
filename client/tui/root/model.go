package root

import (
	"clichat/client/tui/tabs"
	"clichat/client/tui/textinput/login"
	"clichat/client/tui/textinput/register"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	tb     tea.Model
	width  int
	height int
}

func New() Model {
	loginForm := login.New()
	registerForm := register.New()

	tb := tabs.New(
		[]string{"Login", "Register"},
		[]tea.Model{loginForm, registerForm},
	)

	return Model{tb: tb}
}

func (m Model) Init() tea.Cmd {
	return m.tb.Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	var cmd tea.Cmd
	m.tb, cmd = m.tb.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	content := m.tb.View()

	// Center both horizontally & vertically
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}

