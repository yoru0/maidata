package config

import (
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv(EnvChartsDir, "")
	t.Setenv(EnvDriveAPIKey, "")
	t.Setenv(EnvDriveFolderID, "")

	cfg, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.Abs("charts")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ChartsDir != want {
		t.Errorf("ChartsDir = %q, want %q", cfg.ChartsDir, want)
	}
	if cfg.MinLevel != DefaultMinLevel {
		t.Errorf("MinLevel = %q, want %q", cfg.MinLevel, DefaultMinLevel)
	}
}

func TestLoadEnvOverridesDefault(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(EnvChartsDir, dir)
	t.Setenv(EnvDriveAPIKey, "env-key")
	t.Setenv(EnvDriveFolderID, "env-folder")

	cfg, err := Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ChartsDir != dir {
		t.Errorf("ChartsDir = %q, want %q", cfg.ChartsDir, dir)
	}
	if cfg.DriveAPIKey != "env-key" || cfg.DriveFolderID != "env-folder" {
		t.Errorf("drive settings not read from env: %+v", cfg)
	}
}

func TestLoadFlagOverridesEnv(t *testing.T) {
	t.Setenv(EnvChartsDir, t.TempDir())
	flagDir := t.TempDir()

	cfg, err := Load([]string{"-charts", flagDir, "-min-level", "13+"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ChartsDir != flagDir {
		t.Errorf("ChartsDir = %q, want flag value %q", cfg.ChartsDir, flagDir)
	}
	if cfg.MinLevel != "13+" {
		t.Errorf("MinLevel = %q, want 13+", cfg.MinLevel)
	}
}

func TestLoadBadFlag(t *testing.T) {
	if _, err := Load([]string{"-unknown-flag"}); err == nil {
		t.Error("unknown flag should fail")
	}
}
