module github.com/akgupta-47/go-service

go 1.23.1

// After pulling, run `go mod tidy` once to regenerate go.sum
// (the Dockerfile does this automatically).
require (
	github.com/IBM/sarama v1.43.2
	github.com/dgrijalva/jwt-go v3.2.0+incompatible
	github.com/go-playground/validator/v10 v10.25.0
	github.com/gofiber/fiber/v2 v2.52.6
	github.com/gofiber/websocket/v2 v2.2.1
	github.com/joho/godotenv v1.5.1
	github.com/lithammer/shortuuid/v4 v4.2.0
	github.com/redis/go-redis/v9 v9.7.1
	github.com/stripe/stripe-go/v76 v76.25.0
	gorm.io/driver/postgres v1.5.11
	gorm.io/gorm v1.25.12
)
