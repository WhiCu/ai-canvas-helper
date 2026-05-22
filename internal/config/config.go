package config

import "github.com/whicu/ai-canvas-helper/pkg/logger"

type Config struct {
	// Add common configuration fields here if needed

	// Logger configuration
	Logger logger.Config `yaml:"logger"`
}
