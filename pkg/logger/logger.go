package logger

import (
	"io"
	"log/slog"
	"strings"

	"github.com/phuslu/log"
)

func GetSubLogger(logger *slog.Logger, group string) *slog.Logger {
	return logger.WithGroup(group)
}
func Logger(cfg Config) (*slog.Logger, io.Closer, error) {
	level, err := levelWrapper(cfg.Level)
	if err != nil {
		return nil, nil, err
	}
	log := log.Logger{
		Level:  level,
		Caller: cfg.Caller,
		Writer: LogWriter(cfg.FileConfig),
	}
	return log.Slog(), log.Writer.(io.Closer), nil
}

func LogWriter(cfg FileConfig) log.Writer {
	return &log.MultiEntryWriter{
		&log.ConsoleWriter{
			ColorOutput:    true,
			QuoteString:    true,
			EndWithMessage: true,
		},
		&log.AsyncWriter{
			ChannelSize:   cfg.ChannelSize,
			DiscardOnFull: cfg.Discard,
			Writer: &log.FileWriter{
				Filename:     cfg.Name,
				EnsureFolder: true,

				MaxSize:    cfg.Size,
				FileMode:   0600,
				MaxBackups: cfg.Backups,
				LocalTime:  false,
			},
		},
	}
}

func levelWrapper(level string) (log.Level, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "trace":
		return log.TraceLevel, nil
	case "debug":
		return log.DebugLevel, nil
	case "info":
		return log.InfoLevel, nil
	case "warn":
		return log.WarnLevel, nil
	case "error":
		return log.ErrorLevel, nil
	case "fatal":
		return log.FatalLevel, nil
	case "panic":
		return log.PanicLevel, nil
	default:
		return 0, ErrInvalidLogLevel
	}

}
