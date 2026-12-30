package main

import (
	"log"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/go-chi/chi/v5"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"github.com/pact/core"
	subscription_plan_repository "github.com/pact/core/database/repository/subscription_plan"
	user_repository "github.com/pact/core/database/repository/user"
	"github.com/pact/core/middleware"
	"github.com/pact/src/mcp"
	"github.com/pact/src/payment"
	"github.com/pact/src/subscription_plan"
	"github.com/pact/src/user"
)

func main() {
	err := core.LoadEnvConfig()
	if err != nil {
		log.Fatalln(err)
	}

	bootstrap()

	router := chi.NewRouter()

	router.Use(middleware.Cors)

	studentRepository := user_repository.NewStub()
	userService := user.NewUserService(studentRepository)
	userRouter := user.NewUserRouter(
		userService,
	)
	subscriptionPlanRepository := subscription_plan_repository.NewStub()
	subscriptionPlanService := subscription_plan.NewSubscriptionPlanService(subscriptionPlanRepository)
	subscriptionPlanRouter := subscription_plan.NewSubscriptionPlanRouter(subscriptionPlanService)
	router.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware)
		router.Route("/payment", payment.PaymentRouter)
	})
	router.Route("/subscription-plan", subscriptionPlanRouter.Router)
	router.Route("/user", userRouter.Router)

	///////// MCP BEGIN

	metadata := &oauthex.ProtectedResourceMetadata{
		Resource: core.GetEnvConfig().MCPResourceURL(),
		AuthorizationServers: []string{
			core.GetEnvConfig().ClerkIssuer(),
		},
	}
	router.Handle(
		"/.well-known/oauth-protected-resource/mcp",
		mcpauth.ProtectedResourceMetadataHandler(metadata),
	)

	mcpServer := mcp.NewServer()
	mcpHandler := sdk.NewStreamableHTTPHandler(
		func(r *http.Request) *sdk.Server {
			return mcpServer
		},
		&sdk.StreamableHTTPOptions{
			DisableLocalhostProtection: true,
		},
	)
	cfg := core.GetEnvConfig()

	verifier := mcp.NewClerkTokenVerifier(
		cfg.ClerkSecretKey(),
		cfg.MCPResourceURL(),
		&http.Client{Timeout: 5 * time.Second},
	)

	allowlistedMCP := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenInfo := mcpauth.TokenInfoFromContext(r.Context())

		if tokenInfo == nil ||
			!slices.Contains(core.GetEnvConfig().MCPAllowlist(), tokenInfo.UserID) {
			http.Error(w, "access denied", http.StatusForbidden)
			return
		}

		if r.Host != "pact.gaudiot.com" {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}

		mcpHandler.ServeHTTP(w, r)
	})

	protectedMCP := mcpauth.RequireBearerToken(
		verifier,
		&mcpauth.RequireBearerTokenOptions{
			ResourceMetadataURL: "https://pact.gaudiot.com/.well-known/oauth-protected-resource/mcp",
		},
	)(allowlistedMCP)

	router.Handle("/mcp", protectedMCP)

	///////// MCP END

	port := os.Getenv("PORT")
	log.Printf("Server is running on port :%s\n", port)
	err = http.ListenAndServe(":"+port, router)
	if err != nil {
		log.Fatal(err.Error())
	}
}

func bootstrap() {
	cfg := core.GetEnvConfig()

	clerk.SetKey(cfg.ClerkSecretKey())
}
