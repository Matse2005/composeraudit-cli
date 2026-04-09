package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Send a dependency report to the dashboard",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("report command — coming soon")
		return nil
	},
}
