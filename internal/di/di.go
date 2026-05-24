package di

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/whicu/ai-canvas-helper/internal/config"
	"github.com/whicu/ai-canvas-helper/internal/infra/broker"
	"github.com/whicu/ai-canvas-helper/pkg/logger"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

const (
	defaultStartTimeout = 20 * time.Second
	defaultStopTimeout  = 10 * time.Second
	defaultConfigPath   = "./config/config.yaml"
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

func buildApp(module fx.Option) fx.Option {
	return fx.Options(
		fx.StartTimeout(defaultStartTimeout),
		fx.StopTimeout(defaultStopTimeout),

		fx.Module("context", fx.Provide(globalContext)),

		config.Module(defaultConfigPath),

		logger.NewLoggerModule("logger"),

		fx.WithLogger(func(logger *slog.Logger) fxevent.Logger {
			log := &fxevent.ConsoleLogger{W: os.Stdout}
			return log
		}),

		broker.NewConfig(),

		module,
	)
}

func App() fx.Option {
	return buildApp(
		fx.Invoke(
			func(ctx context.Context, log *slog.Logger, bcfg broker.Config, lcfg logger.Config) {
				log.Log(ctx, 1, "Test", slog.Int("v", 42))
				log.Info("Hello Project!", slog.Bool("b", true))
				log.Info("Broker Config", slog.Any("cfg", bcfg))
				log.Info("Logger Config", slog.Any("cfg", lcfg))
			},
		),
	)
}
