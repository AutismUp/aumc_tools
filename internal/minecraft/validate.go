package minecraft

import (
	"fmt"
	"path/filepath"
	"regexp"
)

// These mirror is_valid_name in MSM's init script. The name is also used to
// build paths that are passed to "rm -rf", so it must never be empty or
// contain path separators.
var (
	validWorldName    = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	reservedWorldName = regexp.MustCompile(`^(start|stop|restart|version|server|jargroup|all|config|update|help|--.*)$`)
)

// ValidateWorldName checks that name is one MSM accepts as a server name
func ValidateWorldName(name string) error {
	if name == "" {
		return fmt.Errorf("world name is empty")
	}
	if !validWorldName.MatchString(name) {
		return fmt.Errorf("invalid world name %q: only letters, numbers, dashes and underscores are allowed", name)
	}
	if reservedWorldName.MatchString(name) {
		return fmt.Errorf("invalid world name %q: it is reserved by MSM", name)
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
