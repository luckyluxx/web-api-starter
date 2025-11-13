package database

import (
	"fmt"
	"go-fiber-base/config"
	"go-fiber-base/models"
	"log"
	"os"
	"sync"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	instance *gorm.DB
	once     sync.Once
)

func autoMigrateDB(db *gorm.DB) {
	// specified automigration database here
	db.AutoMigrate(
		&models.DummyUser{},
	)
}

// GetDB returns the singleton database instance
func Database() *gorm.DB {
	once.Do(func() {
		var db *gorm.DB
		var err error // error collector
		var dbDriver string = os.Getenv("DB_DRIVER")

		if dbDriver == "sqlite" {
			// Use SQLite for testing
			db, err = gorm.Open(sqlite.Open(os.Getenv("DB_NAME")), &gorm.Config{
				Logger: logger.Default.LogMode(logger.Info),
			})
		} else {
			// Use PostgreSQL for production
			dsn := fmt.Sprintf(
				"host=%s user=%s password=%s dbname=%s port=%s",
				os.Getenv("DB_HOST"),
				os.Getenv("DB_USER"),
				os.Getenv("DB_PASSWORD"),
				os.Getenv("DB_NAME"),
				os.Getenv("DB_PORT"),
			)

			db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
				Logger: config.DefaultLogger(),
			})
		}

		if err != nil {
			log.Fatal("Failed to connect to database. \n", err)
		}

		db.Logger = config.DefaultLogger()

		autoMigrateDB(db)
		instance = db
	})
	return instance
}

// ConnectDb initializes the database connection
func ConnectDb() {
	Database()
}
