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

// @title 1MB SDK APIs
// @version 1.0
// @description One Main Boulevard REST APIs — consortium node (business profiles on shared channel).
// @BasePath /
// @schemes http https
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
func main() {
	businessClient, err := connectsdk.NewClientWithRetry(
		config.CertPath, config.KeyPath,
		config.BusinessProfileChaincodeName, config.BusinessProfileContractName,
		60, 2*time.Second,
	)
	if err != nil {
		log.Fatalf("startup failed: unable to connect to Fabric: %v", err)
	}
	defer businessClient.Close()
	fmt.Println("✅ Connected to Fabric —", config.ChannelName, "/", config.BusinessProfileChaincodeName)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	hub := events.NewHub()
	if err := events.StartChaincodeEventListener(ctx, businessClient, hub, config.BusinessProfileChaincodeName); err != nil {
		log.Fatalf("startup failed: unable to start event listener: %v", err)
	}

	r := routes.SetupRoutes(hub)
	fmt.Println("🚀 Server running on http://localhost:" + config.Port)
	if err := r.Run(":" + config.Port); err != nil {
		log.Fatalf("startup failed: unable to start HTTP server: %v", err)
	}
}
