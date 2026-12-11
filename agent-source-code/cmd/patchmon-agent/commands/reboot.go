package commands

import (
	"errors"
	"fmt"
	"os/exec"
	"runtime"
)

// rebootRunner performs the actual reboot. Replaced in tests.
var rebootRunner = runSystemReboot

// handleReboot reboots the host on server request. It refuses unless the operator
// opted in locally; the server can never set this flag.
func handleReboot() error {
	if !cfgManager.IsIntegrationEnabled("reboot-enabled") {
		return fmt.Errorf("reboot is not enabled: set integrations.reboot-enabled: true in %s and restart the agent", cfgManager.GetConfigFile())
	}

	patchUpdateMu.Lock()
	busy := activePatchRuns > 0
	updating := agentUpdating
	patchUpdateMu.Unlock()
	if busy {
		return errors.New("reboot refused: patch run in progress")
	}
	if updating {
		return errors.New("reboot refused: agent update in progress")
	}

	// Only trace of the request on the host itself.
	logger.Warn("Reboot requested by server, rebooting host")
	return rebootRunner()
}

// rebootCommands returns the commands to try, in order, for the given OS.
func rebootCommands(goos string) ([][]string, error) {
	switch goos {
	case "linux":
		return [][]string{{"systemctl", "reboot"}, {"shutdown", "-r", "now"}}, nil
	case "freebsd":
		return [][]string{{"shutdown", "-r", "now"}}, nil
	default:
		return nil, fmt.Errorf("reboot is not supported on %s", goos)
	}
}

func runSystemReboot() error {
	cmds, err := rebootCommands(runtime.GOOS)
	if err != nil {
		return err
	}
	var lastErr error
	for _, c := range cmds {
		if lastErr = exec.Command(c[0], c[1:]...).Run(); lastErr == nil {
			return nil
		}
	}
	return fmt.Errorf("reboot command failed: %w", lastErr)
}
