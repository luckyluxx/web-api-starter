package routes

import (
	"go-fiber-base/routes/protected"
	"go-fiber-base/routes/static"
	"go-fiber-base/routes/unprotected"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func SetupRoutes(app *fiber.App) {
	static.StaticRoutes(app)

	api := app.Group("/api", logger.New())

	// use routes
	unprotected.UnprotectedRoutes(api)
	protected.ProtectedRoutes(api)

}
