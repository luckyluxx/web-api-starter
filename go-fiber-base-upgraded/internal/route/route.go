package route

import (
	"go-fiber-base-upgraded/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func SetupRoutes(app *fiber.App) {
	staticRoutes(app)

	api := app.Group("/api", logger.New())

	unprotectedRoutes(api)
	protectedRoutes(api, middleware.AuthRequired) // guarded
}
