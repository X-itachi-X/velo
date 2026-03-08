package cmd

import (
	"fmt"
	"time"
	"velo/internal/models"
	"velo/internal/storage"
	"velo/internal/ui"

	"github.com/spf13/cobra"
)

var blockCmd = &cobra.Command{
	Use:   "block [reason]",
	Short: "Block the active task",
	Args:  cobra.ExactArgs(1),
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
			ui.Error("No active task to block.")
			return
		}

		task, err := storage.GetTask(state.ActiveTaskID)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		reason := args[0]
		elapsed := time.Since(state.StartTime).Hours()
		
		task.Status = models.StatusBlocked
		err = storage.UpdateTask(task)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		state.AccumulatedTime += elapsed
		state.ActiveTaskID = ""
		
		err = storage.SaveState(state)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		ui.Warn(fmt.Sprintf("Task %s blocked: %s", task.ID, reason))
	},
}

func init() {
	rootCmd.AddCommand(blockCmd)
}
