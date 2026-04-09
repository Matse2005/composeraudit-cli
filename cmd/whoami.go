package cmd

import (
	"fmt"

	"github.com/matse2005/composeraudit-cli/internal/config"
	"github.com/spf13/cobra"
)

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show the currently authenticated user",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("not logged in — run `audit login` first")
		}

		fmt.Printf("Logged in as %s\n", cfg.Email)
		return nil
	},
}
