package cmd

import (
	"crypto/rand"
	"fmt"
	"velo/internal/models"
	"velo/internal/storage"
	"velo/internal/ui"

	"github.com/spf13/cobra"
)

var (
	taskType string
	taskTime float64
)

var addCmd = &cobra.Command{
	Use:   "add [description]",
	Short: "Add a new task to the backlog",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if !storage.IsInitialized() {
			ui.Error("Not a velo repository (run 'velo init' first)")
			return
		}

		description := args[0]
		
		id := generateID()
		
		task := models.Task{
			ID:            id,
			Description:   description,
			Type:          models.TaskType(taskType),
			EstimatedTime: taskTime,
			Status:        models.StatusTodo,
		}

		err := storage.AddTask(task)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		ui.Success(fmt.Sprintf("Added task: %s [%s]", id, description))
	},
}

func generateID() string {
	b := make([]byte, 4)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func init() {
	addCmd.Flags().StringVarP(&taskType, "type", "y", "feat", "Type of task (feat|bug)")
	addCmd.Flags().Float64VarP(&taskTime, "time", "t", 1.0, "Estimated time in hours")
	rootCmd.AddCommand(addCmd)
}
