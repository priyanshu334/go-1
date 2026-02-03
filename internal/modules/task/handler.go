package task

import "github.com/gofiber/fiber/v2"

type Handler struct {
	s *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{s: s}
}

func (h *Handler) CreateTask(c *fiber.Ctx) error {
	var task Task
	if err := c.BodyParser(&task); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if err := h.s.CreateTask(&task); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})

	}
	return c.Status(201).JSON(task)
}

func (h *Handler) GetTasks(c *fiber.Ctx) error {
	tasks, err := h.s.GetTask()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})

	}
	return c.JSON(tasks)
}

func (h *Handler) CompletTasks(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.s.CompleteTask(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "task completed"})
}
func (h *Handler) DeleteTask(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.s.Delete(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "task deleted"})
}
