package response

import "gobot/internal/models"

type AuthResponse struct {
	User  *models.User `json:"user"`
	Token string       `json:"token"`
}

