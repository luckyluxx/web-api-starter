package static

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

var staticOptions = fiber.Static{
	Compress:      true,
	Index:         "index.html",
	Browse:        true,
	CacheDuration: 12 * time.Second,
	MaxAge:        3600,
}

func StaticRoutes(app *fiber.App) {
	app.Static("/", "./views", staticOptions)
}
