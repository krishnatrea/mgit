package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the current status of mgit",
	Long:  "Show the current status of mgit, including the active git identity and any relevant information.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("mgit status: Active git identity is ...")
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
