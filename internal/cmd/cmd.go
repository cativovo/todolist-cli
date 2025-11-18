package cmd

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/cativovo/todolist-cli/internal/inmemory"
	"github.com/cativovo/todolist-cli/internal/todo"
	"github.com/cativovo/todolist-cli/internal/tui"
)

func Execute() {
	todoStore := inmemory.NewTodoStore()
	todoService := todo.NewService(todoStore)
	ui := tui.New(todoService)
	p := tea.NewProgram(ui)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
