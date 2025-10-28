package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Connect initializes the database connection
func Connect() {
	var err error

	DB, err = gorm.Open(sqlite.Open("app.db?_journal_mode=WAL&_synchronous=NORMAL&busy_timeout=5000&cache_size=-16000"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connection established")
	log.Println("WAL mode enabled for SQLite")
}
