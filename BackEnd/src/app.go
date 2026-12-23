package src

import (
	"todo/src/config"
	"todo/src/db"
	"todo/src/routes"

	"github.com/gofiber/fiber/v3"
)

func SetupApp() *fiber.App {
	app := fiber.New()

	if config.AppConfig == nil {
		config.LoadConfig()
	}
	App := app.Group("")

	db.ConnectDB()
	db.ConnectRedis()

	app.Get("", func(c fiber.Ctx) error {
		return c.SendString("hello")
	})

	routes.AuthRoutes(App)
	routes.TodoRoutes(App)

	return app

}
