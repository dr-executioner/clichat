package login

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	username textinput.Model
	password textinput.Model
}

func New() Model {
	u := textinput.New()
	u.Placeholder = "Username"
	u.Width = 160

	p := textinput.New()
	p.Placeholder = "Password"
	p.Width = 160
	p.EchoMode = textinput.EchoPassword
	p.EchoCharacter = '•'

	return Model{username: u, password: p}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	m.username, _ = m.username.Update(msg)
	m.password, _ = m.password.Update(msg)
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	return "Login\n\n" + m.username.View() + "\n" + m.password.View()
}
