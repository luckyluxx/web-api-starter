package handler

import (
	"context"
	"encoding/json"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var oauth2Config = &oauth2.Config{
	ClientID:     os.Getenv("GOOGLE_OAUTH_CLIENT_ID"),
	ClientSecret: os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET"),
	RedirectURL:  os.Getenv("GOOGLE_OAUTH_REDIRECT_URI"),
	Scopes: []string{
		"openid", "profile", "email",
	},
	Endpoint: google.Endpoint,
}

const GOOGLE_OAUTH_PROVIDER_URI = "https://www.googleapis.com/oauth2/v2/userinfo"

// 1. Login - redirects user to Google
func LoginHandler(c *fiber.Ctx) error {
	state := "random-state-string" // In production, generate random state and store in session
	url := oauth2Config.AuthCodeURL(state, oauth2.AccessTypeOffline)
	return c.Redirect(url, fiber.StatusTemporaryRedirect)
}

type OauthCallbackRequest struct {
	Code string `json:"code"`
}

// 2. Callback - receives redirect from Google after successful login
func CallbackHandler(c *fiber.Ctx) error {
	var body OauthCallbackRequest

	err := c.BodyParser(body)
	if err != nil {
		return c.Status(fiber.ErrExpectationFailed.Code).JSON(fiber.Map{
			"error":   "Cannot parse body check request",
			"message": fiber.ErrExpectationFailed.Message,
		})
	}

	token, err := oauth2Config.Exchange(context.Background(), body.Code)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to exchange token",
			"info":  err.Error(),
		})
	}

	client := oauth2Config.Client(context.Background(), token)
	resp, err := client.Get(GOOGLE_OAUTH_PROVIDER_URI)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get user info",
		})
	}
	defer resp.Body.Close()

	var userInfo map[string]any
	json.NewDecoder(resp.Body).Decode(&userInfo)

	// Here: create your own JWT/session token
	// Store user in database, generate JWT, etc.

	log.Info("user info from token", &userInfo)

	// For now, return user info
	return c.JSON(fiber.Map{
		"message": "Login successful",
		"user":    userInfo,
		// In production, return YOUR JWT token here
	})
}

// 3. Logout
func LogoutHandler(c *fiber.Ctx) error {
	// Clear your JWT/session here
	// If using cookies:
	c.Cookie(&fiber.Cookie{
		Name:   "session",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	return c.JSON(fiber.Map{
		"message": "Logged out successfully",
	})
}
