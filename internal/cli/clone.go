package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var cloneCmd = &cobra.Command{
	Use:   "clone",
	Short: "Clone a repository using mgit",
	Long:  "Clone a repository using mgit, including setting up necessary configurations and dependencies.",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Println("Error: No repository URL provided.")
			return
		}
		repoURL := args[0]
		fmt.Println("Cloning repository:", repoURL)
		fmt.Println("mgit clone: Cloning repository...")
	},
}

func init() {
	rootCmd.AddCommand(cloneCmd)
}
