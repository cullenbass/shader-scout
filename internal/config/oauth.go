package config

import (
	"time"
)

// OAuthTokenResponse matches Bungie's token endpoint response.
type OAuthTokenResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int    `json:"expires_in"`
	RefreshExpiresIn int    `json:"refresh_expires_in"`
	MembershipID     uint64 `json:"MembershipId"`
	TokenType        string `json:"token_type"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// SaveOAuthTokens updates the Config with OAuth token values from the response
// and persists the updated config to disk.
func SaveOAuthTokens(path string, cfg *Config, tokenResponse *OAuthTokenResponse) error {
	cfg.Bungie.OAuthAccessToken = tokenResponse.AccessToken
	cfg.Bungie.OAuthRefreshToken = tokenResponse.RefreshToken
	cfg.Bungie.OAuthTokenExpiresAt = time.Now().Unix() + int64(tokenResponse.ExpiresIn)
	cfg.Bungie.MembershipID = tokenResponse.MembershipID

	return Save(path, cfg)
}
