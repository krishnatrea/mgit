package cli

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "mgit",
	Short: "mgit manages multiple git identities safely",
	Long:  "mgit helps you clone repositories using the correct git account without interfering with normal git commands.",
}

func Execute() error {
	return rootCmd.Execute()
}
