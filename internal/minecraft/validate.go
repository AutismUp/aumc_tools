package minecraft

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// These mirror is_valid_name in MSM's init script, which applies to both
// servers and jargroups. Names are also used to build paths that are passed to
// "rm -rf", so they must never be empty or contain path separators.
var (
	validMSMName    = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	reservedMSMName = regexp.MustCompile(`^(start|stop|restart|version|server|jargroup|all|config|update|help|--.*)$`)
)

var validJarFilename = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*\.jar$`)

// ValidateWorldName checks that name is one MSM accepts as a server name
func ValidateWorldName(name string) error {
	return validateMSMName("world", name)
}

func validateMSMName(kind, name string) error {
	if name == "" {
		return fmt.Errorf("%s name is empty", kind)
	}
	if !validMSMName.MatchString(name) {
		return fmt.Errorf("invalid %s name %q: only letters, numbers, dashes and underscores are allowed", kind, name)
	}
	if reservedMSMName.MatchString(name) {
		return fmt.Errorf("invalid %s name %q: it is reserved by MSM", kind, name)
	}
	return nil
}

// jargroupName converts a jar filename to an MSM jargroup name,
// for example "spigot-1.20.1.jar" to "1_20_1"
func jargroupName(filename string) (string, error) {
	if !validJarFilename.MatchString(filename) {
		return "", fmt.Errorf("invalid jar filename %q: expected a name such as spigot-1.20.1.jar, without a path", filename)
	}
	name := strings.TrimSuffix(strings.TrimPrefix(filename, "spigot-"), ".jar")
	name = strings.NewReplacer(".", "_", "-", "_").Replace(name)
	return name, validateMSMName("jargroup", name)
}

// validateBuildConfig checks the settings BuildNewJar uses. Its cleanup deletes
// temp_folders and temp_files, so they must stay inside build_directory.
func (a *AuMc) validateBuildConfig() error {
	build := &a.config.BuildConfig
	if !filepath.IsAbs(build.BuildDirectory) {
		return fmt.Errorf("build_config.build_directory must be an absolute path, got %q", build.BuildDirectory)
	}
	if build.MinecraftVersion == "" {
		return fmt.Errorf("build_config.minecraft_version is required")
	}
	if err := a.validateJarGitRepo(); err != nil {
		return err
	}
	for _, entry := range slices.Concat(build.TempFolders, build.TempFiles) {
		if !filepath.IsLocal(entry) || filepath.Clean(entry) == "." {
			return fmt.Errorf("invalid temp_folders or temp_files entry %q: it must be inside build_directory", entry)
		}
	}
	if !fileExists(filepath.Join(build.BuildDirectory, "BuildTools.jar")) {
		return fmt.Errorf("BuildTools.jar was not found in %s", build.BuildDirectory)
	}
	return nil
}

func (a *AuMc) validateJarGitRepo() error {
	if !filepath.IsAbs(a.config.BuildConfig.JarGitRepo) {
		return fmt.Errorf("build_config.jar_git_repo must be an absolute path, got %q", a.config.BuildConfig.JarGitRepo)
	}
	return nil
}

// validateMSMPath checks that msm_path is usable for building server paths
func (a *AuMc) validateMSMPath() error {
	if !filepath.IsAbs(a.config.MSMPath) {
		return fmt.Errorf("msm_path must be an absolute path, got %q", a.config.MSMPath)
	}
	return nil
}
