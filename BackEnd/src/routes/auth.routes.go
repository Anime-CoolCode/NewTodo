package routes

import (
	"todo/src/middleware"

	"github.com/gofiber/fiber/v3"
)

func AuthRoutes(app *fiber.App) {
	auth := app.Group("/auth")
	auth.Post("/register", func(c fiber.Ctx) error {
		return c.SendString("Working rn Bitch")
	})
	auth.Post("/login", func(c fiber.Ctx) error {
		return c.SendString("Working rn Bitch")
	})
	auth.Post("/logout", middleware.AuthMiddleware, func(c fiber.Ctx) error {
		return c.SendString("Working rn Bitch")
	})

}
