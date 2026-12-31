package cmd

import (
	"errors"

	"github.com/spf13/cobra"
)

// jarManager is the part of minecraft.AuMc that the jar commands use
type jarManager interface {
	BuildNewJar() error
	PublishNewJar(filename string) error
}

func loadJarManager() (jarManager, error) {
	return loadApp()
}

func newBuildNewJarCmd(load func() (jarManager, error)) *cobra.Command {
	return &cobra.Command{
		Use:   "build-new-jar",
		Short: "Build the configured version of Spigot Minecraft",
		Long: `Builds the version of Spigot Minecraft set in the configuration file using
BuildTools and copies it to the Git repo for publication.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			app, err := load()
			if err != nil {
				return err
			}
			return app.BuildNewJar()
		},
	}
}

func newPublishNewJarCmd(load func() (jarManager, error)) *cobra.Command {
	var filename string

	cmd := &cobra.Command{
		Use:   "publish-new-jar",
		Short: "Publish jarfile to GitHub and create MSM jargroup",
		Long: `Push a Minecraft jarfile to GitHub and create a JarGroup for it in MSM.
The file must be in the jars directory of the configured Git repo. Without
--filename, the Spigot jar for the configured Minecraft version is published.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("filename") && filename == "" {
				return errors.New("--filename is empty")
			}
			app, err := load()
			if err != nil {
				return err
			}
			return app.PublishNewJar(filename)
		},
	}

	cmd.Flags().StringVarP(&filename, "filename", "f", "", "Name of the jarfile to publish, such as spigot-1.20.1.jar")
	return cmd
}

func init() {
	rootCmd.AddCommand(newBuildNewJarCmd(loadJarManager))
	rootCmd.AddCommand(newPublishNewJarCmd(loadJarManager))
}
