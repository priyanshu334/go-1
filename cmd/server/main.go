package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/priyanshu334/go-todo/internal/config"
	"github.com/priyanshu334/go-todo/internal/database"
	"github.com/priyanshu334/go-todo/internal/logger"
	"github.com/priyanshu334/go-todo/internal/middleware"
	"github.com/priyanshu334/go-todo/internal/modules/task"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.AppEnv)
	defer logger.Log.Sync()
	database.Connect(cfg)
	database.DB.AutoMigrate(&task.Task{})
	app := fiber.New()

	app.Use(middleware.RequestLogger())
	task.RegisterRoutes(app)
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"msg": "fiber is good",
		})
	})
	logger.Log.Info("sever starting")
	log.Fatal(app.Listen(":" + cfg.AppPort))
}
