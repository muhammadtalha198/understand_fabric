package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/muhammadtalha198/did-sdk-apis/apperrors"
	"github.com/muhammadtalha198/did-sdk-apis/businessprofile/models"
	"github.com/muhammadtalha198/did-sdk-apis/businessprofile/services"
	"github.com/muhammadtalha198/did-sdk-apis/utils"
)

// CreateBusinessProfile godoc
// @Summary Create business profile
// @Description Create a business profile for a user DID.
// @Tags business-profiles
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.BusinessProfile true "Business profile payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/businessprofiles/CreateBusinessProfile [post]
func CreateBusinessProfile() gin.HandlerFunc {
	return func(c *gin.Context) {

		var businessProfile models.BusinessProfile

		if err := c.ShouldBindJSON(&businessProfile); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}

		txID, err := services.CreateBusinessProfile(&businessProfile)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}

		utils.SendSuccess(c, "Business profile created on blockchain", gin.H{
			"businessID": businessProfile.BusinessID,
			"userDID":    businessProfile.UserDID,
			"txId":       txID,
		})

	}
}

// GetBusinessProfile godoc
// @Summary Get business profile
// @Description Get a business profile by business ID and user DID.
// @Tags business-profiles
// @Produce json
// @Security ApiKeyAuth
// @Param businessID path string true "Business ID"
// @Param userDID path string true "User DID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/businessprofiles/GetBusinessProfile/{businessID}/{userDID} [get]
func GetBusinessProfile() gin.HandlerFunc {
	return func(c *gin.Context) {

		businessID := c.Param("businessID")
		if businessID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "businessID is required"))
			return
		}

		userDID := c.Param("userDID")
		if userDID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "userDID is required"))
			return
		}

		businessProfile, err := services.GetBusinessProfile(businessID, userDID)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}

		utils.SendSuccess(c, "Business profile retrieved from blockchain", businessProfile)
	}
}

// GetBusinessesByUserDID godoc
// @Summary List businesses by user DID
// @Description Get all business profiles associated with one user DID.
// @Tags business-profiles
// @Produce json
// @Security ApiKeyAuth
// @Param userDID path string true "User DID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/businessprofiles/GetBusinessesByUserDID/{userDID} [get]
func GetBusinessesByUserDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		userDID := c.Param("userDID")
		if userDID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "userDID is required"))
			return
		}

		businesses, err := services.GetBusinessesByUserDID(userDID)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}

		utils.SendSuccess(c, "Business profiles retrieved from blockchain", businesses)
	}
}

// UpdateBusinessProfile godoc
// @Summary Update business profile
// @Description Update a business profile by business ID and user DID.
// @Tags business-profiles
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param businessID path string true "Business ID"
// @Param userDID path string true "User DID"
// @Param request body models.BusinessProfile true "Business profile payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/businessprofiles/UpdateBusinessProfile/{businessID}/{userDID} [put]
func UpdateBusinessProfile() gin.HandlerFunc {
	return func(c *gin.Context) {
		businessID := c.Param("businessID")
		if businessID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "businessID is required"))
			return
		}

		userDID := c.Param("userDID")
		if userDID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "userDID is required"))
			return
		}

		var businessProfile models.BusinessProfile
		if err := c.ShouldBindJSON(&businessProfile); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}

		txID, err := services.UpdateBusinessProfile(userDID, businessID, &businessProfile, businessProfile.Version)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}

		utils.SendSuccess(c, "Business profile updated on blockchain", gin.H{
			"businessID": businessID,
			"userDID":    userDID,
			"version":    businessProfile.Version,
			"txId":       txID,
		})
	}
}

// DeleteBusinessProfile godoc
// @Summary Delete business profile
// @Description Delete a business profile by business ID and user DID.
// @Tags business-profiles
// @Produce json
// @Security ApiKeyAuth
// @Param businessID path string true "Business ID"
// @Param userDID path string true "User DID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/businessprofiles/DeleteBusinessProfile/{businessID}/{userDID} [delete]
func DeleteBusinessProfile() gin.HandlerFunc {
	return func(c *gin.Context) {

		businessID := c.Param("businessID")
		if businessID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "businessID is required"))
			return
		}

		userDID := c.Param("userDID")
		if userDID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "userDID is required"))
			return
		}

		txID, err := services.DeleteBusinessProfile(userDID, businessID)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}

		utils.SendSuccess(c, "Business profile deleted from blockchain", gin.H{
			"businessID": businessID,
			"userDID":    userDID,
			"txId":       txID,
		})
	}
}

// RepairUserBusinessIndex godoc
// @Summary Repair business index for user DID
// @Description Rebuilds UserBusinessIndex from actual profile records for the given user DID.
// @Tags business-profiles
// @Produce json
// @Security ApiKeyAuth
// @Param userDID path string true "User DID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/businessprofiles/RepairUserBusinessIndex/{userDID} [post]
func RepairUserBusinessIndex() gin.HandlerFunc {
	return func(c *gin.Context) {
		userDID := c.Param("userDID")
		if userDID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "userDID is required"))
			return
		}

		txID, err := services.RepairUserBusinessIndex(userDID)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}

		utils.SendSuccess(c, "User business index repair submitted", gin.H{
			"userDID": userDID,
			"txId":    txID,
		})
	}
}
