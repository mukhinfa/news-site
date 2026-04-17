package logger

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"

	"github.com/mukhinfa/news-site/config"
)

func New(cfg *config.LogConfig) *slog.Logger {
	level := slog.Level(cfg.GetLevel())

	var handler slog.Handler
	switch cfg.GetFormat() {
	case "console":
		handler = consoleHandler(level)
	default:
		handler = jsonHandler(level)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)
	return logger
}

func consoleHandler(level slog.Level) slog.Handler {
	return tint.NewHandler(os.Stdout, &tint.Options{
		Level:       level,
		AddSource:   level <= slog.LevelDebug,
		ReplaceAttr: shortenSource,
		TimeFormat:  "15:04:05.000",
		NoColor:     noColor(),
	})
}

func jsonHandler(level slog.Level) slog.Handler {
	return slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level:       level,
		AddSource:   level <= slog.LevelDebug,
		ReplaceAttr: shortenSource,
	})
}

func noColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return true
	}
	if os.Getenv("FORCE_COLOR") != "" {
		return false
	}
	return !isatty.IsTerminal(os.Stdout.Fd())
}

func shortenSource(_ []string, a slog.Attr) slog.Attr {
	if a.Key != slog.SourceKey {
		return a
	}
	src, ok := a.Value.Any().(*slog.Source)
	if !ok {
		return a
	}
	if strings.Contains(src.File, "/pkg/mod/") {
		return slog.Attr{}
	}
	short := filepath.Base(filepath.Dir(src.File)) + "/" + filepath.Base(src.File)
	return slog.String(slog.SourceKey, fmt.Sprintf("%s:%d", short, src.Line))
}
