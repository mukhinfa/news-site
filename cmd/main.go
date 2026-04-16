package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/mukhinfa/news-site/config"
	"github.com/mukhinfa/news-site/internal/pages"
)

func main() {
	config.Init()

	dbConf := config.NewDBConfig()

	log.Println(dbConf)

	app := fiber.New()
	app.Use(recover.New())

	pages.NewHandler(app)

	app.Listen(":3030")
}
