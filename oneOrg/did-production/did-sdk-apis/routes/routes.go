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

// buildCORSConfig builds a cors.Config from env-driven settings.
// Wildcard origin "*" is incompatible with AllowCredentials=true; in that case we
// fall back to AllowOriginFunc that returns true for any origin while still emitting
// the requesting origin in the response header (browsers require an exact origin).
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

	wildcard := len(origins) == 1 && origins[0] == "*"
	if wildcard && cfg.AllowCredentials {
		// Browsers reject "*" with credentials; echo back any origin instead.
		cfg.AllowOriginFunc = func(string) bool { return true }
	} else {
		cfg.AllowOrigins = origins
	}
	return cfg
}

// SetupRoutes registers all API routes and returns the Gin engine
func SetupRoutes(hub *events.Hub) *gin.Engine {
	r := gin.Default()

	// CORS must be the first middleware so it runs before auth and route matching (OPTIONS preflights).
	r.Use(cors.New(buildCORSConfig()))

	h := userHandlers.Health()
	r.GET("/health", h)
	r.HEAD("/health", h) // probes often use HEAD (e.g. wget --spider)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	users := r.Group("/api/users")
	users.Use(middleware.RequireAPIKey())
	{
		// Handler names in the path so each route is self-describing (did = :did param).
		users.POST("/RegisterUser", userHandlers.RegisterUser())               // RegisterUser
		users.GET("/GetUser/:did", userHandlers.GetUser())                     // GetUser
		users.PUT("/UpdateUserProfile/:did", userHandlers.UpdateUserProfile()) // UpdateUserProfile
		users.PUT("/UpdateBasicInfoByDID/:did", userHandlers.UpdateBasicInfoByDID())
		users.PUT("/UpdateResidenceInfoByDID/:did", userHandlers.UpdateResidenceInfoByDID())
		users.PUT("/UpdateContactInfoByDID/:did", userHandlers.UpdateContactInfoByDID())
		users.PUT("/UpdateEducationsByDID/:did", userHandlers.UpdateEducationsByDID())
		users.PUT("/UpdateExperiencesByDID/:did", userHandlers.UpdateExperiencesByDID())
		users.PUT("/UpdateCertificationsByDID/:did", userHandlers.UpdateCertificationsByDID())
		users.PUT("/UpdateMembershipsByDID/:did", userHandlers.UpdateMembershipsByDID())
		users.PUT("/UpdatePassportInfoByDID/:did", userHandlers.UpdatePassportInfoByDID())
		users.PUT("/UpdateVisasByDID/:did", userHandlers.UpdateVisasByDID())
		users.PUT("/UpdateForeignVisitsByDID/:did", userHandlers.UpdateForeignVisitsByDID())
		users.GET("/GetDocumentHashByDID/:did", userHandlers.GetDocumentHashByDID())
		users.PUT("/AddOrUpdateDocumentHashByDID/:did", userHandlers.AddOrUpdateDocumentHashByDID())
		users.DELETE("/DeleteDocumentHashByDID/:did", userHandlers.DeleteDocumentHashByDID())
		users.DELETE("/DeleteUser/:did", userHandlers.DeleteUser()) // DeleteUser
	}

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
