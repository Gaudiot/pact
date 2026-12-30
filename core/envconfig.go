package core

import (
	"errors"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type apiKeys struct {
	resendAPIKey   string
	clerkSecretKey string
}

type values struct {
	mcpResourceUrl string
	clerkIssuer    string
}

type EnvConfig struct {
	apiKeys apiKeys
	values  values
}

var envConfigData EnvConfig

func GetEnvConfig() EnvConfig {
	return envConfigData
}

func LoadEnvConfig() error {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return err
	}

	keys, err := loadAPIKeysConfig()
	if err != nil {
		return err
	}

	values, err := loadEnvValuesConfig()
	if err != nil {
		return err
	}

	envConfigData = EnvConfig{
		apiKeys: keys,
		values:  values,
	}

	return nil
}

// MARK: - Load api keys

func loadAPIKeysConfig() (apiKeys, error) {
	resendAPIKey, ok := os.LookupEnv("RESEND_API_KEY")
	if !ok {
		return apiKeys{}, errors.New("RESEND_API_KEY is required.")
	}

	clerkSecretKey, ok := os.LookupEnv("CLERK_SECRET_KEY")
	if !ok {
		return apiKeys{}, errors.New("CLERK_SECRET_KEY is required.")
	}

	return apiKeys{
		resendAPIKey:   resendAPIKey,
		clerkSecretKey: clerkSecretKey,
	}, nil
}

// MARK: - Load env values

func loadEnvValuesConfig() (values, error) {
	mcpResourceUrl, ok := os.LookupEnv("MCP_RESOURCE_URL")
	if !ok {
		return values{}, errors.New("MCP_RESOURCE_URL is required.")
	}

	clerkIssuer, ok := os.LookupEnv("CLERK_ISSUER")
	if !ok {
		return values{}, errors.New("CLERK_ISSUER is required.")
	}

	return values{
		mcpResourceUrl: mcpResourceUrl,
		clerkIssuer:    clerkIssuer,
	}, nil
}

// MARK: - Read envs
func (ec EnvConfig) ResendAPIKey() string {
	return ec.apiKeys.resendAPIKey
}

func (ec EnvConfig) ClerkSecretKey() string {
	return ec.apiKeys.clerkSecretKey
}

func (ec EnvConfig) MCPResourceURL() string {
	return ec.values.mcpResourceUrl
}

func (ec EnvConfig) ClerkIssuer() string {
	return ec.values.clerkIssuer
}

func (ec EnvConfig) MCPAllowlist() []string {
	rawAllowlist := os.Getenv("MCP_ALLOWED_USER_IDS")
	var ids []string

	for id := range strings.SplitSeq(rawAllowlist, ",") {
		id = strings.TrimSpace(id)
		if id != "" {
			ids = append(ids, id)
		}
	}

	log.Println("Valid IDs: ", ids)

	return ids
}
