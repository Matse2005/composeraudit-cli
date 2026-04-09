package cmd

import (
	"fmt"
	"strings"
	"syscall"

	"github.com/matse2005/composeraudit-cli/internal/api"
	"github.com/matse2005/composeraudit-cli/internal/config"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with your Composer Audit account",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Print("API Token: ")
		tokenBytes, err := term.ReadPassword(int(syscall.Stdin))
		fmt.Println()
		if err != nil {
			return fmt.Errorf("failed to read token: %w", err)
		}

		token := strings.TrimSpace(string(tokenBytes))
		client := api.New(token)
		user, err := client.Me()
		if err != nil {
			return fmt.Errorf("API error: %w", err)
		}

		if err := config.Save(&config.Config{Email: user.Email, Token: token}); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("✓ Authenticated as %s\n", user.Email)
		return nil
	},
}
