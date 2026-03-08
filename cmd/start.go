package cmd

import (
	"fmt"
	"os"
	"time"
	"velo/internal/models"
	"velo/internal/storage"
	"velo/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start [ID]",
	Short: "Start a task (opens fuzzy search if no ID is provided)",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if !storage.IsInitialized() {
			ui.Error("Not a velo repository")
			return
		}

		var id string
		if len(args) == 0 {
			tasks, err := storage.LoadBacklog()
			if err != nil {
				ui.Error(err.Error())
				return
			}

			var todoTasks []models.Task
			for _, t := range tasks {
				if t.Status != models.StatusDone && t.Status != models.StatusInProgress {
					todoTasks = append(todoTasks, t)
				}
			}

			if len(todoTasks) == 0 {
				ui.Info("No available tasks to start.")
				return
			}

			m := ui.InitialDashModel(todoTasks)
			m.List.Title = "START TASK"
			p := tea.NewProgram(m, tea.WithAltScreen())
			res, err := p.Run()
			if err != nil {
				fmt.Printf("Error: %v", err)
				os.Exit(1)
			}

			if model, ok := res.(ui.DashModel); ok && model.Choice != "" {
				id = model.Choice
			} else {
				return
			}
		} else {
			id = args[0]
		}

		StartTask(id)
	},
}

func StartTask(id string) error {
	state, err := storage.LoadState()
	if err != nil {
		ui.Error(err.Error())
		return err
	}

	if state.ActiveTaskID != "" {
		ui.Error(fmt.Sprintf("Task %s is already active. Stop it first.", state.ActiveTaskID))
		return fmt.Errorf("active task exists")
	}

	task, err := storage.GetTask(id)
	if err != nil {
		ui.Error(err.Error())
		return err
	}

	if task.Status == models.StatusDone {
		ui.Error("Task is already done")
		return fmt.Errorf("task done")
	}

	task.Status = models.StatusInProgress
	err = storage.UpdateTask(task)
	if err != nil {
		ui.Error(err.Error())
		return err
	}

	state.ActiveTaskID = id
	state.StartTime = time.Now()
	err = storage.SaveState(state)
	if err != nil {
		ui.Error(err.Error())
		return err
	}

	ui.Success(fmt.Sprintf("Started task: %s", id))
	return nil
}

func init() {
	rootCmd.AddCommand(startCmd)
}
