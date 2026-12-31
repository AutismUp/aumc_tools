package cmd

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/AutismUp/aumc_tools/internal/config"
	"github.com/spf13/cobra"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize default configuration files",
		Long: `Creates config.json and server.properties.template in the current directory.
Files that already exist are not changed. Customize the new files, then set the
AU_CONFIG_FILE environment variable to the location of config.json.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cmd.Print("Do you want to create default configuration files? (y/n): ")
			response, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
			if err != nil && response == "" {
				return fmt.Errorf("failed to read the answer: %w", err)
			}
			switch strings.ToLower(strings.TrimSpace(response)) {
			case "y", "yes":
			default:
				cmd.Println("Configuration file creation cancelled.")
				return nil
			}

			created, kept, err := config.CreateFiles(".")
			for _, path := range created {
				cmd.Println("Created:", path)
			}
			for _, path := range kept {
				cmd.Println("Already exists, not changed:", path)
			}
			if err != nil {
				return err
			}
			if len(created) == 0 {
				return nil
			}

			cmd.Println()
			cmd.Println("Next steps:")
			cmd.Println("1. Replace the example world names and operators, and fill in the empty settings")
			cmd.Println("2. If you move server.properties.template, update server_properties_template in config.json")
			cmd.Println("3. Set the AU_CONFIG_FILE environment variable to the path of config.json")
			cmd.Println("   Example: export AU_CONFIG_FILE=/path/to/your/config.json")
			return nil
		},
	}
}

func init() {
	rootCmd.AddCommand(newInitCmd())
}
