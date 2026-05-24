// internal/infra/broker/config.go
package broker

import (
	"time"
)

type Config struct {
	Conn  ConnConfig  `koanf:"conn" validate:"required"`
	Micro MicroConfig `koanf:"micro" validate:"required"`
}

type ConnConfig struct {
	URL           string        `koanf:"url" validate:"required,url"`
	ReconnectWait time.Duration `koanf:"reconnect_wait" validate:"required,gt=0"`
	MaxReconnects int           `koanf:"max_reconnects" validate:"min=0"`
}

type MicroConfig struct {
	Name        string `koanf:"name" validate:"required"`
	Version     string `koanf:"version" validate:"required,semver"`
	QueueGroup  string `koanf:"queue_group" validate:"required"`
	Description string `koanf:"description"`
}

var defaultCfg = Config{
	Conn: ConnConfig{
		ReconnectWait: 2 * time.Second,
		MaxReconnects: 5,
	},
	Micro: MicroConfig{
		Version: "0.1.0",
	},
}
