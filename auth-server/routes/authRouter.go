package routes

import (
	"github.com/akgupta-47/auth-module/controller"
	"github.com/gofiber/fiber/v2"
)

// Public routes: no cookie needed.
func AuthRoutes(app *fiber.App) {
	app.Post("/users/signup", controller.Signup)
	app.Post("/users/login", controller.Login)
	app.Post("/users/logout", controller.Logout)
	app.Get("/auth/google/login", controller.HandleGoogleLogin)
	app.Get("/auth/google/callback", controller.HandleGoogleCallback)
}
