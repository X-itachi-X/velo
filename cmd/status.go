package cmd

import (
	"fmt"
	"time"
	"velo/internal/storage"
	"velo/internal/ui"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the status of the active task",
	Run: func(cmd *cobra.Command, args []string) {
		if !storage.IsInitialized() {
			ui.Error("Not a velo repository")
			return
		}

		state, err := storage.LoadState()
		if err != nil {
			ui.Error(err.Error())
			return
		}

		if state.ActiveTaskID == "" {
			ui.Info("No active task.")
			return
		}

		task, err := storage.GetTask(state.ActiveTaskID)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		elapsed := time.Since(state.StartTime).Hours()
		totalElapsed := state.AccumulatedTime + elapsed
		remaining := task.EstimatedTime - totalElapsed

		// Build content for the status card
		idRow := fmt.Sprintf("%s: %s", ui.Highlight("ID"), task.ID)
		descRow := fmt.Sprintf("%s: %s", ui.Highlight("DESC"), task.Description)
		spentRow := fmt.Sprintf("%s: %.2fh", ui.Highlight("SPENT"), totalElapsed)

		timeLeftLabel := ui.Highlight("LEFT")
		timeLeftVal := fmt.Sprintf("%.2fh", remaining)
		if remaining < 0 {
			timeLeftVal = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5555")).Render(fmt.Sprintf("%.2fh (Overtime)", remaining))
		}
		leftRow := fmt.Sprintf("%s: %s", timeLeftLabel, timeLeftVal)

		cardContent := lipgloss.JoinVertical(
			lipgloss.Left,
			ui.TitleStyle.Render(" ACTIVE TASK "),
			"",
			idRow,
			descRow,
			spentRow,
			leftRow,
		)

		fmt.Println(ui.StatusCardStyle.Render(cardContent))
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
