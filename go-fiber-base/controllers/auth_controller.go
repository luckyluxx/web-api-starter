package controllers

import (
	"go-fiber-base/services/oauth"

	"github.com/gofiber/fiber/v2"
)

type AuthControllerType struct {
	Login         func(c *fiber.Ctx) error
	CallbackOauth func(c *fiber.Ctx) error
	Logout        func(c *fiber.Ctx) error
}

func AuthController() *AuthControllerType {
	return &AuthControllerType{
		Login: func(c *fiber.Ctx) error {
			return oauth.LoginHandler(c)
		},
		Logout: func(c *fiber.Ctx) error {
			return oauth.LogoutHandler(c)
		},
		CallbackOauth: func(c *fiber.Ctx) error {
			return oauth.CallbackHandler(c)
		},
	}
}
