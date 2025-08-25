package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	lg "github.com/charmbracelet/lipgloss"
)

type model struct {
	counter  int
	quitting bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit

		case "up", "+":
			m.counter += 1

		case "down", "-":
			m.counter -= 1

		case "d":
			m.counter += m.counter

		case "r":
			m.counter = 0
		}
	}

	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return quitStyle.Render("Goodbye! \n")
	}

	header := headerStyle.Render("🫧 Bubble Tea Counter 🧮")

	var counterDisplay string
	if m.counter > 0 {
		counterDisplay = positiveStyle.Render(fmt.Sprintf("Count: %d", m.counter))
	} else if m.counter < 0 {
		counterDisplay = negativeStyle.Render(fmt.Sprintf("Count: %d", m.counter))
	} else {
		counterDisplay = neutralSTyle.Render(fmt.Sprintf("Count: %d", m.counter))
	}

	instructions := instructionStyle.Render("↑/+ increment • ↓/− decrement • d double • r reset • q/ctrl+c quit")

	return lg.JoinVertical(
		lg.Center,
		"",
		header,
		"",
		counterDisplay,
		"",
		instructions,
		"",
	)
}

var textBaseStyle = lg.NewStyle().
	Foreground(lg.Color("#04B575")).
	Bold(true).
	Width(30).
	Align(lg.Center)

var (
	baseStyle = lg.NewStyle().
			Padding(1, 2).
			Margin(1).
			Border(lg.RoundedBorder()).
			BorderForeground(lg.Color("#874BFE"))

	headerStyle = lg.NewStyle().
			Foreground(lg.Color("#FAFAFA")).
			Background(lg.Color("#7D56F4")).
			Padding(0, 1).
			Bold(true).
			Width(30).
			Align(lg.Center)

	positiveStyle = textBaseStyle.
			Foreground(lg.Color("#04B575"))

	negativeStyle = textBaseStyle.
			Foreground(lg.Color("#FF5F87"))

	neutralSTyle = textBaseStyle.
			Foreground(lg.Color("#FFFFFF"))

	instructionStyle = lg.NewStyle().
				Foreground(lg.Color("#626262")).
				Italic(true).
				Width(30).
				Align(lg.Center)

	quitStyle = lg.NewStyle().
			Foreground(lg.Color("#FF5F87")).
			Bold(true).
			Padding(1).
			Border(lg.RoundedBorder()).
			BorderForeground(lg.Color("#FF5f87"))
)

func main() {
	initialModel := model{
		counter:  0,
		quitting: false,
	}

	program := tea.NewProgram(
		initialModel,
		tea.WithAltScreen(),
		tea.WithMouseAllMotion(),
	)

	if _, err := program.Run(); err != nil {
		fmt.Printf("Error running program: %v/n", err)
		os.Exit(1)
	}
}
