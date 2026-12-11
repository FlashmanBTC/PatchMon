package commands

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"patchmon-agent/internal/config"
)

func setRebootFlag(t *testing.T, enabled bool) {
	t.Helper()
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yml")
	yaml := "patchmon_server: https://patchmon.example.com\nintegrations:\n  reboot-enabled: false\n"
	if enabled {
		yaml = "patchmon_server: https://patchmon.example.com\nintegrations:\n  reboot-enabled: true\n"
	}
	if err := os.WriteFile(cfgPath, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	prev := cfgManager
	m := config.New()
	m.SetConfigFile(cfgPath)
	if err := m.LoadConfig(); err != nil {
		t.Fatal(err)
	}
	cfgManager = m
	t.Cleanup(func() { cfgManager = prev })
}

type rebootReport struct{ status, message string }

// reports collects what the agent would send to the server; set by stubRebootRunner.
var reports []rebootReport

func stubRebootRunner(t *testing.T, err error) *int {
	t.Helper()
	calls := 0
	reports = nil
	prev := rebootRunner
	prevReporter := rebootReporter
	rebootRunner = func() error {
		calls++
		reports = append(reports, rebootReport{"runner", ""})
		return err
	}
	rebootReporter = func(status, message string) {
		reports = append(reports, rebootReport{status, message})
	}
	t.Cleanup(func() {
		rebootRunner = prev
		rebootReporter = prevReporter
		patchUpdateMu.Lock()
		activePatchRuns, agentUpdateDeferred, agentUpdating = 0, false, false
		patchUpdateMu.Unlock()
	})
	return &calls
}

func TestRebootRefusedWhenFlagOff(t *testing.T) {
	setRebootFlag(t, false)
	calls := stubRebootRunner(t, nil)
	err := handleReboot()
	if err == nil || !strings.Contains(err.Error(), "reboot-enabled") || !strings.Contains(err.Error(), "config.yml") {
		t.Fatalf("want error naming reboot-enabled and config.yml, got %v", err)
	}
	if *calls != 0 {
		t.Fatalf("runner called %d times with flag off", *calls)
	}
}

func TestRebootRefusedDuringPatchRun(t *testing.T) {
	setRebootFlag(t, true)
	calls := stubRebootRunner(t, nil)
	end, ok := beginPatchRun()
	if !ok {
		t.Fatal("beginPatchRun refused")
	}
	defer end()
	err := handleReboot()
	if err == nil || !strings.Contains(err.Error(), "patch run in progress") {
		t.Fatalf("want patch run error, got %v", err)
	}
	if *calls != 0 {
		t.Fatalf("runner called %d times during patch run", *calls)
	}
}

func TestRebootRefusedDuringAgentUpdate(t *testing.T) {
	setRebootFlag(t, true)
	calls := stubRebootRunner(t, nil)
	patchUpdateMu.Lock()
	agentUpdating = true
	patchUpdateMu.Unlock()
	if err := handleReboot(); err == nil {
		t.Fatal("want error during agent update")
	}
	if *calls != 0 {
		t.Fatalf("runner called %d times during agent update", *calls)
	}
}

func TestRebootRunsWhenAllowed(t *testing.T) {
	setRebootFlag(t, true)
	calls := stubRebootRunner(t, nil)
	if err := handleReboot(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if *calls != 1 {
		t.Fatalf("runner calls = %d, want 1", *calls)
	}
}

func TestRebootPropagatesRunnerError(t *testing.T) {
	setRebootFlag(t, true)
	want := errors.New("boom")
	stubRebootRunner(t, want)
	if err := handleReboot(); !errors.Is(err, want) {
		t.Fatalf("want %v, got %v", want, err)
	}
}

func TestRebootCommandsPerOS(t *testing.T) {
	linux, err := rebootCommands("linux")
	if err != nil {
		t.Fatal(err)
	}
	wantLinux := [][]string{{"systemctl", "reboot"}, {"shutdown", "-r", "now"}}
	if !reflect.DeepEqual(linux, wantLinux) {
		t.Fatalf("linux = %v, want %v", linux, wantLinux)
	}
	bsd, err := rebootCommands("freebsd")
	if err != nil || !reflect.DeepEqual(bsd, [][]string{{"shutdown", "-r", "now"}}) {
		t.Fatalf("freebsd = %v err=%v", bsd, err)
	}
	win, err := rebootCommands("windows")
	if err != nil || !reflect.DeepEqual(win, [][]string{{"shutdown.exe", "/r", "/t", "0"}}) {
		t.Fatalf("windows = %v err=%v", win, err)
	}
	if _, err := rebootCommands("darwin"); err == nil {
		t.Fatal("darwin must be refused")
	}
}

func TestRebootReportsRefusedWhenFlagOff(t *testing.T) {
	setRebootFlag(t, false)
	stubRebootRunner(t, nil)
	_ = handleReboot()
	if len(reports) != 1 || reports[0].status != "refused" || !strings.Contains(reports[0].message, "reboot-enabled") {
		t.Fatalf("reports = %+v, want one refused mentioning reboot-enabled", reports)
	}
}

func TestRebootReportsRefusedDuringPatchRun(t *testing.T) {
	setRebootFlag(t, true)
	stubRebootRunner(t, nil)
	end, _ := beginPatchRun()
	defer end()
	_ = handleReboot()
	if len(reports) != 1 || reports[0].status != "refused" || !strings.Contains(reports[0].message, "patch run in progress") {
		t.Fatalf("reports = %+v, want one refused for patch run", reports)
	}
}

func TestRebootReportsAcceptedBeforeRunner(t *testing.T) {
	setRebootFlag(t, true)
	stubRebootRunner(t, nil)
	if err := handleReboot(); err != nil {
		t.Fatal(err)
	}
	if len(reports) != 2 || reports[0].status != "accepted" || reports[1].status != "runner" {
		t.Fatalf("reports = %+v, want accepted then runner", reports)
	}
}

func TestRebootReportsRefusedWhenRunnerFails(t *testing.T) {
	setRebootFlag(t, true)
	stubRebootRunner(t, errors.New("boom"))
	_ = handleReboot()
	last := reports[len(reports)-1]
	if last.status != "refused" || !strings.Contains(last.message, "boom") {
		t.Fatalf("reports = %+v, want final refused with boom", reports)
	}
}
