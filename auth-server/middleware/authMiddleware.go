package middleware

import (
	"strings"

	"github.com/akgupta-47/auth-module/helpers"
	"github.com/gofiber/fiber/v2"
)

func Authenticate(c *fiber.Ctx) error {
	token := c.Cookies(helpers.AuthCookie)
	if h := c.Get(fiber.HeaderAuthorization); token == "" && strings.HasPrefix(strings.ToLower(h), "bearer ") {
		token = h[7:]
	}
	if token == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "no auth token provided",
		})
	}

	claims, msg := helpers.ValidateToken(token)
	if msg != "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "error validating token: " + msg,
		})
	}
	c.Locals("email", claims.Email)
	c.Locals("first_name", claims.First_name)
	c.Locals("last_name", claims.Last_name)
	c.Locals("uid", claims.Uid)
	c.Locals("user_type", claims.User_type)
	return c.Next()
}
