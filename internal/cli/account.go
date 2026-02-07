package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var accountCmd = &cobra.Command{
	Use:   "account",
	Short: "Manage git accounts with mgit",
	Long:  "Manage git accounts with mgit, including listing, adding, and removing accounts.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("mgit account: Managing git accounts...")
	},
}

func init() {
	rootCmd.AddCommand(accountCmd)
}
