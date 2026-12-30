package minecraft

import (
	"os"
	"os/exec"
)

// runFunc executes an external command and waits for it to finish.
// Tests replace it to avoid calling the real msm, git, java and sudo.
type runFunc func(name string, args ...string) error

// runCommand runs a command attached to the terminal. Stdin is connected
// because some MSM commands, such as "server delete", ask for confirmation.
func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
