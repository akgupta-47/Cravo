package routes

import (
	"github.com/akgupta-47/auth-module/controller"
	"github.com/akgupta-47/auth-module/middleware"
	"github.com/gofiber/fiber/v2"
)

// Authenticated user routes. The middleware is on the group, not the app,
// so it no longer blocks every route registered after it.
func UserRoutes(app *fiber.App) {
	users := app.Group("/users", middleware.Authenticate)
	users.Get("/me", controller.Me)
	users.Get("/test", controller.TestRoute)
	users.Get("/", controller.GetUsers)
	users.Get("/:user_id", controller.GetUser)
}
