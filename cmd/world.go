package cmd

import (
	"errors"
	"fmt"

	"github.com/AutismUp/aumc_tools/internal/config"
	"github.com/AutismUp/aumc_tools/internal/minecraft"
	"github.com/spf13/cobra"
)

// worldManager is the part of minecraft.AuMc that the world commands use
type worldManager interface {
	CreateNewWorld(name, jargroup, version string) error
	DeleteWorld(name string) error
	GetWorldConfig() *config.WorldConfig
}

func loadWorldManager() (worldManager, error) {
	return loadApp()
}

func newCreateNewWorldCmd(load func() (worldManager, error)) *cobra.Command {
	var name, jargroup, version string
	var fromConfig bool

	cmd := &cobra.Command{
		Use:   "create-new-world",
		Short: "Create a new Minecraft world",
		Long: `Create a new world using Autism Up default configurations.
Can create a single world by name or all worlds listed in the configuration file.
With --from-config, the jargroup and version also come from the configuration file.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := load()
			if err != nil {
				return err
			}

			names := []string{name}
			if fromConfig {
				worldConfig := app.GetWorldConfig()
				names = worldConfig.WorldNames
				jargroup = worldConfig.Jargroup
				version = worldConfig.MinecraftVersion
			}

			return forEachWorld(names, func(world string) error {
				return app.CreateNewWorld(world, jargroup, version)
			})
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Name of the Minecraft server to create")
	cmd.Flags().BoolVar(&fromConfig, "from-config", false, "Create all worlds listed in the configuration file")
	cmd.Flags().StringVarP(&jargroup, "jargroup", "j", "", "Jargroup to use for the server")
	cmd.Flags().StringVarP(&version, "version", "v", "", "Version of Minecraft that will be used")
	cmd.MarkFlagsOneRequired("name", "from-config")
	cmd.MarkFlagsMutuallyExclusive("name", "from-config")
	return cmd
}

func newDeleteWorldCmd(load func() (worldManager, error)) *cobra.Command {
	var name string
	var fromConfig bool

	cmd := &cobra.Command{
		Use:   "delete-world",
		Short: "Delete a Minecraft world",
		Long: `Deletes a world using Autism Up configurations.
Saves a backup to your home directory before deletion, and MSM asks you to confirm each world.
Can delete a single world by name or all worlds listed in the configuration file.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := load()
			if err != nil {
				return err
			}

			names := []string{name}
			if fromConfig {
				names = app.GetWorldConfig().WorldNames
			}

			return forEachWorld(names, app.DeleteWorld)
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Name of the Minecraft server to delete")
	cmd.Flags().BoolVar(&fromConfig, "from-config", false, "Delete all worlds listed in the configuration file")
	cmd.MarkFlagsOneRequired("name", "from-config")
	cmd.MarkFlagsMutuallyExclusive("name", "from-config")
	return cmd
}

// forEachWorld checks every name before running action on any of them. A world
// that fails doesn't stop the rest; all failures are returned together.
func forEachWorld(names []string, action func(world string) error) error {
	if len(names) == 0 {
		return errors.New("no world names found in configuration")
	}
	for _, world := range names {
		if err := minecraft.ValidateWorldName(world); err != nil {
			return err
		}
	}

	var errs []error
	for _, world := range names {
		if err := action(world); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", world, err))
		}
	}
	return errors.Join(errs...)
}

func init() {
	rootCmd.AddCommand(newCreateNewWorldCmd(loadWorldManager))
	rootCmd.AddCommand(newDeleteWorldCmd(loadWorldManager))
}
