package logger

import (
	"context"
	"log/slog"

	"go.uber.org/fx"
)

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

func NewLoggerModule(moduleName string) fx.Option {
	return fx.Module(
		moduleName,
		NewLogger(),
	)
}

func NewLogger() fx.Option {
	return fx.Provide(GetLogger)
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
