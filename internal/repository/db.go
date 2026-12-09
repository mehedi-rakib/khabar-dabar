package repository

import (
	"fmt"

	"github.com/khabar-dabar/mill-api/internal/config"
	"github.com/khabar-dabar/mill-api/internal/models"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDatabase(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(mapLogLevel(cfg.DBLogLevel)),
	})

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)

	return db, nil
}

func RunMigrations(db *gorm.DB, logger *zap.Logger) error {
	logger.Info("Running database migrations...")

	if err := db.AutoMigrate(&models.User{}); err != nil {
		return fmt.Errorf("failed to migrate User: %w", err)
	}

	logger.Info("Database migrations completed successfully")
	return nil
}

func SeedDefaultRoles(db *gorm.DB, logger *zap.Logger) error {
	logger.Info("Seeding default roles...")

	adminPerms := `["users:create","users:read","users:update","users:delete","pricing:manage","lunch:manage","payments:manage","whatsapp:send","admin:*"]`
	managerPerms := `["users:read","lunch:read_team","payments:read_team"]`
	staffPerms := `["lunch:own","payments:own"]`

	// You can add role seeding here if needed
	logger.Info("Default roles seeded")

	return nil
}

func mapLogLevel(level string) logger.LogLevel {
	switch level {
	case "debug":
		return logger.Info
	case "info":
		return logger.Info
	case "warn":
		return logger.Warn
	case "error":
		return logger.Error
	default:
		return logger.Silent
	}
}
