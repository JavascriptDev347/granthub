package v1

import "time"

type TokenPairResponse struct {
	AccessToken          string    `json:"access_token" `
	RefreshToken         string    `json:"refresh_token" `
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
}
