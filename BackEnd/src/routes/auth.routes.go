package routes

import (
	"todo/src/controllers"
	"todo/src/middleware"

	"github.com/gofiber/fiber/v3"
)

func AuthRoutes(app fiber.Router) {
	auth := app.Group("/auth")
	auth.Get("/", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "yo",
		})
	})
	auth.Post("/register", controllers.RegisterUser)
	auth.Post("/login", controllers.Login)
	auth.Post("/logout", middleware.AuthMiddleware, controllers.Logout)
	auth.Get("/health", controllers.HealthCheck)
	auth.Post("/testloggedin", middleware.AuthMiddleware, controllers.LoggedInCheck)
}
