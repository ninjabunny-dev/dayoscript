package cmd

import (
	tea "github.com/charmbracelet/bubbletea"
)

type identifier struct {
}

type pane struct {
	name string
}

type dayolect struct {
	name        string
	identifiers []identifier
}

type model struct {
	dayolects             []dayolect
	dayolectLenght        int
	panes                 []pane
	selectedPaneIndex     int
	selectedDayolectIndex int
}

func initialModel() model {
	newPanes := []pane{
		pane{
			name: "Dayolect",
		},
		pane{
			name: "Identifiers",
		},
	}

	return model{
		dayolects:             []dayolect{},
		dayolectLenght:        0,
		panes:                 newPanes,
		selectedDayolectIndex: 0,
		selectedPaneIndex:     0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up":
			switch m.panes[m.selectedPaneIndex].name {
			case "Dayolect":
				m.prevDayolect()

				//case "Settings":
				//	m.prevMarker()
			}

		case "down":
			switch m.panes[m.selectedPaneIndex].name {
			case "Dayolect":
				m.nextDayolect()

				//case "Settings":
				//	m.nextMarker()
			}

		case "left":
			//m.prevPane()

		case "right":
			//m.nextPane()
		}
	}
	return m, nil
}

func (m model) View() string {
	// The header
	s := "header\n\n"

	for index, dayolect := range m.dayolects {
		if index == m.selectedDayolectIndex {
			s += "> " + dayolect.name + "\n"
		} else {
			s += "  " + dayolect.name + "\n"
		}
	}
	// The footer
	s += "\nPress q to quit.\n"

	// Send the UI for rendering
	return s
}

func (m *model) addDayolect(name string) {
	newIdentifiers := []identifier{}

	m.dayolects = append(m.dayolects, dayolect{
		name:        name,
		identifiers: newIdentifiers,
	})

	m.dayolectLenght = len(m.dayolects) - 1
}

func (m *model) prevDayolect() {
	m.selectedDayolectIndex -= 1
	if m.selectedDayolectIndex < 0 {
		m.selectedDayolectIndex = 0
	}
}

func (m *model) nextDayolect() {
	m.selectedDayolectIndex += 1
	if m.selectedDayolectIndex > m.dayolectLenght {
		m.selectedDayolectIndex = m.dayolectLenght
	}
}
