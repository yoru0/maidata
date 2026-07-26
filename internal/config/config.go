package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

const (
	DefaultChartsDir = "../charts"
	DefaultMinLevel  = "14"
)

const (
	EnvChartsDir      = "MAIDATA_CHART_DIR"
	EnvDriveAPIKey   = "GDRIVE_API_KEY"
	EnvDriveFolderID = "GDRIVE_FOLDER_ID"
)

type Config struct {
	ChartsDir     string
	MinLevel      string
	DriveAPIKey   string
	DriveFolderID string
}

// Load returns Config from the given args and environment variables.
func Load(args []string) (*Config, error) {
	_ = godotenv.Load()

	fs := flag.NewFlagSet("maidata", flag.ContinueOnError)
	chartsDir := fs.String("charts", envOrDefault(EnvChartsDir, DefaultChartsDir), "path to the charts library")
	minLevel := fs.String("min-level", DefaultMinLevel, "default minimum level for filter")
	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("parse flags: %w", err)
	}

	abs, err := filepath.Abs(*chartsDir)
	if err != nil {
		return nil, fmt.Errorf("resolve charts dir %q: %w", *chartsDir, err)
	}

	return &Config{
		ChartsDir:     abs,
		MinLevel:      *minLevel,
		DriveAPIKey:   os.Getenv(EnvDriveAPIKey),
		DriveFolderID: os.Getenv(EnvDriveFolderID),
	}, nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
