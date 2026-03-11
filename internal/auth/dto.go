package auth

import (
	"dev-vault-be/internal/auth/db"
	"dev-vault-be/pkg/dbutil"
	"time"
)

// UserResponseDTO represents the user data sent to the client
type UserResponseDTO struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"firstName"`
	LastName  string    `json:"lastName"`
	AvatarURL string    `json:"avatarUrl"`
	ApiKey    string    `json:"apiKey,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// MapToUserResponseDTO converts a database user to a response DTO
func MapToUserResponseDTO(user db.User, apiKey string) UserResponseDTO {
	return UserResponseDTO{
		ID:        dbutil.UUIDToString(user.ID),
		Email:     dbutil.TextToString(user.Email),
		FirstName: dbutil.TextToString(user.FirstName),
		LastName:  dbutil.TextToString(user.LastName),
		AvatarURL: dbutil.TextToString(user.AvatarUrl),
		ApiKey:    apiKey,
		CreatedAt: user.CreatedAt.Time,
		UpdatedAt: user.UpdatedAt.Time,
	}
}
