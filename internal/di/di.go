package di

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/whicu/ai-canvas-helper/internal/config"
	"github.com/whicu/ai-canvas-helper/pkg/logger"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

const (
	defaultStartTimeout = 20 * time.Second
	defaultStopTimeout  = 10 * time.Second
)

func globalContext(lc fx.Lifecycle) context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			cancel()
			return nil
		},
	})
	return ctx
}

func buildApp[cfg any](module fx.Option) fx.Option {
	return fx.Options(
		fx.StartTimeout(defaultStartTimeout),
		fx.StopTimeout(defaultStopTimeout),

		config.NewConfigModule[cfg]("config"),

		fx.Module("context", fx.Provide(globalContext)),

		config.NewSubConfig[cfg, logger.Config](),
		fx.Invoke(func(cfg logger.Config, log *slog.Logger) {
			log.Info("", slog.Any("value", cfg))
			log.Info("logger.Config")
		}),
		logger.NewLoggerModule("logger"),
		fx.WithLogger(func(logger *slog.Logger) fxevent.Logger {
			log := &fxevent.ConsoleLogger{W: os.Stdout}
			return log
		}),

		module,
	)
}

func App() fx.Option {
	return buildApp[config.Config](
		fx.Invoke(
			func(ctx context.Context, log *slog.Logger) {
				log.Log(ctx, 1, "Test", slog.Int("v", 42))
				log.Info("Hello Project!", slog.Bool("b", true))

			},
		),
	)
}
