package auth

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"dev-vault-be/pkg/response"

	"strings"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *AuthService
}

func NewAuthHandler(service *AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

// Login redirects the user to the OAuth provider's login page
func (handler *AuthHandler) Login(context *gin.Context) {
	provider := context.Param("provider")
	config := handler.service.GetOAuthConfig(provider)
	if config == nil {
		response.JSONError(context, http.StatusBadRequest, "Invalid provider", "Provider not supported")
		return
	}

	url := config.AuthCodeURL("state-token") // TODO: Use a secure random state
	context.Redirect(http.StatusTemporaryRedirect, url)
}

// OAuthCallback handles the callback from the OAuth provider
func (handler *AuthHandler) OAuthCallback(context *gin.Context) {
	provider := context.Param("provider")
	config := handler.service.GetOAuthConfig(provider)
	if config == nil {
		response.JSONError(context, http.StatusBadRequest, "Invalid provider", "Provider not supported")
		return
	}

	code := context.Query("code")
	if code == "" {
		response.JSONError(context, http.StatusBadRequest, "Missing code", "Authorization code is required")
		return
	}

	token, err := config.Exchange(context.Request.Context(), code)
	if err != nil {
		slog.Error("Failed to exchange token", slog.Any("error", err), "provider", provider)
		response.JSONError(context, http.StatusInternalServerError, "Auth failed", "Failed to exchange token")
		return
	}

	client := config.Client(context.Request.Context(), token)
	var profile UserProfile

	if provider == "github" {
		resp, err := client.Get("https://api.github.com/user")
		if err != nil {
			response.JSONError(context, http.StatusInternalServerError, "Auth failed", "Failed to get GitHub profile")
			return
		}
		defer resp.Body.Close()

		var ghUser struct {
			ID        int    `json:"id"`
			Email     string `json:"email"`
			Name      string `json:"name"`
			AvatarURL string `json:"avatar_url"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&ghUser); err != nil {
			response.JSONError(context, http.StatusInternalServerError, "Auth failed", "Failed to decode GitHub profile")
			return
		}

		// If email is private, fetch it from /user/emails
		if ghUser.Email == "" {
			emailResp, err := client.Get("https://api.github.com/user/emails")
			if err == nil {
				defer emailResp.Body.Close()
				var emails []struct {
					Email    string `json:"email"`
					Primary  bool   `json:"primary"`
					Verified bool   `json:"verified"`
				}
				if err := json.NewDecoder(emailResp.Body).Decode(&emails); err == nil {
					for _, e := range emails {
						if e.Primary {
							ghUser.Email = e.Email
							break
						}
					}
				}
			}
		}

		// Split name into first and last name
		names := strings.SplitN(ghUser.Name, " ", 2)
		firstName := names[0]
		lastName := ""
		if len(names) > 1 {
			lastName = names[1]
		}

		profile = UserProfile{
			Email:     ghUser.Email,
			FirstName: firstName,
			LastName:  lastName,
			AvatarURL: ghUser.AvatarURL,
			GithubID:  fmt.Sprintf("%d", ghUser.ID),
		}
	} else if provider == "google" {
		resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
		if err != nil {
			response.JSONError(context, http.StatusInternalServerError, "Auth failed", "Failed to get Google profile")
			return
		}
		defer resp.Body.Close()

		var gUser struct {
			ID         string `json:"id"`
			Email      string `json:"email"`
			GivenName  string `json:"given_name"`
			FamilyName string `json:"family_name"`
			Picture    string `json:"picture"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&gUser); err != nil {
			response.JSONError(context, http.StatusInternalServerError, "Auth failed", "Failed to decode Google profile")
			return
		}
		profile = UserProfile{
			Email:     gUser.Email,
			FirstName: gUser.GivenName,
			LastName:  gUser.FamilyName,
			AvatarURL: gUser.Picture,
			GoogleID:  gUser.ID,
		}
	}

	user, apiKey, err := handler.service.SyncUser(context.Request.Context(), profile)
	if err != nil {
		response.JSONError(context, http.StatusInternalServerError, "Sync failed", err.Error())
		return
	}

	response.JSONSuccess(context, http.StatusOK, "Login successful", MapToUserResponseDTO(user, apiKey))
}

// Handler to return user profile details
func (handler *AuthHandler) Profile(context *gin.Context) {
	userID, exists := context.Get("userID")
	if !exists {
		response.JSONError(context, http.StatusUnauthorized, "Unauthorized", "User ID not found in context")
		return
	}

	idStr, ok := userID.(string)
	if !ok {
		response.JSONError(context, http.StatusInternalServerError, "Internal Server Error", "Invalid user ID format in context")
		return
	}

	user, err := handler.service.GetUserByID(context.Request.Context(), idStr)
	if err != nil {
		response.JSONError(context, http.StatusNotFound, "User not found", err.Error())
		return
	}

	response.JSONSuccess(context, http.StatusOK, "Profile retrieved successfully", MapToUserResponseDTO(user, ""))
}
