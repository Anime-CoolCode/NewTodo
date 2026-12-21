package routes

import (
	"todo/src/controller"
	"todo/src/middleware"

	"github.com/gofiber/fiber/v3"
)

func TodoRoutes(app *fiber.App) {
	todo := app.Group("/todo", middleware.AuthMiddleware)

	todo.Get("/", controller.GetTodos)
	todo.Post("/", controller.AddTodo)
	todo.Delete("/:id", controller.DeleteTodo)
	todo.Put("/", controller.UpdateTodo)
}
