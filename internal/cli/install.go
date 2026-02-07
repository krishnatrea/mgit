package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install mgit",
	Long:  "Install mgit, including setting up necessary configurations and dependencies.",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("mgit install: Installing mgit...")
	},
}

func init() {
	rootCmd.AddCommand(installCmd)
}
