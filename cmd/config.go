package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func newCheckConfigCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check-config",
		Short: "Display current configuration",
		Long: `Prints the settings aumc will use, including built-in defaults for settings
that are missing from the configuration file.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, _, err := loadConfig()
			if err != nil {
				return err
			}
			configJSON, err := json.MarshalIndent(cfg, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to format config: %w", err)
			}

			cmd.Println("Current Configuration:")
			cmd.Println(string(configJSON))
			if missing := cfg.Missing(); len(missing) > 0 {
				cmd.PrintErrln("Not set, and needed by some commands:", strings.Join(missing, ", "))
			}
			return nil
		},
	}
}

func newReloadConfigCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "reload-config",
		Short: "Reload configuration file",
		Long:  `Reloads the configuration file from disk and checks that it is valid.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, path, err := loadConfig()
			if err != nil {
				return err
			}
			if path == "" {
				return errors.New("there is no config file to reload")
			}
			cmd.Println("Configuration reloaded successfully from:", path)
			return nil
		},
	}
}

func init() {
	rootCmd.AddCommand(newCheckConfigCmd())
	rootCmd.AddCommand(newReloadConfigCmd())
}
