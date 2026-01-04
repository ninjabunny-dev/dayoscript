package cmd

import (
	tea "github.com/charmbracelet/bubbletea"
)

type model struct {}

func initialModel() model {
	return model{
	}
}

func (m model) Init() tea.Cmd {
    return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {

    // Is it a key press?
    case tea.KeyMsg:

        // Cool, what was the actual key pressed?
        switch msg.String() {

        // These keys should exit the program.
        case "ctrl+c", "q":
            return m, tea.Quit
        }
    }
    return m, nil
}

func (m model) View() string {
    // The header
    s := "header\n\n"

    // The footer
    s += "\nPress q to quit.\n"

    // Send the UI for rendering
    return s
}