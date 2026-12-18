package routes

import "github.com/gofiber/fiber/v3"

func AuthRoutes(app *fiber.App) {
	auth := app.Group("/auth")
	auth.Post("/register", func(c fiber.Ctx) error {
		return c.SendString("Working rn Bitch")
	})
	auth.Post("/login", func(c fiber.Ctx) error {
		return c.SendString("Working rn Bitch")
	})
	auth.Post("/logout", func(c fiber.Ctx) error {
		return c.SendString("Working rn Bitch")
	})

}
