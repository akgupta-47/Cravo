package controller

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"strings"
	"time"

	database "github.com/akgupta-47/auth-module/db"
	models "github.com/akgupta-47/auth-module/models"
	"github.com/akgupta-47/auth-module/producer"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// Google sign in (authorization code flow).
//
//	GET /auth/google/login     -> redirect to Google with a random state cookie
//	GET /auth/google/callback  -> exchange the code, find or create the user,
//	                              set the same `auth` cookie as a password login
//	                              and send the browser back to the client.
//
// Needs GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET and GOOGLE_REDIRECT_URL
// (http://localhost:5000/auth/google/callback for local runs).

const stateCookie = "oauth_state"

func googleConfig() *oauth2.Config {
	redirect := os.Getenv("GOOGLE_REDIRECT_URL")
	if redirect == "" {
		redirect = "http://localhost:5000/auth/google/callback"
	}
	return &oauth2.Config{
		RedirectURL:  redirect,
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile"},
		Endpoint:     google.Endpoint,
	}
}

func clientURL() string {
	if u := os.Getenv("CLIENT_URL"); u != "" {
		return u
	}
	return "http://localhost:3000"
}

func backToClient(c *fiber.Ctx, errMsg string) error {
	target := clientURL() + "/"
	if errMsg != "" {
		target = clientURL() + "/login?error=" + url.QueryEscape(errMsg)
	}
	return c.Redirect(target, fiber.StatusTemporaryRedirect)
}

func HandleGoogleLogin(c *fiber.Ctx) error {
	cfg := googleConfig()
	if cfg.ClientID == "" {
		return backToClient(c, "Google sign in is not configured on this server")
	}

	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return backToClient(c, "could not start Google sign in")
	}
	state := hex.EncodeToString(b)
	c.Cookie(&fiber.Cookie{
		Name:     stateCookie,
		Value:    state,
		Path:     "/auth/google",
		HTTPOnly: true,
		SameSite: "Lax",
		Expires:  time.Now().Add(10 * time.Minute),
	})

	return c.Redirect(cfg.AuthCodeURL(state), fiber.StatusTemporaryRedirect)
}

type googleUser struct {
	Email      string `json:"email"`
	Name       string `json:"name"`
	GivenName  string `json:"given_name"`
	FamilyName string `json:"family_name"`
	Id         string `json:"id"`
}

func HandleGoogleCallback(c *fiber.Ctx) error {
	if c.Query("state") == "" || c.Query("state") != c.Cookies(stateCookie) {
		return backToClient(c, "sign in expired, please try again")
	}
	code := c.Query("code")
	if code == "" {
		return backToClient(c, "Google did not return a code")
	}

	cfg := googleConfig()
	token, err := cfg.Exchange(context.Background(), code)
	if err != nil {
		return backToClient(c, "token exchange failed")
	}

	resp, err := cfg.Client(context.Background(), token).Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return backToClient(c, "failed to fetch user info")
	}
	defer resp.Body.Close()

	var g googleUser
	if err := json.NewDecoder(resp.Body).Decode(&g); err != nil || g.Email == "" {
		return backToClient(c, "could not read your Google profile")
	}

	user, created, err := findOrCreateGoogleUser(c, &g)
	if err != nil {
		return backToClient(c, "could not sign you in")
	}
	if err := issueSession(c, user); err != nil {
		return backToClient(c, "could not sign token")
	}
	if created {
		producer.PublishUserCreated(user.User_id, *user.Email, *user.User_type)
	}
	return backToClient(c, "")
}

// findOrCreateGoogleUser links a Google account to an existing email, or makes a new USER.
func findOrCreateGoogleUser(c *fiber.Ctx, g *googleUser) (*models.User, bool, error) {
	col := database.GetUserCollection()
	email := strings.ToLower(g.Email)

	var existing models.User
	err := col.FindOne(c.Context(), bson.M{"email": email}).Decode(&existing)
	if err == nil {
		if existing.GoogleID == nil {
			_, _ = col.UpdateOne(c.Context(), bson.M{"user_id": existing.User_id},
				bson.M{"$set": bson.M{"google_id": g.Id, "updated_at": time.Now().UTC()}})
		}
		return &existing, false, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, false, err
	}

	first, last := g.GivenName, g.FamilyName
	if first == "" {
		parts := strings.SplitN(g.Name, " ", 2)
		first = parts[0]
		if len(parts) > 1 {
			last = parts[1]
		}
	}
	if last == "" {
		last = "-"
	}
	userType := "USER"
	now := time.Now().UTC()

	u := &models.User{
		ID:         primitive.NewObjectID(),
		First_name: &first,
		Last_name:  &last,
		Email:      &email,
		GoogleID:   &g.Id,
		User_type:  &userType,
		Created_at: now,
		Updated_at: now,
	}
	u.User_id = u.ID.Hex()
	if _, err := col.InsertOne(c.Context(), u); err != nil {
		return nil, false, err
	}
	return u, true, nil
}
