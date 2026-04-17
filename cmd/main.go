package main

import (
	"log/slog"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	slogFiber "github.com/samber/slog-fiber"

	"github.com/mukhinfa/news-site/config"
	"github.com/mukhinfa/news-site/internal/pages"
	"github.com/mukhinfa/news-site/pkg/logger"
)

func main() {
	config.Init()

	dbConf := config.NewDBConfig()
	logConf := config.NewLogConfig()

	customLogger := logger.New(logConf)

	customLogger.Debug("db config", "cfg", dbConf) //TODO: убрать, чисто для тетсов

	app := fiber.New()
	app.Use(slogFiber.NewWithConfig(customLogger, slogFiber.Config{
		WithRequestID:    false,
		WithUserAgent:    false,
		WithRequestBody:  false,
		WithResponseBody: false,
		DefaultLevel:     slog.LevelDebug,
		ClientErrorLevel: slog.LevelWarn,
		ServerErrorLevel: slog.LevelError,
	}))
	app.Use(recover.New())

	pages.NewHandler(app)

	if err := app.Listen(":3030"); err != nil {
		customLogger.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
