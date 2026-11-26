package main

import (
	tea "charm.land/bubbletea/v2"
	textinput "github.com/charmbracelet/bubbles/textinput"
)

func InitialModel() model {

	input := textinput.New()
	input.Placeholder = "billy bob thorton"

	return model{
		textInput: input,
		cursor:    1,
	}
}

// can perform some initial I/O if needed
func (m model) Init() tea.Cmd {
	return nil
}

// event handlers for various application inputs
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.KeyPressMsg:

		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		}

	}

	return m, nil
}

// renders a UI based on the current model state
func (m model) View() tea.View {
	s := "Enter your name:"
	s += m.textInput.Prompt

	return tea.NewView(s)
}
