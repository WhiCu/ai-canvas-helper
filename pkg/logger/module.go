package logger

import (
	"context"
	"log/slog"

	"github.com/knadh/koanf/v2"
	"github.com/whicu/ai-canvas-helper/internal/config"
	"go.uber.org/fx"
)

func NewConfig() fx.Option {
	return fx.Provide(func(k *koanf.Koanf) (Config, error) {
		return config.GetConfig[Config](k, "logger", &DefaultLogConfig)
	})
}

func GetLogger(cfg Config, lc fx.Lifecycle) (*slog.Logger, error) {
	log, closer, err := Logger(cfg)
	if err != nil {
		return nil, wrapLoggerError(err)
	}
	lc.Append(fx.Hook{
		OnStop: func(context.Context) error {
			return closer.Close()
		},
	})
	return log, nil
}

func NewLogger() fx.Option {
	return fx.Provide(GetLogger)
}

func NewLoggerModule(moduleName string) fx.Option {
	return fx.Module(
		moduleName,
		NewConfig(),
		NewLogger(),
	)
}

func NewSubLoggerModule(moduleName, group string) fx.Option {
	return fx.Module(moduleName, NewSubLogger(group))
}

func NewSubLogger(group string) fx.Option {
	return fx.Decorate(
		func(logger *slog.Logger) *slog.Logger {
			return GetSubLogger(logger, group)
		},
	)
}
