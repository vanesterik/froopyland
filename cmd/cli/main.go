package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/vanesterik/froopyland/internal/ui"
)

func main() {
	if _, err := tea.NewProgram(ui.NewModel()).Run(); err != nil {
		fmt.Printf("Could not start program :(\n%v\n", err)
		os.Exit(1)
	}
}
