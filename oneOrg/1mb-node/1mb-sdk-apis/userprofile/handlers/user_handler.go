package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/muhammadtalha198/did-sdk-apis/apperrors"
	"github.com/muhammadtalha198/did-sdk-apis/userprofile/models"
	"github.com/muhammadtalha198/did-sdk-apis/userprofile/services"
	"github.com/muhammadtalha198/did-sdk-apis/utils"
)

// readRequiredProfileVersion parses ?version= for optimistic locking (same contract as UpdateUserProfile).
func readRequiredProfileVersion(c *gin.Context) (int, bool) {
	v := c.Query("version")
	if v == "" {
		utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "version query parameter is required"))
		return 0, false
	}
	expectedVersion, err := strconv.Atoi(v)
	if err != nil || expectedVersion <= 0 {
		utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "version must be a positive integer"))
		return 0, false
	}
	return expectedVersion, true
}

// RegisterUser godoc
// @Summary Register user
// @Description Register a DID user on blockchain.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body models.RegisterUserRequest true "Register payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/RegisterUser [post]
func RegisterUser() gin.HandlerFunc {

	return func(c *gin.Context) {

		var req models.RegisterUserRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}

		txID, err := services.RegisterUser(req)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}

		utils.SendSuccess(c, "User registered on blockchain", gin.H{
			"id":   req.ID,
			"did":  req.DID,
			"txId": txID,
		})
	}
}

// GetUser godoc
// @Summary Get user by DID
// @Description Retrieve a DID user from blockchain by DID.
// @Tags users
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/GetUser/{did} [get]
func GetUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}

		user, err := services.GetUser(did)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}

		utils.SendSuccess(c, "User retrieved from blockchain", user)
	}
}

// UpdateUserProfile godoc
// @Summary Update user profile
// @Description Update one or more DID profile sections for a user.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected version (must be positive integer)"
// @Param request body models.UpdateUserRequest true "Profile patch payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdateUserProfile/{did} [put]
func UpdateUserProfile() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}

		var patch models.UpdateUserRequest
		if err := c.ShouldBindJSON(&patch); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}

		v := c.Query("version")
		if v == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "version query parameter is required"))
			return
		}
		expectedVersion, err := strconv.Atoi(v)
		if err != nil || expectedVersion <= 0 {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "version must be a positive integer"))
			return
		}

		txID, err := services.UpdateUserProfile(did, patch, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}

		utils.SendSuccess(c, "User updated on blockchain", gin.H{
			"did":     did,
			"version": expectedVersion,
			"txId":    txID,
		})
	}
}

// DeleteUser godoc
// @Summary Delete user by DID
// @Description Delete a DID user from blockchain.
// @Tags users
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/DeleteUser/{did} [delete]
func DeleteUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}

		txID, err := services.DeleteUser(did)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}

		utils.SendSuccess(c, "User deleted from blockchain", gin.H{
			"did":  did,
			"txId": txID,
		})
	}
}

// UpdateBasicInfoByDID godoc
// @Summary Update basic info by DID
// @Description Replace the user's basic profile section by DID.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected profile version from GetUser"
// @Param request body models.BasicInfo true "Basic info payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdateBasicInfoByDID/{did} [put]
func UpdateBasicInfoByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req models.BasicInfo
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		expectedVersion, ok := readRequiredProfileVersion(c)
		if !ok {
			return
		}
		txID, err := services.UpdateBasicInfoByDID(did, req, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "BasicInfo updated on blockchain", gin.H{"did": did, "txId": txID})
	}
}

// UpdateResidenceInfoByDID godoc
// @Summary Update residence info by DID
// @Description Replace the user's residence info section by DID.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected profile version from GetUser"
// @Param request body models.ResidenceInfo true "Residence info payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdateResidenceInfoByDID/{did} [put]
func UpdateResidenceInfoByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req models.ResidenceInfo
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		expectedVersion, ok := readRequiredProfileVersion(c)
		if !ok {
			return
		}
		txID, err := services.UpdateResidenceInfoByDID(did, req, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "ResidenceInfo updated on blockchain", gin.H{"did": did, "txId": txID})
	}
}

// UpdateContactInfoByDID godoc
// @Summary Update contact info by DID
// @Description Replace the user's contact info section by DID.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected profile version from GetUser"
// @Param request body models.ContactInfo true "Contact info payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdateContactInfoByDID/{did} [put]
func UpdateContactInfoByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req models.ContactInfo
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		expectedVersion, ok := readRequiredProfileVersion(c)
		if !ok {
			return
		}
		txID, err := services.UpdateContactInfoByDID(did, req, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "ContactInfo updated on blockchain", gin.H{"did": did, "txId": txID})
	}
}

// UpdateEducationsByDID godoc
// @Summary Update educations by DID
// @Description Replace the user's educations section by DID.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected profile version from GetUser"
// @Param request body []models.Education true "Educations payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdateEducationsByDID/{did} [put]
func UpdateEducationsByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req []models.Education
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		expectedVersion, ok := readRequiredProfileVersion(c)
		if !ok {
			return
		}
		txID, err := services.UpdateEducationsByDID(did, req, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "Educations updated on blockchain", gin.H{"did": did, "txId": txID})
	}
}

// UpdateExperiencesByDID godoc
// @Summary Update experiences by DID
// @Description Replace the user's experiences section by DID.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected profile version from GetUser"
// @Param request body []models.Experience true "Experiences payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdateExperiencesByDID/{did} [put]
func UpdateExperiencesByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req []models.Experience
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		expectedVersion, ok := readRequiredProfileVersion(c)
		if !ok {
			return
		}
		txID, err := services.UpdateExperiencesByDID(did, req, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "Experiences updated on blockchain", gin.H{"did": did, "txId": txID})
	}
}

// UpdateCertificationsByDID godoc
// @Summary Update certifications by DID
// @Description Replace the user's certifications section by DID.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected profile version from GetUser"
// @Param request body []models.Certification true "Certifications payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdateCertificationsByDID/{did} [put]
func UpdateCertificationsByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req []models.Certification
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		expectedVersion, ok := readRequiredProfileVersion(c)
		if !ok {
			return
		}
		txID, err := services.UpdateCertificationsByDID(did, req, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "Certifications updated on blockchain", gin.H{"did": did, "txId": txID})
	}
}

// UpdateMembershipsByDID godoc
// @Summary Update memberships by DID
// @Description Replace the user's memberships section by DID.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected profile version from GetUser"
// @Param request body []models.Membership true "Memberships payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdateMembershipsByDID/{did} [put]
func UpdateMembershipsByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req []models.Membership
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		expectedVersion, ok := readRequiredProfileVersion(c)
		if !ok {
			return
		}
		txID, err := services.UpdateMembershipsByDID(did, req, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "Memberships updated on blockchain", gin.H{"did": did, "txId": txID})
	}
}

// UpdatePassportInfoByDID godoc
// @Summary Update passport info by DID
// @Description Replace the user's passport section by DID.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected profile version from GetUser"
// @Param request body models.Passport true "Passport payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdatePassportInfoByDID/{did} [put]
func UpdatePassportInfoByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req models.Passport
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		expectedVersion, ok := readRequiredProfileVersion(c)
		if !ok {
			return
		}
		txID, err := services.UpdatePassportInfoByDID(did, req, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "Passport info updated on blockchain", gin.H{"did": did, "txId": txID})
	}
}

// UpdateVisasByDID godoc
// @Summary Update visas by DID
// @Description Replace the user's visas section by DID.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected profile version from GetUser"
// @Param request body []models.Visa true "Visas payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdateVisasByDID/{did} [put]
func UpdateVisasByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req []models.Visa
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		expectedVersion, ok := readRequiredProfileVersion(c)
		if !ok {
			return
		}
		txID, err := services.UpdateVisasByDID(did, req, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "Visas updated on blockchain", gin.H{"did": did, "txId": txID})
	}
}

// UpdateForeignVisitsByDID godoc
// @Summary Update foreign visits by DID
// @Description Replace the user's foreign visits section by DID.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param version query int true "Expected profile version from GetUser"
// @Param request body []models.ForeignVisit true "Foreign visits payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/UpdateForeignVisitsByDID/{did} [put]
func UpdateForeignVisitsByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req []models.ForeignVisit
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		expectedVersion, ok := readRequiredProfileVersion(c)
		if !ok {
			return
		}
		txID, err := services.UpdateForeignVisitsByDID(did, req, expectedVersion)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "Foreign visits updated on blockchain", gin.H{"did": did, "txId": txID})
	}
}

// AddOrUpdateDocumentHashByDID godoc
// @Summary Add or update document hash by DID
// @Description Add or update one document hash entry for a DID user.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param request body models.DocumentHashUpsertRequest true "Document hash payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/AddOrUpdateDocumentHashByDID/{did} [put]
func AddOrUpdateDocumentHashByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		var req models.DocumentHashUpsertRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "Invalid request body: "+err.Error()))
			return
		}
		txID, err := services.AddOrUpdateDocumentHashByDID(did, req.DocumentID, req.DocumentHash)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "Document hash upserted on blockchain", gin.H{"did": did, "documentId": req.DocumentID, "txId": txID})
	}
}

// DeleteDocumentHashByDID godoc
// @Summary Delete document hash by document ID
// @Description Delete a single document hash entry (documentId key) for a DID user.
// @Tags users
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param documentId query string true "Document ID key to remove"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/DeleteDocumentHashByDID/{did} [delete]
func DeleteDocumentHashByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		documentID := c.Query("documentId")
		if documentID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "documentId query parameter is required"))
			return
		}
		txID, err := services.DeleteDocumentHashByDID(did, documentID)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "Document hash deleted from blockchain", gin.H{"did": did, "documentId": documentID, "txId": txID})
	}
}

// GetDocumentHashByDID godoc
// @Summary Get document hash by document ID
// @Description Retrieve a single document hash entry for a DID user.
// @Tags users
// @Produce json
// @Security ApiKeyAuth
// @Param did path string true "DID value"
// @Param documentId query string true "Document ID key to fetch"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/users/GetDocumentHashByDID/{did} [get]
func GetDocumentHashByDID() gin.HandlerFunc {
	return func(c *gin.Context) {
		did := c.Param("did")
		if did == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "did is required"))
			return
		}
		documentID := c.Query("documentId")
		if documentID == "" {
			utils.SendAppError(c, apperrors.New(apperrors.ErrorTypeValidation, http.StatusBadRequest, "documentId query parameter is required"))
			return
		}
		hash, err := services.GetDocumentHashByDID(did, documentID)
		if err != nil {
			utils.SendAppError(c, apperrors.DefaultFrom(err))
			return
		}
		utils.SendSuccess(c, "Document hash retrieved from blockchain", gin.H{"did": did, "documentId": documentID, "documentHash": hash})
	}
}
