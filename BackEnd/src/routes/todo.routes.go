package routes

import (
	controllers "todo/src/controllers"
	"todo/src/middleware"

	"github.com/gofiber/fiber/v3"
)

func TodoRoutes(app fiber.Router) {
	todo := app.Group("/todo", middleware.AuthMiddleware)

	todo.Get("/", controllers.GetTodos)
	todo.Post("/", controllers.AddTodo)
	todo.Delete("/:id", controllers.DeleteTodo)
	todo.Put("/:id", controllers.UpdateTodo)
}
