package middleware

import (
	"fmt"
	"go-fiber-base-upgraded/pkg/utility"
	"slices"

	"github.com/gofiber/fiber/v2"
)

var ALLOWED_PROVIDER []string = []string{
	"google",
}

func AuthRequired(c *fiber.Ctx) error {
	fmt.Println("auth mid engaged")

	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.JSON(utility.BaseResponse{
			Success: false,
			Message: "Authorization Failed, Token Not Found",
		})
	}

	isTokenValid := utility.ValidateToken(authHeader)
	if !isTokenValid {
		return c.JSON(utility.BaseResponse{
			Success: false,
			Message: "Authorization Failed, Invalid Token",
		})
	}

	return c.Next()
}

func OauthProviderRequired(c *fiber.Ctx) error {
	provider := c.Params("provider")
	if provider == "" {
		return c.Status(fiber.StatusNotFound).JSON(utility.BaseResponse{
			Success: false,
			Message: "Failed, Provider Not Found",
			Data: fiber.Map{
				"provider": provider,
			},
		})
	}

	if !slices.Contains(ALLOWED_PROVIDER, provider) {
		return c.Status(fiber.StatusNotFound).JSON(utility.BaseResponse{
			Success: false,
			Message: "Failed, Provider Not Supported",
			Data: fiber.Map{
				"provider": provider,
			},
		})
	}
	return c.Next()
}
