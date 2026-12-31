package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/AutismUp/aumc_tools/internal/config"
	"github.com/AutismUp/aumc_tools/internal/minecraft"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var cfgFile string

// version is set by the Makefile
var version = "dev"

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "aumc",
	Short: "Autism Up Minecraft Tool - CLI wrapper for managing Minecraft servers",
	Long: `AUMC is a CLI tool for managing Minecraft servers specifically for AU's configuration.
The tool handles server creation, jar building, world management, and configuration 
for Minecraft servers using MSM (Minecraft Server Manager).`,
	Version:      version,
	SilenceUsage: true,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Cobra's Print functions write to stderr unless an output is set
	rootCmd.SetOut(os.Stdout)
	rootCmd.SetGlobalNormalizationFunc(normalizeFlag)

	// Global persistent flag for config file
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $AU_CONFIG_FILE or ./config.json)")
}

// normalizeFlag accepts underscores in flag names, because the Python version
// spelled --from-config as --from_config.
func normalizeFlag(_ *pflag.FlagSet, name string) pflag.NormalizedName {
	return pflag.NormalizedName(strings.ReplaceAll(name, "_", "-"))
}

// loadApp creates the AuMc instance that a command works with
func loadApp() (*minecraft.AuMc, error) {
	cfg, _, err := loadConfig()
	if err != nil {
		return nil, err
	}
	return minecraft.NewAuMc(cfg), nil
}

// loadConfig loads the config file and reports on stderr which one is used.
// Without a config file it returns the built-in defaults and an empty path.
func loadConfig() (cfg *config.Config, path string, err error) {
	path, err = findConfigFile()
	if err != nil {
		return nil, "", err
	}
	if path == "" {
		fmt.Fprintln(os.Stderr, "No config file found, using built-in defaults. Run 'aumc init' to create one.")
		return config.Default(), "", nil
	}

	cfg, warnings, err := config.LoadFromPath(path)
	if err != nil {
		return nil, "", err
	}
	fmt.Fprintln(os.Stderr, "Using config file:", path)
	for _, warning := range warnings {
		fmt.Fprintln(os.Stderr, "WARNING:", warning)
	}
	return cfg, path, nil
}

// findConfigFile returns the path from --config, then AU_CONFIG_FILE, then
// ./config.json if it exists. It returns an empty path if there is none.
func findConfigFile() (string, error) {
	if cfgFile != "" {
		return cfgFile, nil
	}
	if path := os.Getenv("AU_CONFIG_FILE"); path != "" {
		return path, nil
	}
	_, err := os.Stat("config.json")
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("cannot open config file: %w", err)
	}
	return "config.json", nil
}
