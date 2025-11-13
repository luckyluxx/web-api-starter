package route

import (
	"go-fiber-base-upgraded/internal/handler"
	"go-fiber-base-upgraded/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

func unprotectedRoutes(api fiber.Router) {

	api.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "OK"})
	})

	// callback from oauth google
	api.Post("/auth/:provider/callback", handler.OauthCallback)

	// embed login routes
	api.Post("/login", handler.Login)
	api.Get("/login-oauth/:provider", middleware.OauthProviderRequired, handler.OauthLogin)
	api.Post("/logout", handler.Logout)
}
