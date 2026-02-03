package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/priyanshu334/go-todo/internal/config"
	"github.com/priyanshu334/go-todo/internal/logger"
	"github.com/priyanshu334/go-todo/internal/middleware"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.AppEnv)
	defer logger.Log.Sync()
	app := fiber.New()

	app.Use(middleware.RequestLogger())
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"msg": "fiber is good",
		})
	})
	logger.Log.Info("sever starting")
	log.Fatal(app.Listen(":" + cfg.AppPort))
}
