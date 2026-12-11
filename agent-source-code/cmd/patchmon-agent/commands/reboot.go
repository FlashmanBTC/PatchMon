package commands

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"time"

	"patchmon-agent/internal/client"
	"patchmon-agent/pkg/models"
)

// rebootRunner performs the actual reboot. Replaced in tests.
var rebootRunner = runSystemReboot

// rebootReporter tells the server the outcome ("accepted" or "refused"). Replaced in tests.
var rebootReporter = reportRebootStatus

// handleReboot reboots the host on server request. It refuses unless the operator
// opted in locally; the server can never set this flag.
func handleReboot() error {
	if err := checkRebootAllowed(); err != nil {
		rebootReporter("refused", err.Error())
		return err
	}

	// Only trace of the request on the host itself.
	logger.Warn("Reboot requested by server, rebooting host")
	// Sent before the reboot: the process will not outlive the command.
	rebootReporter("accepted", "Reboot started")
	if err := rebootRunner(); err != nil {
		rebootReporter("refused", err.Error())
		return err
	}
	return nil
}

func checkRebootAllowed() error {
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
	return nil
}

// reportRebootStatus sends the outcome to the server. Errors are only logged, so a
// server outage never blocks the reboot.
func reportRebootStatus(status, message string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := client.New(cfgManager, logger).SendIntegrationSetupStatus(ctx, &models.IntegrationSetupStatus{
		Integration: "reboot",
		Enabled:     cfgManager.IsIntegrationEnabled("reboot-enabled"),
		Status:      status,
		Message:     message,
	})
	if err != nil {
		logger.WithError(err).Warn("Could not report reboot status to server")
	}
}

// rebootCommands returns the commands to try, in order, for the given OS.
func rebootCommands(goos string) ([][]string, error) {
	switch goos {
	case "linux":
		return [][]string{{"systemctl", "reboot"}, {"shutdown", "-r", "now"}}, nil
	case "freebsd":
		return [][]string{{"shutdown", "-r", "now"}}, nil
	case "windows":
		return [][]string{{"shutdown.exe", "/r", "/t", "0"}}, nil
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
