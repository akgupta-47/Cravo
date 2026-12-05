package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// using *string allows nil values instead of assuming empty or 0
// https://stackoverflow.com/questions/59964619/difference-using-pointer-in-struct-fields

// User is the Mongo document. Password and tokens never leave the server:
// they are `json:"-"`, so returning a User is safe.
type User struct {
	ID            primitive.ObjectID `bson:"_id"`
	First_name    *string            `json:"first_name" validate:"required,min=2,max=100"`
	Last_name     *string            `json:"last_name" validate:"required,min=2,max=100"`
	Password      *string            `json:"-"`
	Email         *string            `json:"email" validate:"email,required"`
	Phone         *string            `json:"phone"`
	GoogleID      *string            `json:"-" bson:"google_id,omitempty"`
	Token         *string            `json:"-"`
	User_type     *string            `json:"user_type" validate:"required,eq=ADMIN|eq=USER|eq=RIDER|eq=VENDOR"`
	Refresh_token *string            `json:"-"`
	Created_at    time.Time          `json:"created_at"`
	Updated_at    time.Time          `json:"updated_at"`
	User_id       string             `json:"user_id"`
}

// SignupRequest is the body of POST /users/signup. Only USER and VENDOR
// accounts can be created from the outside; ADMIN and RIDER are made by hand.
type SignupRequest struct {
	First_name string `json:"first_name" validate:"required,min=2,max=100"`
	Last_name  string `json:"last_name" validate:"required,min=2,max=100"`
	Password   string `json:"password" validate:"required,min=6"`
	Email      string `json:"email" validate:"required,email"`
	Phone      string `json:"phone" validate:"required"`
	User_type  string `json:"user_type" validate:"required,oneof=USER VENDOR"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}
