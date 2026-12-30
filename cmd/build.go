package cmd

import (
	"errors"

	"github.com/spf13/cobra"
)

// buildNewJarCmd represents the build-new-jar command
var buildNewJarCmd = &cobra.Command{
	Use:   "build-new-jar",
	Short: "Build the latest version of Spigot Minecraft",
	Long: `Builds the latest version of Spigot Minecraft using BuildTools
and copies it to the Git repo for publication.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// TODO: Phase 4, Step 4.3
		return errors.New("build-new-jar is not yet implemented")
	},
}

// publishNewJarCmd represents the publish-new-jar command
var publishNewJarCmd = &cobra.Command{
	Use:   "publish-new-jar",
	Short: "Publish jarfile to GitHub and create MSM jargroup",
	Long:  `Push the specified jarfile of Minecraft to GitHub and create a new JarGroup in MSM.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// TODO: Phase 4, Step 4.3
		return errors.New("publish-new-jar is not yet implemented")
	},
}

func init() {
	rootCmd.AddCommand(buildNewJarCmd)
	rootCmd.AddCommand(publishNewJarCmd)

	// Add flags for publish command
	publishNewJarCmd.Flags().StringP("filename", "f", "", "Name of the jarfile to publish")
}
