package cmd

import (
	"fmt"
	"time"
	"velo/internal/models"
	"velo/internal/storage"
	"velo/internal/ui"

	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start [ID]",
	Short: "Start a task",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if !storage.IsInitialized() {
			ui.Error("Not a velo repository")
			return
		}

		id := args[0]
		state, err := storage.LoadState()
		if err != nil {
			ui.Error(err.Error())
			return
		}

		if state.ActiveTaskID != "" {
			ui.Error(fmt.Sprintf("Task %s is already active. Stop or complete it first.", state.ActiveTaskID))
			return
		}

		task, err := storage.GetTask(id)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		if task.Status == models.StatusDone {
			ui.Error("Task is already done")
			return
		}

		task.Status = models.StatusInProgress
		err = storage.UpdateTask(task)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		state.ActiveTaskID = id
		state.StartTime = time.Now()
		
		err = storage.SaveState(state)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		ui.Success(fmt.Sprintf("Started task: %s", id))
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
