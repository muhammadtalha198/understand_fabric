package routes

import (
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	businessHandlers "github.com/muhammadtalha198/did-sdk-apis/businessprofile/handlers"
	"github.com/muhammadtalha198/did-sdk-apis/config"
	"github.com/muhammadtalha198/did-sdk-apis/events"
	"github.com/muhammadtalha198/did-sdk-apis/middleware"
	userHandlers "github.com/muhammadtalha198/did-sdk-apis/userprofile/handlers"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func buildCORSConfig() cors.Config {
	origins := []string{}
	for _, o := range strings.Split(config.CORSAllowedOrigins, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			origins = append(origins, o)
		}
	}
	if len(origins) == 0 {
		origins = []string{"*"}
	}
	cfg := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", config.APIKeyHeader},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: config.CORSAllowCredentials,
		MaxAge:           12 * time.Hour,
	}
	if len(origins) == 1 && origins[0] == "*" && cfg.AllowCredentials {
		cfg.AllowOriginFunc = func(string) bool { return true }
	} else {
		cfg.AllowOrigins = origins
	}
	return cfg
}

// SetupRoutes — business profiles only (1MB consortium node).
func SetupRoutes(hub *events.Hub) *gin.Engine {
	r := gin.Default()
	r.Use(cors.New(buildCORSConfig()))

	h := userHandlers.Health()
	r.GET("/health", h)
	r.HEAD("/health", h)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	businessProfiles := r.Group("/api/businessprofiles")
	businessProfiles.Use(middleware.RequireAPIKey())
	{
		businessProfiles.POST("/CreateBusinessProfile", businessHandlers.CreateBusinessProfile())
		businessProfiles.GET("/GetBusinessProfile/:businessID/:userDID", businessHandlers.GetBusinessProfile())
		businessProfiles.GET("/GetBusinessesByUserDID/:userDID", businessHandlers.GetBusinessesByUserDID())
		businessProfiles.POST("/RepairUserBusinessIndex/:userDID", businessHandlers.RepairUserBusinessIndex())
		businessProfiles.PUT("/UpdateBusinessProfile/:businessID/:userDID", businessHandlers.UpdateBusinessProfile())
		businessProfiles.DELETE("/DeleteBusinessProfile/:businessID/:userDID", businessHandlers.DeleteBusinessProfile())
	}

	apiEvents := r.Group("/api/events")
	apiEvents.Use(middleware.RequireAPIKey())
	{
		apiEvents.GET("/WaitTxEvent/:txId", userHandlers.WaitTxEvent(hub))
	}

	return r
}
