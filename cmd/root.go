package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "velo",
	Short: "Velo is a local CLI project management tool",
	Long:  `Velo acts like Git but for task management and timeboxing. it lives directly inside your project directory in a hidden .velo folder.`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Add root flags here if needed
}
