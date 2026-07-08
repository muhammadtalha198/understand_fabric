package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/muhammadtalha198/did-sdk-apis/config"
	connectsdk "github.com/muhammadtalha198/did-sdk-apis/connect-sdk"
	_ "github.com/muhammadtalha198/did-sdk-apis/docs"
	"github.com/muhammadtalha198/did-sdk-apis/events"
	"github.com/muhammadtalha198/did-sdk-apis/routes"
)

// @title DID SDK APIs
// @version 1.0
// @description DID platform REST APIs backed by Hyperledger Fabric.
// @BasePath /
// @schemes http https
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
func main() {

	// Step 1 — connect to Fabric for the user-profile chaincode (retry: peer gRPC may not be ready immediately after compose up).
	userClient, err := connectsdk.NewClientWithRetry(config.CertPath, config.KeyPath, config.UserProfileChaincodeName, config.UserProfileContractName, 60, 2*time.Second)
	if err != nil {
		log.Fatalf("startup failed: unable to connect to Fabric (user chaincode): %v", err)
	}
	defer userClient.Close()
	fmt.Println("✅ Connected to Fabric (user) —", config.ChannelName, "/", config.UserProfileChaincodeName)

	// Step 1b — connect for business-profile chaincode so its events feed the same hub.
	businessClient, err := connectsdk.NewClientWithRetry(config.CertPath, config.KeyPath, config.BusinessProfileChaincodeName, config.BusinessProfileContractName, 60, 2*time.Second)
	if err != nil {
		log.Fatalf("startup failed: unable to connect to Fabric (business chaincode): %v", err)
	}
	defer businessClient.Close()
	fmt.Println("✅ Connected to Fabric (business) —", config.ChannelName, "/", config.BusinessProfileChaincodeName)

	// Step 2 — start chaincode event listeners for both chaincodes on a shared hub.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	hub := events.NewHub()
	if err := events.StartChaincodeEventListener(ctx, userClient, hub, config.UserProfileChaincodeName); err != nil {
		log.Fatalf("startup failed: unable to start user event listener: %v", err)
	}
	if err := events.StartChaincodeEventListener(ctx, businessClient, hub, config.BusinessProfileChaincodeName); err != nil {
		log.Fatalf("startup failed: unable to start business event listener: %v", err)
	}

	// Step 3 — start Gin server with all routes
	r := routes.SetupRoutes(hub)

	fmt.Println("🚀 Server running on http://localhost:" + config.Port)
	if err := r.Run(":" + config.Port); err != nil {
		log.Fatalf("startup failed: unable to start HTTP server: %v", err)
	}
}
