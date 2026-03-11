package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"dev-vault-be/internal/auth/db"
	"dev-vault-be/pkg/dbutil"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
)

type AuthService struct {
	queries db.Querier
}

func NewAuthService(queries db.Querier) *AuthService {
	return &AuthService{queries: queries}
}

// UserProfile represents standardized user data from OAuth providers
type UserProfile struct {
	Email     string
	FirstName string
	LastName  string
	AvatarURL string
	GithubID  string
	GoogleID  string
}

// GetOAuthConfig returns the OAuth2 configuration for a specific provider
func (authService *AuthService) GetOAuthConfig(provider string) *oauth2.Config {
	switch provider {
	case "github":
		return &oauth2.Config{
			ClientID:     os.Getenv("GITHUB_CLIENT_ID"),
			ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
			RedirectURL:  os.Getenv("GITHUB_REDIRECT_URL"),
			Endpoint:     github.Endpoint,
			Scopes:       []string{"read:user", "user:email"},
		}
	case "google":
		return &oauth2.Config{
			ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
			ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
			RedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
			Endpoint:     google.Endpoint,
			Scopes:       []string{"https://www.googleapis.com/auth/userinfo.profile", "https://www.googleapis.com/auth/userinfo.email"},
		}
	default:
		return nil
	}
}

// SyncUser finds or creates a user based on OAuth profile data and returns a fresh API key
func (authService *AuthService) SyncUser(ctx context.Context, profile UserProfile) (db.User, string, error) {
	var user db.User
	var err error

	// 1. Try to find by GitHub ID
	if profile.GithubID != "" {
		user, err = authService.queries.FindUserByGithubID(ctx, pgtype.Text{String: profile.GithubID, Valid: true})
	} else if profile.GoogleID != "" {
		// 2. Try to find by Google ID
		user, err = authService.queries.FindUserByGoogleID(ctx, pgtype.Text{String: profile.GoogleID, Valid: true})
	}

	// 3. Fallback to Email search if not found by provider ID
	if err != nil && profile.Email != "" {
		user, err = authService.queries.FindUserByEmail(ctx, pgtype.Text{String: profile.Email, Valid: true})
	}

	// 4. Create new user if still not found
	if err != nil {
		slog.Info("Creating new user from OAuth profile", "email", profile.Email)
		user, err = authService.queries.CreateUser(ctx, db.CreateUserParams{
			Email:     pgtype.Text{String: profile.Email, Valid: profile.Email != ""},
			GithubID:  pgtype.Text{String: profile.GithubID, Valid: profile.GithubID != ""},
			GoogleID:  pgtype.Text{String: profile.GoogleID, Valid: profile.GoogleID != ""},
			FirstName: pgtype.Text{String: profile.FirstName, Valid: profile.FirstName != ""},
			LastName:  pgtype.Text{String: profile.LastName, Valid: profile.LastName != ""},
			AvatarUrl: pgtype.Text{String: profile.AvatarURL, Valid: profile.AvatarURL != ""},
		})
		if err != nil {
			return db.User{}, "", fmt.Errorf("failed to create user: %w", err)
		}
	} else {
		// 5. Update existing user's name/avatar if they changed
		slog.Info("Syncing existing user", "email", profile.Email)
		user, err = authService.queries.UpdateUser(ctx, db.UpdateUserParams{
			ID:        user.ID,
			FirstName: pgtype.Text{String: profile.FirstName, Valid: profile.FirstName != ""},
			LastName:  pgtype.Text{String: profile.LastName, Valid: profile.LastName != ""},
			AvatarUrl: pgtype.Text{String: profile.AvatarURL, Valid: profile.AvatarURL != ""},
		})
		if err != nil {
			slog.Error("Failed to update user profile during sync", slog.Any("error", err))
		}
	}

	// 6. Generate a fresh API key for this login
	apiKey, err := authService.GenerateAPIKey()
	if err != nil {
		return db.User{}, "", fmt.Errorf("failed to generate api key: %w", err)
	}

	apiKeyHash := authService.HashAPIKey(apiKey)
	prefix := apiKey[:12] // "vlt_" + 8 chars

	err = authService.queries.UpdateUserAPIKey(ctx, db.UpdateUserAPIKeyParams{
		ID:           user.ID,
		ApiKeyHash:   pgtype.Text{String: apiKeyHash, Valid: true},
		ApiKeyPrefix: pgtype.Text{String: prefix, Valid: true},
		ApiKeyName:   pgtype.Text{String: "Default Key", Valid: true},
	})
	if err != nil {
		return db.User{}, "", fmt.Errorf("failed to save api key: %w", err)
	}

	return user, apiKey, nil
}

// HashAPIKey returns a SHA256 hash of the API key
func (authService *AuthService) HashAPIKey(apiKey string) string {
	hash := sha256.Sum256([]byte(apiKey))
	return hex.EncodeToString(hash[:])
}

// GenerateAPIKey creates a secure random API key with a prefix
func (authService *AuthService) GenerateAPIKey() (string, error) {
	bytes := make([]byte, 24)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return fmt.Sprintf("vlt_%s", hex.EncodeToString(bytes)), nil
}

// VerifyAPIKey checks if an API key is valid and returns the associated user ID
func (authService *AuthService) VerifyAPIKey(ctx context.Context, apiKey string) (string, error) {
	apiKeyHash := authService.HashAPIKey(apiKey)

	user, err := authService.queries.FindUserByAPIKeyHash(ctx, pgtype.Text{
		String: apiKeyHash,
		Valid:  true,
	})
	if err != nil {
		return "", errors.New("invalid API key")
	}

	// Update last used timestamp (async)
	go func() {
		_ = authService.queries.UpdateUserAPIKeyLastUsed(context.Background(), user.ID)
	}()

	return dbutil.UUIDToString(user.ID), nil
}

// GetUserByID fetches a user by their UUID
func (authService *AuthService) GetUserByID(ctx context.Context, id string) (db.User, error) {
	// CONVERT ID STRING TO UUID
	uuid, err := dbutil.StringToUUID(id)
	if err != nil {
		return db.User{}, fmt.Errorf("invalid user id: %w", err)
	}

	user, err := authService.queries.FindUserByID(ctx, uuid)
	if err != nil {
		return db.User{}, fmt.Errorf("user not found: %w", err)
	}

	return user, nil
}
