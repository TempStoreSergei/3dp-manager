package database

import (
	"log"
	"os"
	"path/filepath"

	"github.com/TempStoreSergei/3dp-manager/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(dbPath string, debug bool) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatalf("Failed to create database directory: %v", err)
	}

	logLevel := logger.Warn
	if debug {
		logLevel = logger.Info
	}

	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("Failed to get underlying sql.DB: %v", err)
	}
	sqlDB.Exec("PRAGMA journal_mode=WAL")
	sqlDB.Exec("PRAGMA synchronous=NORMAL")
	sqlDB.SetMaxOpenConns(1)

	err = DB.AutoMigrate(
		&model.Setting{},
		&model.Domain{},
		&model.Subscription{},
		&model.Inbound{},
		&model.Tunnel{},
	)
	if err != nil {
		log.Fatalf("Failed to auto-migrate: %v", err)
	}

	seedDefaults()
}

func seedDefaults() {
	seedSetting("admin_login", "admin", nil)

	hash, _ := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	seedSetting("admin_password", string(hash), nil)

	seedSetting("rotation_status", "stopped", nil)
	seedSetting("rotation_interval", "1440", nil)
	seedSetting("last_rotation_timestamp", "0", nil)

	defaultDomains := []string{
		"ya.ru", "vk.com", "ok.ru", "gosuslugi.ru", "ozon.ru",
		"max.ru", "vkvideo.ru", "rutube.ru", "kinopoisk.ru", "avito.ru",
	}
	for _, name := range defaultDomains {
		DB.FirstOrCreate(&model.Domain{}, model.Domain{Name: name})
	}
}

func seedSetting(key, value string, desc *string) {
	var setting model.Setting
	result := DB.Where("key = ?", key).First(&setting)
	if result.RowsAffected == 0 {
		DB.Create(&model.Setting{Key: key, Value: value, Description: desc})
	}
}
