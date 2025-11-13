package protected

import (
	"github.com/gofiber/fiber/v2"
)

func ProtectedRoutes(api fiber.Router, mid ...fiber.Handler) {
	// use passed middelwares into te group
	dummy := api.Group("/guarded", mid...)

	dummy.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusContinue).JSON(fiber.Map{})
	})
	dummy.Get("/:id", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusContinue).JSON(fiber.Map{})
	})
	dummy.Post("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusContinue).JSON(fiber.Map{})
	})
	dummy.Put("/:id", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusContinue).JSON(fiber.Map{})
	})
	dummy.Delete("/:id", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusContinue).JSON(fiber.Map{})
	})
}
