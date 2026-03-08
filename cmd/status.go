package cmd

import (
	"fmt"
	"time"
	"velo/internal/storage"
	"velo/internal/ui"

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

		ui.Info(fmt.Sprintf("Active Task: %s [%s]", ui.Highlight(task.ID), task.Description))
		fmt.Printf("Status:      %s\n", task.Status)
		fmt.Printf("Time Spent:  %.2fh\n", totalElapsed)
		
		if remaining < 0 {
			fmt.Printf("Time Left:   %s%.2fh (Overtime)%s\n", ui.Red, remaining, ui.Reset)
		} else {
			fmt.Printf("Time Left:   %.2fh\n", remaining)
		}
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
