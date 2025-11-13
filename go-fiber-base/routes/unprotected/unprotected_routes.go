package unprotected

import (
	"go-fiber-base/controllers"

	"github.com/gofiber/fiber/v2"
)

func UnprotectedRoutes(api fiber.Router) {
	ac := controllers.AuthController()
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "OK"})
	})

	// callback from oauth google
	api.Post("/auth/google/callback", ac.CallbackOauth)

	// embed login routes
	api.Post("/login", ac.Login)
	api.Get("/login-oauth", ac.Login)
	api.Post("/logout", ac.Logout)
}
