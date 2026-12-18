package routes

import "github.com/gofiber/fiber/v3"

func AuthRoutes(app *fiber.App) {
	auth := app.Group("/auth")
	auth.Get("/", Test)
	auth.Get("/register", Test, func(c fiber.Ctx) error {
		return c.SendString("Working rn Bitch")
	})
	auth.Post("/login", Test, func(c fiber.Ctx) error {
		return c.SendString("Working rn Bitch")
	})
	auth.Post("/logout", Test, func(c fiber.Ctx) error {
		return c.SendString("Working rn Bitch")
	})

}

func Test() {
	println("got a req")
}
