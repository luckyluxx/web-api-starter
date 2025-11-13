package handler

import (
	"github.com/gofiber/fiber/v2"
)

type UserLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Login(c *fiber.Ctx) error {
	var user UserLogin

	err := c.BodyParser(&user)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Logged in successfully",
		"token":   "jwt-token-here",
	})
}

func Logout(c *fiber.Ctx) error {
	// extract something from jwt and then return
	// clear token expiring time

	return c.JSON(fiber.Map{
		"message": "Logged out successfully",
	})
}
