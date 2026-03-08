package cmd

import (
	"velo/internal/models"
	"velo/internal/storage"
	"velo/internal/ui"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new Velo project",
	Run: func(cmd *cobra.Command, args []string) {
		err := storage.EnsureVeloDir()
		if err != nil {
			ui.Error(err.Error())
			return
		}

		err = storage.SaveBacklog(nil)
		if err != nil {
			ui.Error(err.Error())
			return
		}

		err = storage.SaveState(models.State{})
		if err != nil {
			ui.Error(err.Error())
			return
		}
		
		ui.Success("Initialized empty Velo repository in .velo/")
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
