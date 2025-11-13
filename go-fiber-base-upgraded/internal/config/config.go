package config

import (
	"log"
	"os"
	"time"

	"gorm.io/gorm/logger"
)

// go orm logger default config
func GormLogger() logger.Interface {
	logFile, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal("Failed to access log file:", err)

		// panic(err) no need to panic
	}

	newLogger := logger.New(
		log.New(logFile, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Info,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	return newLogger
}
