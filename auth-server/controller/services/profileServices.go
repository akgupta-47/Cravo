package services

import (
	"context"
	"errors"
	"time"

	database "github.com/akgupta-47/auth-module/db"
	"github.com/akgupta-47/auth-module/helpers"
	models "github.com/akgupta-47/auth-module/models"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ErrNoFieldsToUpdate = errors.New("no fields to update")

func profiles() *mongo.Collection {
	return database.CravoDB.Collection("profile")
}

// FetchUserProfiles returns the user's addresses, default first. An empty list is not an error.
func FetchUserProfiles(c *fiber.Ctx, userID primitive.ObjectID) ([]*models.Profile, error) {
	profilesList := []*models.Profile{}
	opts := options.Find().SetSort(bson.D{{Key: "is_default", Value: -1}, {Key: "created_at", Value: 1}})

	cursor, err := profiles().Find(c.Context(), bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(c.Context())

	if err = cursor.All(c.Context(), &profilesList); err != nil {
		return nil, err
	}
	return profilesList, nil
}

// CreateNewProfile stores an address. Incomplete (temporary, location-only)
// profiles get an expiry so the TTL index removes them after two hours.
func CreateNewProfile(c *fiber.Ctx, tempProfile *models.Profile) (primitive.ObjectID, error) {
	now := time.Now().UTC()
	if tempProfile.ID.IsZero() {
		tempProfile.ID = primitive.NewObjectID()
	}
	tempProfile.CreatedAt = now
	tempProfile.UpdatedAt = now
	tempProfile.IsComplete = helpers.IsProfileComplete(tempProfile)

	if !tempProfile.IsComplete {
		expiry := now.Add(2 * time.Hour)
		tempProfile.ExpiresAt = &expiry
	}

	result, err := profiles().InsertOne(c.Context(), tempProfile)
	if err != nil {
		return primitive.NilObjectID, err
	}
	return result.InsertedID.(primitive.ObjectID), nil
}

// UpdateUserProfile applies the non-nil fields of updateData to one of the user's profiles.
func UpdateUserProfile(c *fiber.Ctx, updateData *models.Profile, profileID primitive.ObjectID, owner primitive.ObjectID) error {
	updateDoc := helpers.BuildUpdateDocument(&updateData)
	set, _ := updateDoc["$set"].(bson.M)
	if len(set) == 0 {
		return ErrNoFieldsToUpdate
	}
	// never let a body move the address to someone else
	delete(set, "user_id")
	set["updated_at"] = time.Now().UTC()

	result, err := profiles().UpdateOne(context.TODO(), bson.M{"_id": profileID, "user_id": owner}, updateDoc)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}
