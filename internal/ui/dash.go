package ui

import (
	"velo/internal/models"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Lofi Palette
var (
	MutedPurple = lipgloss.Color("#b79ed4")
	SoftOrange  = lipgloss.Color("#ffb347")
	LofiGray    = lipgloss.Color("#2e2e2e")
	White       = lipgloss.Color("#ffffff")
)

// Shared Styles
var (
	DocStyle = lipgloss.NewStyle().Margin(1, 2)

	TitleStyle = lipgloss.NewStyle().
			Foreground(White).
			Background(MutedPurple).
			Padding(0, 1).
			Bold(true)

	StatusCardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(MutedPurple).
			Padding(1, 2).
			Margin(1, 1).
			Background(LofiGray)
)

// TaskItem implements list.Item for Bubble Tea's list component.
type TaskItem struct {
	Task models.Task
}

func (i TaskItem) Title() string       { return i.Task.ID }
func (i TaskItem) Description() string { return i.Task.Description }
func (i TaskItem) FilterValue() string { return i.Task.ID + " " + i.Task.Description }

// DashModel represents the state of our interactive dashboard.
type DashModel struct {
	List     list.Model
	Choice   string
	Quitting bool
}

// InitialDashModel creates a new dashboard model with the provided tasks.
func InitialDashModel(tasks []models.Task) DashModel {
	items := make([]list.Item, len(tasks))
	for i, t := range tasks {
		items[i] = TaskItem{Task: t}
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "VELO DASHBOARD"
	l.Styles.Title = TitleStyle

	return DashModel{
		List: l,
	}
}

func (m DashModel) Init() tea.Cmd {
	return nil
}

func (m DashModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.Quitting = true
			return m, tea.Quit
		case "enter":
			if i, ok := m.List.SelectedItem().(TaskItem); ok {
				m.Choice = i.Task.ID
				return m, tea.Quit
			}
		}

	case tea.WindowSizeMsg:
		h, v := DocStyle.GetFrameSize()
		m.List.SetSize(msg.Width-h, msg.Height-v)
	}

	var cmd tea.Cmd
	m.List, cmd = m.List.Update(msg)
	return m, cmd
}

func (m DashModel) View() string {
	if m.Choice != "" {
		return "" // Choice returned to the caller
	}
	if m.Quitting {
		return "Closing Dashboard...\n"
	}
	return DocStyle.Render(m.List.View())
}
