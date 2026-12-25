package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	var err error
	switch {
	case len(os.Args) == 1:
		_, err = tea.NewProgram(newModel(), tea.WithAltScreen()).Run()
	case len(os.Args) == 2 && os.Args[1] == "sync":
		err = syncNow(today())
	default:
		err = fmt.Errorf("Aufruf: wallctl [sync]")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "wallctl:", err)
		os.Exit(1)
	}
}
