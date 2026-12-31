package minecraft

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/AutismUp/aumc_tools/internal/config"
	"github.com/AutismUp/aumc_tools/internal/mcprops"
)

// AuMc is the main business logic handler for Autism Up Minecraft server management
type AuMc struct {
	config *config.Config
	run    runFunc
}

// NewAuMc creates a new AuMc instance by loading configuration from the specified path
func NewAuMc(configPath string) (*AuMc, error) {
	cfg, err := config.LoadFromPath(configPath)
	if err != nil {
		return nil, err
	}

	return &AuMc{
		config: cfg,
		run:    runCommand,
	}, nil
}

// GetConfig returns the full configuration
func (a *AuMc) GetConfig() *config.Config {
	return a.config
}

// GetBuildConfig returns the build configuration section
func (a *AuMc) GetBuildConfig() *config.BuildConfig {
	return &a.config.BuildConfig
}

// GetWorldConfig returns the world configuration section
func (a *AuMc) GetWorldConfig() *config.WorldConfig {
	return &a.config.WorldConfig
}

// GetMSMPath returns the MSM path from configuration
func (a *AuMc) GetMSMPath() string {
	return a.config.MSMPath
}

// GetOpUsernames returns the list of operator usernames
func (a *AuMc) GetOpUsernames() []string {
	return a.config.OpUsernames
}

// BuildNewJar cleans up previous jar build content and builds the desired version of Spigot
func (a *AuMc) BuildNewJar() error {
	buildConfig := &a.config.BuildConfig

	// Step 1: Remove temporary directories
	fmt.Printf("Removing temporary directories from %s\n", buildConfig.BuildDirectory)
	for _, dir := range buildConfig.TempFolders {
		dirPath := filepath.Join(buildConfig.BuildDirectory, dir)
		if dirExists(dirPath) {
			fmt.Printf("  Removing: %s\n", dirPath)
			if err := os.RemoveAll(dirPath); err != nil {
				fmt.Printf("  Error: %s, %v\n", dirPath, err)
				// Continue with other cleanup even if one fails
			}
		}
	}

	// Step 2: Remove temporary files
	fmt.Printf("Removing temporary files from %s\n", buildConfig.BuildDirectory)
	for _, file := range buildConfig.TempFiles {
		filePath := filepath.Join(buildConfig.BuildDirectory, file)
		if fileExists(filePath) {
			fmt.Printf("  Removing: %s\n", filePath)
			if err := os.Remove(filePath); err != nil {
				fmt.Printf("  Error: %s, %v\n", filePath, err)
				// Continue with other cleanup even if one fails
			}
		}
	}

	// Step 3: Remove old spigot jars if configured
	if buildConfig.DeleteSpigotJars {
		fmt.Printf("Removing old spigot jars from %s\n", buildConfig.BuildDirectory)
		pattern := filepath.Join(buildConfig.BuildDirectory, "spigot*.jar")
		oldJars, err := filepath.Glob(pattern)
		if err != nil {
			return fmt.Errorf("failed to glob for old jars: %w", err)
		}

		for _, jarFile := range oldJars {
			fmt.Printf("  Removing: %s\n", jarFile)
			if err := os.Remove(jarFile); err != nil {
				fmt.Printf("  Error: %s, %v\n", jarFile, err)
				// Continue with other cleanup even if one fails
			}
		}
	}

	// Step 4: Run BuildTools
	fmt.Println("Running BuildTools")

	// Save current directory and change to build directory
	originalDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}
	defer func() {
		if err := os.Chdir(originalDir); err != nil {
			fmt.Printf("Warning: failed to restore original directory: %v\n", err)
		}
	}()

	if err := os.Chdir(buildConfig.BuildDirectory); err != nil {
		return fmt.Errorf("failed to change to build directory: %w", err)
	}

	// Execute BuildTools
	if err := a.run("java", "-jar", "BuildTools.jar", "--rev", buildConfig.MinecraftVersion); err != nil {
		return fmt.Errorf("BuildTools execution failed: %w", err)
	}

	// Step 5: Copy new jar files to git repo
	pattern := filepath.Join(buildConfig.BuildDirectory, "spigot*.jar")
	newJars, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("failed to glob for new jars: %w", err)
	}

	if len(newJars) == 0 {
		return fmt.Errorf("no spigot jars found after build")
	}

	// Ensure destination directory exists
	destDir := filepath.Join(buildConfig.JarGitRepo, "jars")
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create jars directory: %w", err)
	}

	for _, jarFile := range newJars {
		destPath := filepath.Join(destDir, filepath.Base(jarFile))
		fmt.Printf("Copying %s to %s\n", jarFile, destPath)
		if err := copyFile(jarFile, destPath); err != nil {
			return fmt.Errorf("failed to copy jar file: %w", err)
		}
	}

	fmt.Println("BuildTools complete")
	return nil
}

// CreateNewWorld creates a new Minecraft world with the specified name, jargroup, and version
func (a *AuMc) CreateNewWorld(name, jargroup, version string) error {
	if err := ValidateWorldName(name); err != nil {
		return err
	}
	if jargroup == "" {
		return fmt.Errorf("a jargroup is required")
	}
	if version == "" {
		return fmt.Errorf("a Minecraft version is required")
	}
	if err := a.validateMSMPath(); err != nil {
		return err
	}

	// Load the template first so a bad path fails before a world is half created
	serverProps, err := mcprops.LoadProperties(a.config.WorldConfig.ServerPropertiesTemplate)
	if err != nil {
		return fmt.Errorf("failed to load server.properties template: %w", err)
	}

	msmServerPath := filepath.Join(a.config.MSMPath, "servers")
	timeStamp := time.Now().Format("Mon Jan 02 15:04:05 MST 2006")

	// Step 1: Create the world using MSM
	fmt.Printf("Creating world '%s'...\n", name)
	if err := a.run("sudo", "msm", "server", "create", name); err != nil {
		return fmt.Errorf("failed to create world: %w", err)
	}

	// Step 2: Set the jargroup for the world
	fmt.Printf("Setting jargroup '%s' for world '%s'...\n", jargroup, name)
	if err := a.run("sudo", "msm", name, "jar", jargroup); err != nil {
		return fmt.Errorf("failed to set jargroup: %w", err)
	}

	// Step 3: Create the eula.txt file
	fmt.Println("Creating eula.txt...")
	eulaPath := filepath.Join(msmServerPath, name, "eula.txt")
	eulaContent := fmt.Sprintf("#By changing the setting below to TRUE you are indicating your agreement to our EULA (https://account.mojang.com/documents/minecraft_eula).\n#%s\neula=true\n", timeStamp)
	if err := os.WriteFile(eulaPath, []byte(eulaContent), 0644); err != nil {
		return fmt.Errorf("failed to create eula.txt: %w", err)
	}

	// Step 4: Update server.properties template and copy to the server folder
	fmt.Println("Configuring server.properties...")
	serverProps.UpdateProperty("msm-version", fmt.Sprintf("minecraft/%s", version))
	serverProps.UpdateProperty("motd", fmt.Sprintf("Autism Up - %s", name))

	serverPropsPath := filepath.Join(msmServerPath, name, "server.properties")
	if err := serverProps.WriteProperties(serverPropsPath); err != nil {
		return fmt.Errorf("failed to write server.properties: %w", err)
	}

	// Step 5: Start the server
	fmt.Println("Starting server...")
	if err := a.run("sudo", "msm", name, "start"); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	// Step 6: Add operators. MSM exits with status 0 when a server fails to
	// start, but adding an operator to a stopped server is an error.
	var opErrs []error
	for _, operator := range a.config.OpUsernames {
		fmt.Printf("Adding operator '%s'...\n", operator)
		if err := a.run("sudo", "msm", name, "op", "add", operator); err != nil {
			opErrs = append(opErrs, fmt.Errorf("failed to add operator %s: %w", operator, err))
			// Continue with other operators even if one fails
		}
	}

	// Step 7: Stop the server
	fmt.Println("Stopping server...")
	if err := a.run("sudo", "msm", name, "stop", "now"); err != nil {
		return fmt.Errorf("failed to stop server: %w", err)
	}

	// Step 8: Configure world RAM settings
	fmt.Println("Configuring world RAM settings...")
	if err := a.run("sudo", "msm", name, "worlds", "ram", "world"); err != nil {
		fmt.Printf("Warning: failed to configure world RAM: %v\n", err)
		// Non-critical, continue
	}

	// Step 9: Set file ownership to minecraft user
	fmt.Println("Setting file ownership...")
	worldPath := filepath.Join(msmServerPath, name)
	if err := a.run("sudo", "chown", "-R", "minecraft", worldPath); err != nil {
		fmt.Printf("Warning: failed to chown: %v\n", err)
	}

	if err := a.run("sudo", "chgrp", "-R", "minecraft", worldPath); err != nil {
		fmt.Printf("Warning: failed to chgrp: %v\n", err)
	}

	if len(opErrs) > 0 {
		return fmt.Errorf("world %q was created, but the server may not have started: %w", name, errors.Join(opErrs...))
	}

	fmt.Printf("World named \"%s\" created\n", name)
	return nil
}

// DeleteWorld backs up a world, copies the backup to the home directory, and deletes it from MSM.
//
// MSM exits with status 0 even when a backup fails or the user declines the
// deletion prompt, so each step is confirmed on disk before the next one.
func (a *AuMc) DeleteWorld(name string) error {
	if err := ValidateWorldName(name); err != nil {
		return err
	}
	if err := a.validateMSMPath(); err != nil {
		return err
	}

	serverPath := filepath.Join(a.config.MSMPath, "servers", name)
	msmArchivePath := filepath.Join(a.config.MSMPath, "archives")
	backupPattern := filepath.Join(msmArchivePath, "backups", name, "*")

	if _, err := os.Stat(serverPath); err != nil {
		return fmt.Errorf("cannot find world %q: %w", name, err)
	}

	// Step 1: Backup the world before deletion
	existingBackups, err := filepath.Glob(backupPattern)
	if err != nil {
		return fmt.Errorf("failed to list existing backups: %w", err)
	}

	fmt.Printf("Backing up world '%s'...\n", name)
	if err := a.run("sudo", "msm", name, "backup"); err != nil {
		return fmt.Errorf("failed to backup world: %w", err)
	}

	// Step 2: Find the backup that was just made
	backups, err := filepath.Glob(backupPattern)
	if err != nil {
		return fmt.Errorf("failed to find backup files: %w", err)
	}
	newBackup, err := findNewBackup(existingBackups, backups)
	if err != nil {
		return fmt.Errorf("world %q was not deleted: %w", name, err)
	}

	// Step 3: Copy the backup to the home directory
	homedir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	// MSM names backups by time only, so another world's backup could match
	destPath := filepath.Join(homedir, filepath.Base(newBackup))
	if _, err := os.Lstat(destPath); !os.IsNotExist(err) {
		return fmt.Errorf("world %q was not deleted: cannot save its backup because %s may already exist", name, destPath)
	}

	fmt.Printf("Copying backup to %s...\n", destPath)
	if err := copyFile(newBackup, destPath); err != nil {
		return fmt.Errorf("failed to copy backup file: %w", err)
	}

	// Step 4: Delete the server. MSM asks the user to confirm.
	fmt.Printf("Deleting world '%s'...\n", name)
	if err := a.run("sudo", "msm", "server", "delete", name); err != nil {
		return fmt.Errorf("failed to delete server: %w", err)
	}
	if _, err := os.Stat(serverPath); !os.IsNotExist(err) {
		return fmt.Errorf("world %q was not deleted by MSM; its archives were kept and a backup was saved to %s", name, destPath)
	}

	// Step 5: Clean up MSM archives
	fmt.Println("Cleaning up MSM archives...")

	// Remove backups directory
	if err := a.run("sudo", "rm", "-rf", filepath.Join(msmArchivePath, "backups", name)); err != nil {
		fmt.Printf("Warning: failed to remove backups directory: %v\n", err)
	}

	// Remove logs directory
	if err := a.run("sudo", "rm", "-rf", filepath.Join(msmArchivePath, "logs", name)); err != nil {
		fmt.Printf("Warning: failed to remove logs directory: %v\n", err)
	}

	// Remove worlds directory
	if err := a.run("sudo", "rm", "-rf", filepath.Join(msmArchivePath, "worlds", name)); err != nil {
		fmt.Printf("Warning: failed to remove worlds directory: %v\n", err)
	}

	fmt.Printf("World '%s' deleted successfully. Backup saved to %s\n", name, destPath)
	return nil
}

// PublishNewJar commits the specified jar file to GitHub and creates a new jargroup in MSM
func (a *AuMc) PublishNewJar() error {
	buildConfig := &a.config.BuildConfig

	// Step 1: Build filename from Minecraft version
	filename := fmt.Sprintf("spigot-%s.jar", buildConfig.MinecraftVersion)
	jarPath := filepath.Join(buildConfig.JarGitRepo, "jars", filename)

	// Step 2: Check if jar file exists
	if !fileExists(jarPath) {
		return fmt.Errorf("the jar file is not in %s/jars. Did you build it?", buildConfig.JarGitRepo)
	}

	// Step 3: Commit and push to GitHub
	fmt.Println("Committing new jar to GitHub...")

	// Save current directory and change to git repo directory
	originalDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}
	defer func() {
		if err := os.Chdir(originalDir); err != nil {
			fmt.Printf("Warning: failed to restore original directory: %v\n", err)
		}
	}()

	if err := os.Chdir(buildConfig.JarGitRepo); err != nil {
		return fmt.Errorf("failed to change to git repo directory: %w", err)
	}

	// Git add
	if err := a.run("git", "add", "-A"); err != nil {
		return fmt.Errorf("git add failed: %w", err)
	}

	// Git commit
	if err := a.run("git", "commit", "-m", "New Minecraft jar added via script"); err != nil {
		// Check if there's nothing to commit
		fmt.Printf("Warning: git commit failed (possibly nothing to commit): %v\n", err)
	}

	// Git push
	if err := a.run("git", "push", "origin", "master"); err != nil {
		return fmt.Errorf("git push failed: %w", err)
	}

	fmt.Println("New jar committed to GitHub")

	// Step 4: Create jargroup name and URL
	// Convert "spigot-1.20.1.jar" -> "1_20_1"
	// Remove "spigot-" prefix, remove ".jar" suffix, replace "." and "-" with "_"
	jargroupName := buildConfig.MinecraftVersion
	jargroupName = filepath.Base(jargroupName) // Remove any path components
	jargroupName = replaceAll(jargroupName, ".", "_")
	jargroupName = replaceAll(jargroupName, "-", "_")

	jargroupURL := fmt.Sprintf("https://github.com/thehatchcloud/minecraft_jars/raw/master/jars/%s", filename)

	// Step 5: Create MSM jargroup
	fmt.Println("Adding the new jargroup...")
	if err := a.run("sudo", "msm", "jargroup", "create", jargroupName, jargroupURL); err != nil {
		return fmt.Errorf("failed to create jargroup: %w", err)
	}

	// Step 6: Download the latest jar
	if err := a.run("sudo", "msm", "jargroup", "getlatest", jargroupName); err != nil {
		return fmt.Errorf("failed to get latest jargroup: %w", err)
	}

	fmt.Println("Adding the latest jar is complete!")
	fmt.Printf("New jargroup name is %s\n", jargroupName)

	return nil
}

// findNewBackup returns the non-empty file that is in after but not in before
func findNewBackup(before, after []string) (string, error) {
	for _, file := range after {
		if slices.Contains(before, file) {
			continue
		}
		info, err := os.Stat(file)
		if err != nil {
			return "", fmt.Errorf("failed to read new backup: %w", err)
		}
		if info.Mode().IsRegular() && info.Size() > 0 {
			return file, nil
		}
	}
	return "", fmt.Errorf("MSM did not create a new backup")
}
