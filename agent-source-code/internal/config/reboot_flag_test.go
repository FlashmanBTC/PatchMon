package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func loadRebootTestConfig(t *testing.T, yaml string) *Manager {
	t.Helper()
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yml")
	if err := os.WriteFile(cfgPath, []byte(yaml), 0o600); err != nil {
		t.Fatalf("writing test config: %v", err)
	}
	m := New()
	m.SetConfigFile(cfgPath)
	if err := m.LoadConfig(); err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	return m
}

func TestRebootFlagListedAsIntegration(t *testing.T) {
	if !slices.Contains(AvailableIntegrations, "reboot-enabled") {
		t.Fatal("reboot-enabled missing from AvailableIntegrations")
	}
}

func TestRebootFlagDefaultsOff(t *testing.T) {
	m := loadRebootTestConfig(t, "patchmon_server: https://patchmon.example.com\nintegrations:\n  docker: true\n")
	if m.IsIntegrationEnabled("reboot-enabled") {
		t.Fatal("reboot-enabled must default to false")
	}
}

func TestRebootFlagMissingIntegrationsSection(t *testing.T) {
	m := loadRebootTestConfig(t, "patchmon_server: https://patchmon.example.com\n")
	if m.IsIntegrationEnabled("reboot-enabled") {
		t.Fatal("reboot-enabled must be false without integrations section")
	}
}

func TestRebootFlagReadsTrue(t *testing.T) {
	m := loadRebootTestConfig(t, "patchmon_server: https://patchmon.example.com\nintegrations:\n  reboot-enabled: true\n")
	if !m.IsIntegrationEnabled("reboot-enabled") {
		t.Fatal("reboot-enabled: true must read as enabled")
	}
}
