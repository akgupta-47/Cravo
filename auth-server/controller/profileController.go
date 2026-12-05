package controller

import (
	"errors"
	"time"

	"github.com/akgupta-47/auth-module/controller/services"
	helpers "github.com/akgupta-47/auth-module/helpers"
	models "github.com/akgupta-47/auth-module/models"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// A profile is a delivery address. All routes run behind Authenticate and
// act on the logged in user (the uid in the token is the Mongo user ObjectID).

func currentUserID(c *fiber.Ctx) (primitive.ObjectID, error) {
	uid, _ := c.Locals("uid").(string)
	return primitive.ObjectIDFromHex(uid)
}

// ComputeProfile finds the user's saved address closest to the given
// coordinates (within 150 m), or creates a temporary one for that spot.
// POST /api/v1/profile/nearest  {latitude, longitude}
func ComputeProfile(c *fiber.Ctx) error {
	const matchRadius = 150.0 // meters

	profileBody := new(models.Profile)
	if err := c.BodyParser(profileBody); err != nil {
		return errJSON(c, fiber.StatusBadRequest, err.Error())
	}

	userID, err := currentUserID(c)
	if err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "invalid user")
	}

	addresses, err := services.FetchUserProfiles(c, userID)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, err.Error())
	}
	if bestAddress := helpers.GetBestAddress(addresses, profileBody.Latitude, profileBody.Longitude, matchRadius); bestAddress != nil {
		return c.Status(fiber.StatusOK).JSON(bestAddress)
	}

	// No match found: create a temporary profile for this location
	newAddr := models.Profile{
		ID:         primitive.NewObjectID(),
		UserID:     &userID,
		Latitude:   profileBody.Latitude,
		Longitude:  profileBody.Longitude,
		Label:      "current_location",
		IsActive:   true,
		LoggedIn:   true,
		IsComplete: false,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	insertedId, err := services.CreateNewProfile(c, &newAddr)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, err.Error())
	}
	newAddr.ID = insertedId
	return c.Status(fiber.StatusOK).JSON(newAddr)
}

// GetMyProfiles lists the logged in user's addresses.
// GET /api/v1/profile/me
func GetMyProfiles(c *fiber.Ctx) error {
	userID, err := currentUserID(c)
	if err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "invalid user")
	}
	profiles, err := services.FetchUserProfiles(c, userID)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(profiles)
}

// GetAllUserProfiles lists another user's addresses (themselves or ADMIN).
// GET /api/v1/profile/user/:user_id
func GetAllUserProfiles(c *fiber.Ctx) error {
	userIDStr := c.Params("user_id")
	if err := helpers.MatchUserTypeToUid(c, userIDStr); err != nil {
		return errJSON(c, fiber.StatusForbidden, err.Error())
	}
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		return errJSON(c, fiber.StatusBadRequest, err.Error())
	}

	profiles, err := services.FetchUserProfiles(c, userID)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, err.Error())
	}
	return c.Status(fiber.StatusOK).JSON(profiles)
}

// CreateNewProfile saves an address for the logged in user.
// POST /api/v1/profile/new
func CreateNewProfile(c *fiber.Ctx) error {
	newProfileBody := new(models.Profile)
	if err := c.BodyParser(newProfileBody); err != nil {
		return errJSON(c, fiber.StatusBadRequest, err.Error())
	}

	userID, err := currentUserID(c)
	if err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "invalid user")
	}
	newProfileBody.ID = primitive.NilObjectID
	newProfileBody.UserID = &userID
	newProfileBody.LoggedIn = true
	newProfileBody.IsActive = true
	if newProfileBody.Label == "" {
		newProfileBody.Label = "Home"
	}

	insertedId, err := services.CreateNewProfile(c, newProfileBody)
	if err != nil {
		return errJSON(c, fiber.StatusInternalServerError, err.Error())
	}
	newProfileBody.ID = insertedId
	return c.Status(fiber.StatusCreated).JSON(newProfileBody)
}

// UpdateProfile edits one of the logged in user's addresses.
// PUT /api/v1/profile/update/:profile_id
func UpdateProfile(c *fiber.Ctx) error {
	profileID, err := primitive.ObjectIDFromHex(c.Params("profile_id"))
	if err != nil {
		return errJSON(c, fiber.StatusBadRequest, "invalid ID")
	}
	userID, err := currentUserID(c)
	if err != nil {
		return errJSON(c, fiber.StatusUnauthorized, "invalid user")
	}

	var updateData models.Profile
	if err := c.BodyParser(&updateData); err != nil {
		return errJSON(c, fiber.StatusBadRequest, "cannot parse JSON")
	}

	switch err := services.UpdateUserProfile(c, &updateData, profileID, userID); {
	case errors.Is(err, services.ErrNoFieldsToUpdate):
		return errJSON(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, mongo.ErrNoDocuments):
		return errJSON(c, fiber.StatusNotFound, "profile not found")
	case err != nil:
		return errJSON(c, fiber.StatusInternalServerError, "update failed")
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Profile updated"})
}
