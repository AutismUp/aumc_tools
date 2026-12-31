package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

// BuildConfig represents the build configuration section
type BuildConfig struct {
	BuildDirectory   string   `json:"build_directory" mapstructure:"build_directory"`
	MinecraftVersion string   `json:"minecraft_version" mapstructure:"minecraft_version"`
	JarGitRepo       string   `json:"jar_git_repo" mapstructure:"jar_git_repo"`
	TempFolders      []string `json:"temp_folders" mapstructure:"temp_folders"`
	TempFiles        []string `json:"temp_files" mapstructure:"temp_files"`
	DeleteSpigotJars bool     `json:"delete_spigot_jars" mapstructure:"delete_spigot_jars"`
}

// WorldConfig represents the world configuration section
type WorldConfig struct {
	ServerPropertiesTemplate string   `json:"server_properties_template" mapstructure:"server_properties_template"`
	Jargroup                 string   `json:"jargroup" mapstructure:"jargroup"`
	MinecraftVersion         string   `json:"minecraft_version" mapstructure:"minecraft_version"`
	WorldNames               []string `json:"world_names" mapstructure:"world_names"`
}

// Config represents the root configuration structure
type Config struct {
	MSMPath     string      `json:"msm_path" mapstructure:"msm_path"`
	WorldConfig WorldConfig `json:"world_config" mapstructure:"world_config"`
	OpUsernames []string    `json:"op_usernames" mapstructure:"op_usernames"`
	BuildConfig BuildConfig `json:"build_config" mapstructure:"build_config"`
}

// DefaultMSMPath is where MSM installs itself
const DefaultMSMPath = "/opt/msm"

// Default returns the settings used when there is no configuration file.
// Values that depend on the machine, such as the build directory, stay empty,
// and so do the world names and operators, so that no command acts on examples.
func Default() *Config {
	return &Config{
		MSMPath: DefaultMSMPath,
		BuildConfig: BuildConfig{
			TempFolders:      []string{"BuildData", "Bukkit", "CraftBukkit", "Spigot", "apache-maven-3.6.0", "work"},
			TempFiles:        []string{"BuildTools.log.txt"},
			DeleteSpigotJars: true,
		},
	}
}

// LoadFromPath reads the configuration file at configPath. Settings that are
// missing get their value from Default. The returned warnings name settings in
// the file that aumc doesn't know, which are usually typing mistakes.
func LoadFromPath(configPath string) (cfg *Config, warnings []string, err error) {
	configPath, err = expandHome(configPath)
	if err != nil {
		return nil, nil, err
	}

	if _, err := os.Stat(configPath); err != nil {
		return nil, nil, fmt.Errorf("cannot open config file: %w", err)
	}

	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("json")
	if err := v.ReadInConfig(); err != nil {
		return nil, nil, fmt.Errorf("config file %s is not valid: %w", configPath, err)
	}

	cfg = &Config{}
	var metadata mapstructure.Metadata
	err = v.Unmarshal(cfg, func(dc *mapstructure.DecoderConfig) { dc.Metadata = &metadata })
	if err != nil {
		return nil, nil, fmt.Errorf("config file %s is not valid: %w", configPath, err)
	}
	slices.Sort(metadata.Unused)
	for _, key := range metadata.Unused {
		warnings = append(warnings, fmt.Sprintf("unknown setting %q in %s is ignored", key, configPath))
	}

	// "aumc init" used to write an empty msm_path, so treat that as missing
	defaults := Default()
	if cfg.MSMPath == "" {
		cfg.MSMPath = defaults.MSMPath
	}
	if !v.IsSet("build_config.temp_folders") {
		cfg.BuildConfig.TempFolders = defaults.BuildConfig.TempFolders
	}
	if !v.IsSet("build_config.temp_files") {
		cfg.BuildConfig.TempFiles = defaults.BuildConfig.TempFiles
	}
	if !v.IsSet("build_config.delete_spigot_jars") {
		cfg.BuildConfig.DeleteSpigotJars = defaults.BuildConfig.DeleteSpigotJars
	}
	return cfg, warnings, nil
}

// expandHome replaces a leading ~/ with the home directory
func expandHome(path string) (string, error) {
	rest, ok := strings.CutPrefix(path, "~/")
	if !ok {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, rest), nil
}

// CreateFiles writes a starter config.json and server.properties.template to
// dir. It never changes files that exist: those are returned in kept.
func CreateFiles(dir string) (created, kept []string, err error) {
	dir, err = filepath.Abs(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to resolve directory: %w", err)
	}
	templatePath := filepath.Join(dir, "server.properties.template")

	cfg := Default()
	cfg.WorldConfig.ServerPropertiesTemplate = templatePath
	cfg.WorldConfig.WorldNames = []string{"world1", "world2"}
	cfg.OpUsernames = []string{"op1", "op2"}
	configJSON, err := json.MarshalIndent(cfg, "", "    ")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to format default config: %w", err)
	}

	for _, file := range []struct {
		path    string
		content []byte
	}{
		{filepath.Join(dir, "config.json"), append(configJSON, '\n')},
		{templatePath, []byte(DefaultServerProperties)},
	} {
		err := writeNewFile(file.path, file.content)
		switch {
		case errors.Is(err, os.ErrExist):
			kept = append(kept, file.path)
		case err != nil:
			return created, kept, err
		default:
			created = append(created, file.path)
		}
	}
	return created, kept, nil
}

// writeNewFile writes a file, and fails with os.ErrExist if it already exists
func writeNewFile(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	if _, err := file.Write(content); err != nil {
		_ = file.Close()
		return fmt.Errorf("failed to write %s: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}
	return nil
}

// Missing returns the settings without a value that some commands need
func (c *Config) Missing() []string {
	var missing []string
	for _, setting := range []struct{ name, value string }{
		{"msm_path", c.MSMPath},
		{"build_config.build_directory", c.BuildConfig.BuildDirectory},
		{"build_config.minecraft_version", c.BuildConfig.MinecraftVersion},
		{"build_config.jar_git_repo", c.BuildConfig.JarGitRepo},
		{"world_config.jargroup", c.WorldConfig.Jargroup},
		{"world_config.minecraft_version", c.WorldConfig.MinecraftVersion},
	} {
		if setting.value == "" {
			missing = append(missing, setting.name)
		}
	}
	return missing
}
