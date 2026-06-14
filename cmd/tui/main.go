package main

import (
	"os"

	"github.com/charmbracelet/bubbletea"
	"github.com/human-horizon/code-vision/cmd/tui/views"
)

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	initialModel := views.NewApp(path)

	p := tea.NewProgram(initialModel)
	if _, err := p.Run(); err != nil {
		os.Exit(1)
	}
}
