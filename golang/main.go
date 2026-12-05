package main

import (
	"log"
	"os"

	database "github.com/akgupta-47/go-service/db"
	"github.com/akgupta-47/go-service/events"
	router "github.com/akgupta-47/go-service/router"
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

	if err := database.ConnectSqlDB(); err != nil {
		log.Fatal(err)
	}
	if err := database.ConnectRedis(); err != nil {
		log.Fatal(err)
	}
	events.Connect()
	defer events.Close()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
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

	router.OrderRoutes(app)

	log.Fatal(app.Listen(":" + port))
}
