package main

import (
	"log"
	"os"

	database "github.com/akgupta-47/auth-module/db"
	"github.com/akgupta-47/auth-module/producer"
	"github.com/akgupta-47/auth-module/routes"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
)

func main() {
	// local runs read .env; in docker the variables come from compose
	if _, err := os.Stat(".env"); err == nil {
		_ = godotenv.Load(".env")
	}

	if os.Getenv("SECRET_KEY") == "" {
		log.Fatal("SECRET_KEY must be set (every service uses it to verify the auth cookie)")
	}

	if err := database.ConnectDB(); err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	allowed := os.Getenv("CORS_ORIGINS")
	if allowed == "" {
		allowed = "http://localhost:3000"
	}

	app := fiber.New()
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowed,
		AllowCredentials: true,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Get("/api", func(c *fiber.Ctx) error {
		return c.SendString("I'm a GET request!")
	})

	routes.AuthRoutes(app)
	routes.UserRoutes(app)
	routes.ProfileRoutes(app)

	api := app.Group("/api/v1")
	api.Post("/comments", producer.CreateComment) // Kafka demo
	api.Get("/all", producer.CreateComment)

	log.Fatal(app.Listen(":" + port))
}
