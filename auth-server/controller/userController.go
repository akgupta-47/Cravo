package controller

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	database "github.com/akgupta-47/auth-module/db"
	"github.com/akgupta-47/auth-module/helpers"
	"github.com/akgupta-47/auth-module/models"
	"github.com/akgupta-47/auth-module/producer"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

// var userCollection = db.Mgi.Db.Collection("user")
var validate = validator.New()

// @Router = /test
// @HttpMethod = GET
// @Description = Test route to print user type from headers.
func TestRoute(c *fiber.Ctx) error {
	utype := c.Locals("user_type")
	fmt.Println(utype)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{})
}

// HashPassword hashes a password using bcrypt.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

// VerifyPassword compares a plain password with the stored hash.
func VerifyPassword(providedPassword string, hashedPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(providedPassword)) == nil
}

func errJSON(c *fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(models.ErrorJson{Error: msg})
}

// issueSession signs tokens for the user, stores them and sets the auth cookie.
func issueSession(c *fiber.Ctx, u *models.User) error {
	token, refreshToken, err := helpers.GenerateAllTokens(*u.Email, *u.First_name, *u.Last_name, *u.User_type, u.User_id)
	if err != nil {
		return err
	}
	helpers.UpdateAllTokens(c, token, refreshToken, u.User_id)
	helpers.SetAuthCookie(c, token)
	return nil
}

// @Router = /users/signup
// @HttpMethod = POST
// @Description = Creates a USER or VENDOR, logs them in (sets the auth cookie)
//
//	and publishes `user.created` to Kafka.
//
// @ErrorCodes = 400 validation, 409 email taken, 500 database
func Signup(c *fiber.Ctx) error {
	var userCollection = database.GetUserCollection()
	req := new(models.SignupRequest)

	if err := c.BodyParser(req); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "invalid request body")
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if err := validate.Struct(req); err != nil {
		return errJSON(c, fiber.StatusBadRequest, friendlyValidation(err))
	}

	count, err := userCollection.CountDocuments(c.Context(), bson.M{"email": req.Email})
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "error while checking the email")
	}
	if count > 0 {
		return errJSON(c, fiber.StatusConflict, "an account with this email already exists")
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "could not secure password")
	}

	now := time.Now().UTC()
	user := &models.User{
		ID:         primitive.NewObjectID(),
		First_name: &req.First_name,
		Last_name:  &req.Last_name,
		Password:   &hash,
		Email:      &req.Email,
		Phone:      &req.Phone,
		User_type:  &req.User_type,
		Created_at: now,
		Updated_at: now,
	}
	user.User_id = user.ID.Hex()

	if _, err := userCollection.InsertOne(c.Context(), user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return errJSON(c, fiber.StatusConflict, "an account with this email already exists")
		}
		return errJSON(c, fiber.StatusInternalServerError, "user was not created")
	}

	if err := issueSession(c, user); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "could not sign token")
	}

	producer.PublishUserCreated(user.User_id, req.Email, req.User_type)
	return c.Status(fiber.StatusCreated).JSON(user)
}

// @Router = /users/login
// @HttpMethod = POST
// @Description = Checks email + password, sets the auth cookie, returns the user.
// @ErrorCodes = 400 bad body, 401 wrong email or password
func Login(c *fiber.Ctx) error {
	var userCollection = database.GetUserCollection()
	req := new(models.LoginRequest)

	if err := c.BodyParser(req); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "invalid request body")
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if err := validate.Struct(req); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "email and password are required")
	}

	foundUser := new(models.User)
	err := userCollection.FindOne(c.Context(), bson.M{"email": req.Email}).Decode(foundUser)
	if err != nil || foundUser.Password == nil || !VerifyPassword(req.Password, *foundUser.Password) {
		return errJSON(c, fiber.StatusUnauthorized, "email or password incorrect")
	}

	if err := issueSession(c, foundUser); err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "could not sign token")
	}
	return c.Status(fiber.StatusOK).JSON(foundUser)
}

// @Router = /users/logout
// @HttpMethod = POST
func Logout(c *fiber.Ctx) error {
	helpers.ClearAuthCookie(c)
	return c.JSON(fiber.Map{"message": "logged out"})
}

// @Router = /users/me
// @HttpMethod = GET
// @Description = The logged in user (the client cannot read the httpOnly cookie itself).
func Me(c *fiber.Ctx) error {
	var user models.User
	uid, _ := c.Locals("uid").(string)
	err := database.GetUserCollection().FindOne(c.Context(), bson.M{"user_id": uid}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		helpers.ClearAuthCookie(c)
		return errJSON(c, fiber.StatusUnauthorized, "user no longer exists")
	}
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(user)
}

// @Router = /users
// @HttpMethod = GET
// @Description = Retrieves a paginated list of users (ADMIN only).
// @param = recordPerPage (default 10), page (default 1)
func GetUsers(c *fiber.Ctx) error {
	var userCollection = database.GetUserCollection()
	if err := helpers.CheckUserType(c, "ADMIN"); err != nil {
		return errJSON(c, fiber.StatusForbidden, err.Error())
	}

	recordsPerPage, err := strconv.Atoi(c.Query("recordPerPage"))
	if err != nil || recordsPerPage < 1 {
		recordsPerPage = 10
	}

	page, err := strconv.Atoi(c.Query("page"))
	if err != nil || page < 1 {
		page = 1
	}

	startIndex := (page - 1) * recordsPerPage

	matchStage := bson.D{
		{Key: "$match", Value: bson.D{}},
	}

	groupStage := bson.D{
		{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{{Key: "_id", Value: "null"}}},
			{Key: "total_count", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "data", Value: bson.D{{Key: "$push", Value: "$$ROOT"}}},
		}},
	}

	projectStage := bson.D{
		{Key: "$project", Value: bson.D{
			{Key: "_id", Value: 0},
			{Key: "total_count", Value: 1},
			{Key: "user_items", Value: bson.D{
				{Key: "$slice", Value: []interface{}{"$data", startIndex, recordsPerPage}},
			}},
		}},
	}

	result, err := userCollection.Aggregate(c.Context(), mongo.Pipeline{matchStage, groupStage, projectStage})
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, "error while listing user items")
	}

	var allusers []bson.M
	if err = result.All(c.Context(), &allusers); err != nil {
		log.Println(err)
		return errJSON(c, fiber.StatusInternalServerError, "error while listing user items")
	}
	if len(allusers) == 0 {
		return c.JSON(fiber.Map{"total_count": 0, "user_items": []interface{}{}})
	}

	// strip secrets from the raw documents
	if items, ok := allusers[0]["user_items"].(bson.A); ok {
		for _, it := range items {
			if m, ok := it.(bson.M); ok {
				delete(m, "password")
				delete(m, "token")
				delete(m, "refresh_token")
			}
		}
	}
	return c.Status(fiber.StatusOK).JSON(allusers[0])
}

// @Router = /users/{user_id}
// @HttpMethod = GET
// @Description = Retrieves a user by their user ID (themselves, or ADMIN).
func GetUser(c *fiber.Ctx) error {
	var userCollection = database.GetUserCollection()
	userId := c.Params("user_id")

	if err := helpers.MatchUserTypeToUid(c, userId); err != nil {
		return errJSON(c, fiber.StatusForbidden, err.Error())
	}

	var user models.User
	err := userCollection.FindOne(c.Context(), bson.M{"user_id": userId}).Decode(&user)
	if err != nil {
		return errJSON(c, fiber.StatusNotFound, "user not found")
	}

	return c.Status(fiber.StatusOK).JSON(user)
}

func friendlyValidation(err error) string {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) || len(ve) == 0 {
		return err.Error()
	}
	f := ve[0]
	field := strings.ToLower(strings.ReplaceAll(f.Field(), "_", " "))
	switch f.Tag() {
	case "required":
		return field + " is required"
	case "email":
		return "enter a valid email"
	case "min":
		return field + " must be at least " + f.Param() + " characters"
	case "oneof":
		return field + " must be one of " + f.Param()
	}
	return "invalid " + field
}
