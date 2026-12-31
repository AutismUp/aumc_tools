# Python to Go Migration Plan

## Branch
Working branch: `python-to-go`

## Recent Updates
**December 31, 2026**: Phase 5, Steps 5.2 and 5.3 - Releases and Documentation
- Pushing a `v*` tag publishes a GitHub release with binaries and checksums; `aumc --version` shows the version
- README covers installing, using and building the Go version, and moving from Python
- Removed the committed macOS binary and unused stub code
- Still to do: Step 5.1, the first release, and removing the Python version

**December 31, 2026**: Completed Phase 4, Steps 4.1 and 4.2 - Startup and Config Commands
- Missing settings, or a missing config file, fall back to built-in defaults (issue #5)
- `aumc init` no longer overwrites existing files
- Invalid config files are reported with the reason, and unknown settings give a warning
- `check-config` shows the settings in effect and lists those that still need a value

**December 31, 2026**: Docker test now creates and deletes a world with a real Minecraft server
- `docker-test.sh` uses Docker Compose v2, and `AUMC_PORT` changes the host port
- `aumc` is built as a static binary, so it runs on older Linux systems

**December 31, 2026**: Completed Phase 4, Step 4.3 - Jar Commands (real BuildTools run still to do)
- `build-new-jar` and `publish-new-jar` now call the business logic
- `publish-new-jar --filename` chooses the jar and names the jargroup after it; the default is the configured version
- Publishing commits only that jar, stops if the commit fails, and can be repeated for the same version
- MSM exits 0 when a download fails, so the downloaded jar is compared with the published one
- Build cleanup refuses settings that would delete anything outside the build directory

**December 30, 2026**: Completed Phase 4, Step 4.4 - World Commands (Vagrant test still to do)
- `create-new-world` and `delete-world` now call the business logic and exit non-zero on failure
- Fixed `DeleteWorld()`: MSM exits 0 when a backup fails or its deletion prompt is declined, so each step is now confirmed on disk before archives are removed
- World names are validated with MSM's own rules before any command runs
- External commands go through a replaceable runner, so tests need no MSM, git or sudo
- `--from_config` (the Python spelling) is accepted as well as `--from-config`

**December 30, 2025 3**: Completed Phase 3, Step 3.5 - Jar Publishing
- Implemented `PublishNewJar()` method in `internal/minecraft/aumc.go`
- Method checks jar file exists, commits to GitHub, creates MSM jargroup
- Added `replaceAll()` helper function to `internal/minecraft/utils.go`
- All tests passing, 0 linter issues

**December 30, 2025 2**: Completed Phase 3, Step 3.4 - World Management (Delete)
- Implemented `DeleteWorld(name)` method in `internal/minecraft/aumc.go`
- Method backs up world via MSM, finds latest backup, copies to home directory
- Deletes server via MSM and cleans up archive directories (backups, logs, worlds)
- All tests passing, 0 linter issues

**December 30, 2025**: Completed Phase 3, Step 3.3 - World Management (Create)
- Implemented `CreateNewWorld(name, jargroup, version)` method in `internal/minecraft/aumc.go`
- Method creates worlds via MSM, generates eula.txt, configures server.properties
- Starts server, adds operators, stops server, sets file ownership
- Fixed linter issues across codebase (errcheck, staticcheck)
- Updated golangci-lint to v2.7.2 and simplified config for v2 format
- All tests passing, 0 linter issues

**December 1, 2025**: Merged `origin/main` into `python-to-go` branch
- Resolved merge conflicts in `go.mod`, `go.sum`, and `internal/config/config.go`
- Kept newer dependency versions (Go 1.25.4, Cobra v1.10.1, Viper v1.21.0)
- Added `SaveDefaultFiles()` function for CLI compatibility
- Fixed `cmd/aumc/main.go` to properly call root command
- All tests passing, binary builds and runs successfully

## Migration Strategy
Bottom-up conversion with incremental testing. Each phase should be completed and tested before moving to the next.

---

## Phase 1: Project Setup & Foundation

### Step 1.1: Initialize Go Module ✅
- [x] Create `go.mod` with module name `github.com/AutismUp/aumc_tools`
- [x] Create directory structure:
  ```
  cmd/aumc/          # CLI entry point
  internal/
    config/          # Configuration management (Viper)
    minecraft/       # Core business logic
    mcprops/         # server.properties parser
  ```
- [x] Add dependencies: `cobra`, `viper`

### Step 1.2: Setup Build Tooling ✅
- [x] Create `Makefile` with targets: `build`, `build-all` (cross-platform), `clean`
- [x] Add `.gitignore` entries for Go (`bin/`, `*.exe`, etc.)
- [x] Test: `go mod init` and `go mod tidy` work

---

## Phase 2: Core Infrastructure

### Step 2.1: Configuration Management (Viper) ✅
- [x] Port `config_templates.py` default templates as Go constants
- [x] Create Go structs for config.json structure:
  - `Config` (root)
  - `BuildConfig`
  - `WorldConfig`
- [x] Implement config loading with Viper (env var `AU_CONFIG_FILE`)
- [x] Implement config initialization prompt (create default files)
- [x] Test: Load sample config.json, verify struct marshaling

### Step 2.2: MCConfig Parser (server.properties) ✅
- [x] Port `MCConfig` class to Go struct/methods
- [x] Implement `LoadProperties(filepath)` - parse key=value format, skip comments
- [x] Implement `UpdateProperty(key, value)`
- [x] Implement `WriteProperties(filepath)` - write with timestamp header
- [x] Test: Read/modify/write server.properties file

### Step 2.3: Error Types ✅
- [x] Define custom error types as Go errors
- [x] Create error constructors/helpers
- [x] Test: Error creation and formatting

---

## Phase 3: Business Logic Layer

### Step 3.1: Core AuMc Struct ✅
- [x] Create `AuMc` struct with config field
- [x] Implement `NewAuMc(configPath)` constructor
- [x] Test: Initialize with valid config

### Step 3.2: Build New Jar ✅
- [x] Port `build_new_jar()` method
- [x] Handle directory cleanup (temp folders, temp files, old jars)
- [x] Execute Java subprocess for BuildTools
- [x] Copy jar files to git repo
- [x] Test: Dry run without actual BuildTools execution

### Step 3.3: World Management - Create ✅
- [x] Port `create_new_world(name, jargroup, version)` method
- [x] Execute MSM commands via subprocess
- [x] Generate eula.txt file
- [x] Update server.properties via MCConfig
- [x] Handle operator additions
- [x] Set file ownership (chown/chgrp)
- [x] Test: Create test world in Docker environment

### Step 3.4: World Management - Delete ✅
- [x] Port `delete_world(name)` method
- [x] Backup world before deletion
- [x] Copy latest backup to home directory
- [x] Clean up MSM archives
- [x] Test: Delete test world in Docker environment

### Step 3.5: Jar Publishing ✅
- [x] Port `publish_new_jar()` method
- [x] Git operations (add, commit, push)
- [x] MSM jargroup creation
- [x] Test: Mock git operations

### Step 3.6: World Restoration (Optional)
- [ ] Port `restore_world(world_name, restore_to_date)` method
- [ ] Note: Not currently exposed in CLI
- [ ] Test: Manual testing if time permits

---

## Phase 4: CLI Layer (Cobra)

### Step 4.1: Root Command & Bootstrap ✅
- [x] Initialize Cobra app in `cmd/aumc/main.go`
- [x] Implement root command with config file detection
- [x] Implement config initialization prompt (in `aumc init`; other commands use the defaults)
- [x] Generate default config.json and server.properties.template
- [x] Test: Run binary without config, verify defaults

### Step 4.2: Config Commands ✅
- [x] Implement `aumc check-config` - print current configuration
- [x] Implement `aumc reload-config` - reload from file
- [x] Test: Verify config display and reload

### Step 4.3: Jar Commands ✅
- [x] Implement `aumc build-new-jar` - build Spigot jar
- [x] Implement `aumc publish-new-jar --filename <name>` - publish to GitHub
- [x] Test: Build command execution with mocked BuildTools
- [ ] Test: Build with the real BuildTools

### Step 4.4: World Commands ✅
- [x] Implement `aumc create-new-world --name <name> --jargroup <group> --version <ver>`
- [x] Implement `aumc create-new-world --from-config` - batch create
- [x] Implement `aumc delete-world --name <name>`
- [x] Implement `aumc delete-world --from-config` - batch delete
- [ ] Test: Full world lifecycle in Vagrant VM

---

## Phase 5: Testing & Distribution

### Step 5.1: Integration Testing
- [ ] Test all commands against Vagrant VM
- [x] Verify parity with Python version behavior (same commands and files, with MSM and BuildTools faked)
- [ ] Test cross-platform builds (Linux, macOS at minimum)

### Step 5.2: Build & Release ✅
- [x] Create release builds for: Linux (amd64), macOS (amd64, arm64), Windows (amd64)
- [x] Document build process in README
- [x] Create installation instructions for binary distribution
- [ ] Publish the first release

### Step 5.3: Documentation ✅
- [x] Update README.md with Go installation instructions
- [x] Update `.github/copilot-instructions.md` with Go build/test commands
- [x] Add migration notes
- [ ] Decide when to remove the Python version
- [x] Document binary usage vs pip install

---

## Key Dependencies
- `github.com/spf13/cobra` - CLI framework
- `github.com/spf13/viper` - Configuration management
- Standard library: `os/exec`, `encoding/json`, `path/filepath`, `os`, `io`

## Testing Approach
- Unit tests for config parsing, property file handling
- Integration tests via Vagrant VM for MSM operations
- Manual smoke tests for each command before phase completion
- Keep Python version available for comparison testing

## Success Criteria
- Single binary runs on Linux, macOS, Windows
- All existing CLI commands work identically
- No external dependencies (Python, pip) required
- Binary size < 20MB
