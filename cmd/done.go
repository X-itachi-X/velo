package cmd

import (
	"fmt"
	"time"
	"velo/internal/models"
	"velo/internal/storage"
	"velo/internal/ui"

	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done",
	Short: "Mark the active task as done",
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
			ui.Error("No active task to complete.")
			return
		}

		task, err := storage.GetTask(state.ActiveTaskID)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		elapsed := time.Since(state.StartTime).Hours()
		totalTime := state.AccumulatedTime + elapsed
		
		task.Status = models.StatusDone
		task.ActualTime = totalTime
		
		err = storage.UpdateTask(task)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		state.ActiveTaskID = ""
		state.AccumulatedTime = 0
		
		err = storage.SaveState(state)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		ui.Success(fmt.Sprintf("Task %s completed in %.2fh", task.ID, totalTime))
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
