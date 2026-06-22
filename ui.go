package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#D7008F")).
			Padding(0, 2)

	streakStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFD700"))

	labelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00D7FF")).
			MarginTop(1)

	goalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A8A8A8")).
			MarginLeft(2)

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8A8A8A")).
			MarginTop(1)

	frameStyle = lipgloss.NewStyle().
			Padding(1, 3)
)

// model is the prompt's Bubble Tea state. It captures the typed answer and the
// derived action; all side effects (logging, shutdown, delay) happen in main
// after the program exits, keeping the UI free of I/O.
type model struct {
	ti           textinput.Model
	weekday      string
	plan         DayPlan
	streak       int
	delayMinutes int

	answered bool
	result   action
}

func newModel(weekday string, plan DayPlan, streak int, delayMinutes int) model {
	ti := textinput.New()
	ti.Placeholder = "type your answer…"
	ti.Focus()
	ti.CharLimit = 64
	ti.Width = 32
	return model{
		ti:           ti,
		weekday:      weekday,
		plan:         plan,
		streak:       streak,
		delayMinutes: delayMinutes,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.Type {
		case tea.KeyCtrlC:
			// Consume Ctrl+C and do nothing — you don't get to drop to a shell.
			return m, nil
		case tea.KeyEnter:
			m.result = classifyInput(m.ti.Value())
			m.answered = true
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.ti, cmd = m.ti.Update(msg)
	return m, cmd
}

func (m model) View() string {
	var b strings.Builder

	b.WriteString(headerStyle.Render(fmt.Sprintf("DID YOU WORK OUT TODAY? — %s", m.weekday)))
	b.WriteString("\n")
	b.WriteString(streakStyle.Render(fmt.Sprintf("🔥 Current streak: %d workout-days — don't break it", m.streak)))
	b.WriteString("\n")

	b.WriteString(labelStyle.Render(m.plan.Label))
	b.WriteString("\n")
	for _, g := range m.plan.Goals {
		b.WriteString(goalStyle.Render("☐ " + g))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(m.ti.View())
	b.WriteString("\n")

	b.WriteString(footerStyle.Render(fmt.Sprintf(
		"yes / just did → continue   ·   delay → %d more min   ·   anything else → POWER OFF",
		m.delayMinutes)))

	return frameStyle.Render(b.String())
}
