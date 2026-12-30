package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
)

const clerkVerifyURL = "https://api.clerk.com/v1/oauth_applications/access_tokens/verify"

type clerkTokenResponse struct {
	Subject    string   `json:"subject"`
	Audience   []string `json:"aud"`
	Scopes     []string `json:"scopes"`
	Expiration int64    `json:"expiration"`
	Expired    bool     `json:"expired"`
	Revoked    bool     `json:"revoked"`
}

func NewClerkTokenVerifier(
	clerkSecretKey string,
	expectedAudience string,
	client *http.Client,
) mcpauth.TokenVerifier {
	return func(
		ctx context.Context,
		token string,
		_ *http.Request,
	) (*mcpauth.TokenInfo, error) {
		if clerkSecretKey == "" || expectedAudience == "" || client == nil {
			return nil, errors.New("token verifier is not configured")
		}

		body, err := json.Marshal(map[string]string{
			"access_token": token,
		})
		if err != nil {
			return nil, errors.New("could not prepare token verification")
		}

		req, err := http.NewRequestWithContext(
			ctx,
			http.MethodPost,
			clerkVerifyURL,
			bytes.NewReader(body),
		)
		if err != nil {
			return nil, errors.New("could not prepare token verification")
		}

		req.Header.Set("Authorization", "Bearer "+clerkSecretKey)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return nil, errors.New("token verification service unavailable")
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusBadRequest ||
			resp.StatusCode == http.StatusNotFound {
			return nil, mcpauth.ErrInvalidToken
		}

		if resp.StatusCode != http.StatusOK {
			return nil, errors.New("token verification service failed")
		}

		var verified clerkTokenResponse
		err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&verified)
		if err != nil {
			return nil, errors.New("invalid token verification response")
		}

		if verified.Subject == "" ||
			verified.Expired ||
			verified.Revoked ||
			verified.Expiration <= 0 ||
			!slices.Contains(verified.Audience, expectedAudience) {
			return nil, mcpauth.ErrInvalidToken
		}

		expiresAt := time.Unix(verified.Expiration, 0)
		if !expiresAt.After(time.Now()) {
			return nil, mcpauth.ErrInvalidToken
		}

		return &mcpauth.TokenInfo{
			UserID:     verified.Subject,
			Scopes:     verified.Scopes,
			Expiration: expiresAt,
		}, nil
	}
}
