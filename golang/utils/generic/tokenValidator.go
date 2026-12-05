package utils

import (
	"errors"
	"os"

	jwt "github.com/dgrijalva/jwt-go"
)

// SignedDetails mirrors the claims the auth-server signs. encoding/json matches
// keys case-insensitively, so tokens with `First_name` style keys decode too.
type SignedDetails struct {
	Email      string `json:"email"`
	First_name string `json:"first_name"`
	Last_name  string `json:"last_name"`
	Uid        string `json:"uid"`
	User_type  string `json:"user_type"`
	jwt.StandardClaims
}

// read on every call: SECRET_KEY may come from a .env file loaded after package init
func secretKey() []byte {
	return []byte(os.Getenv("SECRET_KEY"))
}

func ValidateToken(signedToken string) (*SignedDetails, error) {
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
		return nil, err
	}

	claims, ok := token.Claims.(*SignedDetails)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
