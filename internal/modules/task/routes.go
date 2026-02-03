package task

import (
	"github.com/gofiber/fiber/v2"
	"github.com/priyanshu334/go-todo/internal/database"
)

func RegisterRoutes(app *fiber.App) {
	repo := NewRepository(database.DB)
	service := NewService(repo)
	handler := NewHandler(service)

	taskRoutes := app.Group("/tasks")
	taskRoutes.Get("/", handler.GetTasks)
	taskRoutes.Post("/", handler.CreateTask)
	taskRoutes.Put("/:id/completed", handler.CompletTasks)
	taskRoutes.Delete("/:id", handler.DeleteTask)

}
