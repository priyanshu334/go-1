package database

import (
	"fmt"

	"github.com/priyanshu334/go-todo/internal/config"
	"github.com/priyanshu334/go-todo/internal/logger"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(cfg *config.Config) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Log.Fatal("❌ Failed to connect to database", zap.Error(err))
	}

	DB = db
	logger.Log.Info("✅ Database connected")
}
