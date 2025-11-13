package database

import (
	"fmt"
	"go-fiber-base-upgraded/internal/config"
	"log"
	"os"
	"sync"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	instance *gorm.DB
	once     sync.Once
)

func autoMigrateDB(db *gorm.DB) {

	db.AutoMigrate(
	// &model.DummyUser{},
	)
}

// GetDB returns the singleton database instance
func Database() *gorm.DB {
	once.Do(func() {
		var db *gorm.DB
		var err error // error collector
		var dbDriver string = os.Getenv("DB_DRIVER")

		if dbDriver != "postgres" {
			panic("oopsie db is not postgres" + dbDriver)
		}

		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s",
			os.Getenv("DB_HOST"),
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_NAME"),
			os.Getenv("DB_PORT"),
		)

		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger: config.GormLogger(),
		})

		if err != nil {
			log.Fatal("Failed to connect to database. \n", err)
		}

		// db.Logger = config.GormLogger() redunant log file

		autoMigrateDB(db)
		instance = db
	})
	return instance
}

// ConnectDb initializes the database connection
func ConnectDb() {
	Database()
}
