package helpers

import (
	"errors"
	"log"
	"os"
	"time"

	database "github.com/akgupta-47/auth-module/db"
	jwt "github.com/dgrijalva/jwt-go"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// SignedDetails are the claims every Cravo service reads from the `auth`
// cookie (golang/utils/generic/tokenValidator.go, fastapi/middleware/authMiddleware.py).
type SignedDetails struct {
	Email      string `json:"email"`
	First_name string `json:"first_name"`
	Last_name  string `json:"last_name"`
	Uid        string `json:"uid"`
	User_type  string `json:"user_type"`
	jwt.StandardClaims
}

const (
	AuthCookie = "auth"
	tokenTTL   = 24 * time.Hour
	refreshTTL = 7 * 24 * time.Hour
)

// read on every call: SECRET_KEY may come from a .env file loaded after package init
func secretKey() []byte {
	return []byte(os.Getenv("SECRET_KEY"))
}

// GenerateAllTokens signs an access token (claims are the payload) and a refresh token.
func GenerateAllTokens(email string, firstName string, lastName string, userType string, uid string) (signedToken string, signedRefreshToken string, err error) {
	claims := &SignedDetails{
		Email:      email,
		First_name: firstName,
		Last_name:  lastName,
		Uid:        uid,
		User_type:  userType,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(tokenTTL).Unix(),
		},
	}

	refreshClaims := &SignedDetails{
		Uid: uid,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(refreshTTL).Unix(),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secretKey())
	if err != nil {
		return "", "", err
	}

	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(secretKey())
	if err != nil {
		return "", "", err
	}

	return token, refreshToken, nil
}

// ValidateToken returns the claims, or a message explaining why the token is not valid.
func ValidateToken(signedToken string) (claims *SignedDetails, msg string) {
	token, err := jwt.ParseWithClaims(
		signedToken,
		&SignedDetails{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return secretKey(), nil
		},
	)
	if err != nil {
		return nil, err.Error()
	}

	claims, ok := token.Claims.(*SignedDetails)
	if !ok || !token.Valid {
		return nil, "token is invalid"
	}

	if claims.ExpiresAt < time.Now().Unix() {
		return nil, "token is expired"
	}

	return claims, ""
}

// SetAuthCookie puts the access token in an httpOnly cookie every service can read.
// Cookies ignore ports, so one cookie on localhost covers :5000, :8000 and :8080.
func SetAuthCookie(c *fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     AuthCookie,
		Value:    token,
		Path:     "/",
		HTTPOnly: true,
		SameSite: "Lax",
		Secure:   os.Getenv("COOKIE_SECURE") == "true",
		Expires:  time.Now().Add(tokenTTL),
	})
}

func ClearAuthCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     AuthCookie,
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		SameSite: "Lax",
		Expires:  time.Unix(0, 0),
	})
}

func UpdateAllTokens(c *fiber.Ctx, signedToken string, refreshToken string, userId string) {
	var userCollection = database.GetUserCollection()
	var updatedObject primitive.D

	updatedObject = append(updatedObject, bson.E{Key: "token", Value: signedToken})
	updatedObject = append(updatedObject, bson.E{Key: "refresh_token", Value: refreshToken})
	updatedObject = append(updatedObject, bson.E{Key: "updated_at", Value: time.Now().UTC()})

	upsert := true
	filter := bson.M{"user_id": userId}
	opt := options.UpdateOptions{
		Upsert: &upsert,
	}

	_, err := userCollection.UpdateOne(c.Context(), filter, bson.D{{Key: "$set", Value: updatedObject}}, &opt)
	if err != nil {
		log.Printf("could not store tokens for %s: %v", userId, err)
	}
}
