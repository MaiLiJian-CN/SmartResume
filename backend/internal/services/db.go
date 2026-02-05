package services

import (
    "log"
    "time"

    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"

    "smartresume-backend/config"
    "smartresume-backend/internal/models"
)

var DB *gorm.DB

func InitDB(cfg *config.Config) *gorm.DB {
    gormLogger := logger.Default.LogMode(logger.Warn)
    if cfg.Env == "dev" {
        gormLogger = logger.Default.LogMode(logger.Info)
    }

    db, err := gorm.Open(mysql.Open(cfg.MySQLDsn), &gorm.Config{
        Logger: gormLogger,
    })
    if err != nil {
        log.Fatalf("db connect failed: %v", err)
    }

    sqlDB, err := db.DB()
    if err != nil {
        log.Fatalf("db instance failed: %v", err)
    }

    sqlDB.SetMaxIdleConns(10)
    sqlDB.SetMaxOpenConns(50)
    sqlDB.SetConnMaxLifetime(30 * time.Minute)

    if err := db.AutoMigrate(&models.User{}, &models.Resume{}, &models.AiReport{}); err != nil {
        log.Fatalf("auto migrate failed: %v", err)
    }

    DB = db
    return db
}
