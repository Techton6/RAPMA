package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joho/godotenv"

	"RAPMA/internal/ui"
)

func main() {
	_ = godotenv.Load()

	program := tea.NewProgram(ui.New(), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "RAPMA:", err)
		os.Exit(1)
	}
}
