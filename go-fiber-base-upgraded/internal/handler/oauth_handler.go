package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/shareed2k/goth_fiber"
)

func OauthLogin(c *fiber.Ctx) error {
	// :provider are expected in query params
	return goth_fiber.BeginAuthHandler(c)
}
func OauthCallback(c *fiber.Ctx) error {
	// :provider are expected in query params
	user, err := goth_fiber.CompleteUserAuth(c)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"token": "token to used in login here",
		"data":  user,
	})

}
