package logger

import (
	"log"
	"log/slog"
	"os"
)

const LOG_FILENAME = "app.log"

func touchLogFile(filepath string) *os.File {
	logFile, err := os.OpenFile(filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Panic("Failed to access log file:", err)
	}

	return logFile
}

func createLogger(filepath string) *slog.Logger {
	var file = touchLogFile(filepath)

	defer file.Close()

	handlerOpt := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	jsonHandler := slog.NewJSONHandler(file, handlerOpt)

	return slog.New(jsonHandler)
}

func Default() *slog.Logger {
	return createLogger("app.log")
}
