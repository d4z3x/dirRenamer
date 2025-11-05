package main

import (
	"fmt"
	"os"
	"strings"
)

// Config holds the application configuration
type Config struct {
	DryRun          bool
	Verbose         bool
	SkipConfirm     bool
	IgnorePrefixes  []string
	TargetDirectory string
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		DryRun:          true,
		Verbose:         false,
		SkipConfirm:     false,
		IgnorePrefixes:  []string{".", "!"},
		TargetDirectory: ".",
	}
}

// ValidateConfig validates the configuration
func (c *Config) ValidateConfig() error {
	// Check if target directory exists
	if _, err := os.Stat(c.TargetDirectory); os.IsNotExist(err) {
		return fmt.Errorf("target directory does not exist: %s", c.TargetDirectory)
	}

	return nil
}

// ShouldIgnore checks if a directory should be ignored based on prefixes
func (c *Config) ShouldIgnore(name string) bool {
	for _, prefix := range c.IgnorePrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}
