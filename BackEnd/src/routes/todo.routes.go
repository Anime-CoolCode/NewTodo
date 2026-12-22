package routes

import (
	controllers "todo/src/controllers"
	"todo/src/middleware"

	"github.com/gofiber/fiber/v3"
)

func TodoRoutes(app fiber.Router) {
	todo := app.Group("/todo", middleware.AuthMiddleware)

	todo.Get("/", middleware.AuthMiddleware, controllers.GetTodos)
	todo.Post("/", middleware.AuthMiddleware, controllers.AddTodo)
	todo.Delete("/:id", middleware.AuthMiddleware, controllers.DeleteTodo)
	todo.Put("/:id", middleware.AuthMiddleware, controllers.UpdateTodo)
}
