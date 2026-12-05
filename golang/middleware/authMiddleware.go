package middleware

import (
	"strings"

	utils "github.com/akgupta-47/go-service/utils/generic"
	"github.com/gofiber/fiber/v2"
)

// Locals keys set by Authenticate.
const (
	LocalUID      = "uid"
	LocalUserType = "user_type"
	LocalName     = "name"
	LocalToken    = "token"
)

func tokenFrom(c *fiber.Ctx) string {
	if t := c.Cookies("auth"); t != "" {
		return t
	}
	if h := c.Get(fiber.HeaderAuthorization); strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return h[7:]
	}
	return ""
}

// Authenticate reads the `auth` cookie set by the auth-server. It also runs
// before websocket upgrades: browsers send cookies on the handshake.
func Authenticate(c *fiber.Ctx) error {
	token := tokenFrom(c)
	if token == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "no auth token provided",
		})
	}

	claims, err := utils.ValidateToken(token)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "error validating token: " + err.Error(),
		})
	}
	c.Locals("email", claims.Email)
	c.Locals("first_name", claims.First_name)
	c.Locals("last_name", claims.Last_name)
	c.Locals(LocalName, strings.TrimSpace(claims.First_name+" "+claims.Last_name))
	c.Locals(LocalUID, claims.Uid)
	c.Locals(LocalUserType, claims.User_type)
	c.Locals(LocalToken, token)
	return c.Next()
}

// RequireRole allows only the given user types through.
func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ut, _ := c.Locals(LocalUserType).(string)
		for _, r := range roles {
			if ut == r {
				return c.Next()
			}
		}
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "requires one of: " + strings.Join(roles, ", "),
		})
	}
}

// UID returns the logged in user's id.
func UID(c *fiber.Ctx) string {
	s, _ := c.Locals(LocalUID).(string)
	return s
}

// UserType returns the logged in user's type (USER, VENDOR, RIDER, ADMIN).
func UserType(c *fiber.Ctx) string {
	s, _ := c.Locals(LocalUserType).(string)
	return s
}
