package cmd

import (
	"fmt"
	"os"
	"velo/internal/storage"
	"velo/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var dashCmd = &cobra.Command{
	Use:   "dash",
	Short: "Open the interactive dashboard",
	Run: func(cmd *cobra.Command, args []string) {
		if !storage.IsInitialized() {
			ui.Error("Not a velo repository")
			return
		}

		tasks, err := storage.LoadBacklog()
		if err != nil {
			ui.Error(err.Error())
			return
		}

		p := tea.NewProgram(ui.InitialDashModel(tasks), tea.WithAltScreen())
		m, err := p.Run()
		if err != nil {
			fmt.Printf("Error running dash: %v", err)
			os.Exit(1)
		}

		if model, ok := m.(ui.DashModel); ok && model.Choice != "" {
			StartTask(model.Choice)
		}
	},
}

func init() {
	rootCmd.AddCommand(dashCmd)
}
