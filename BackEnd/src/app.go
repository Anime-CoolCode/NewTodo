package src

import (
	"log"
	"todo/src/db"
	"todo/src/routes"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)

func SetupApp() *fiber.App {
	app := fiber.New()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading env files")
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
