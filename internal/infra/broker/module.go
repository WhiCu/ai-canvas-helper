package broker

import (
	"github.com/knadh/koanf/v2"
	"github.com/whicu/ai-canvas-helper/internal/config"
	"go.uber.org/fx"
)

func NewConfig() fx.Option {
	return fx.Options(
		fx.Provide(func(k *koanf.Koanf) (Config, error) {
			return config.GetConfig[Config](k, "broker", &defaultCfg)
		}),
		fx.Provide(func(cfg Config) (ConnConfig, MicroConfig) {
			return cfg.Conn, cfg.Micro
		}),
	)
}

func Module() fx.Option {
	return fx.Module(
		"broker",
		NewConfig(),
		fx.Provide(NewNatsConnection),
		fx.Provide(NewMicroService),
	)
}
