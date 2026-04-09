package cmd

import (
	"fmt"

	"github.com/matse2005/composeraudit-cli/internal/config"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove locally stored credentials",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.Clear(); err != nil {
			return fmt.Errorf("failed to clear config: %w", err)
		}

		fmt.Println("✓ Logged out successfully")
		return nil
	},
}
