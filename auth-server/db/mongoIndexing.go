package database

import (
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CreateIndexes is idempotent: CreateOne/CreateMany are no-ops when an
// identical index already exists.
func CreateIndexes(db *mongo.Database) error {
	ctx := context.Background()

	// users: one account per email, fast lookup by user_id
	if _, err := db.Collection("user").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "user_id", Value: 1}}, Options: options.Index().SetUnique(true)},
	}); err != nil {
		return fmt.Errorf("could not create user indexes: %v", err)
	}

	// profiles (addresses): list by user, and a TTL index so temporary
	// "current location" profiles disappear at expiresAt
	if _, err := db.Collection("profile").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "is_default", Value: 1}}},
		{Keys: bson.D{{Key: "expiresAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	}); err != nil {
		return fmt.Errorf("could not create profile indexes: %v", err)
	}

	log.Println("Mongo indexes ready")
	return nil
}
