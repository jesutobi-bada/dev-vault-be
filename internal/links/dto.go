package links

import (
	"dev-vault-be/internal/links/db"
	"dev-vault-be/pkg/dbutil"
	"time"
)

// LinkResponseDTO represents link data sent to the client
type LinkResponseDTO struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// MapToLinkResponseDTO converts a database link to a response DTO
func MapToLinkResponseDTO(link db.Link) LinkResponseDTO {
	return LinkResponseDTO{
		ID:        dbutil.UUIDToString(link.ID),
		UserID:    dbutil.UUIDToString(link.UserID),
		URL:       link.Url, // This is a raw string in models.go
		Title:     dbutil.TextToString(link.Title),
		CreatedAt: link.CreatedAt.Time,
		UpdatedAt: link.UpdatedAt.Time,
	}
}
