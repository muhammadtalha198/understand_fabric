package services

import (
	"fmt"
	"net/http"
	"net/mail"
	"strings"

	"github.com/muhammadtalha198/did-sdk-apis/apperrors"
	"github.com/muhammadtalha198/did-sdk-apis/userprofile/fabric"
	"github.com/muhammadtalha198/did-sdk-apis/userprofile/models"
)

func validateNonEmpty(fieldName, value string, maxLen int) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fmt.Errorf("%s is required", fieldName)
	}
	if len(trimmed) > maxLen {
		return fmt.Errorf("%s exceeds max length of %d", fieldName, maxLen)
	}
	return nil
}

// RegisterUser validates required fields then submits to the chaincode.
func RegisterUser(req models.RegisterUserRequest) (string, error) {
	if err := validateNonEmpty("id", req.ID, 128); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateNonEmpty("did", req.DID, 256); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if !strings.HasPrefix(req.DID, "did:") {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did must start with did:")
	}
	if err := validateNonEmpty("userNameFirstName", req.FirstName, 128); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateNonEmpty("userNameLastName", req.LastName, 128); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateNonEmpty("email", req.Email, 254); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "email format is invalid")
	}
	if err := validateNonEmpty("phoneNumber", req.PhoneNumber, 20); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateNonEmpty("nationalId", req.NationalID, 64); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateNonEmpty("walletPublicKey", req.WalletPublicKey, 4096); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}

	return fabric.RegisterUser(req)
}

// GetUser reads a DID user from the ledger by DID.
func GetUser(did string) (*models.DIDUser, error) {
	if did == "" {
		return nil, apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}

	return fabric.GetUser(did)
}

// UpdateUserProfile submits a PATCH update for an existing DID user.
// expectedVersion should match the version the caller last read.
func UpdateUserProfile(did string, patch models.UpdateUserRequest, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion < 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "version must be zero or a positive integer")
	}
	if patch.BasicInfo == nil &&
		patch.ResidenceInfo == nil &&
		patch.ContactInfo == nil &&
		patch.Educations == nil &&
		patch.Experiences == nil &&
		patch.Certifications == nil &&
		patch.Memberships == nil &&
		patch.Passport == nil &&
		patch.Visas == nil &&
		patch.ForeignVisits == nil {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "at least one field must be provided")
	}

	return fabric.UpdateUserProfile(did, patch, expectedVersion)
}

// DeleteUser removes a DID user from the ledger's world state.
func DeleteUser(did string) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}

	return fabric.DeleteUser(did)
}

func UpdateBasicInfoByDID(did string, input models.BasicInfo, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	return fabric.UpdateBasicInfoByDID(did, input, expectedVersion)
}

func UpdateResidenceInfoByDID(did string, input models.ResidenceInfo, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	return fabric.UpdateResidenceInfoByDID(did, input, expectedVersion)
}

func UpdateContactInfoByDID(did string, input models.ContactInfo, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	return fabric.UpdateContactInfoByDID(did, input, expectedVersion)
}

func UpdateEducationsByDID(did string, input []models.Education, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	return fabric.UpdateEducationsByDID(did, input, expectedVersion)
}

func UpdateExperiencesByDID(did string, input []models.Experience, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	return fabric.UpdateExperiencesByDID(did, input, expectedVersion)
}

func UpdateCertificationsByDID(did string, input []models.Certification, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	return fabric.UpdateCertificationsByDID(did, input, expectedVersion)
}

func UpdateMembershipsByDID(did string, input []models.Membership, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	return fabric.UpdateMembershipsByDID(did, input, expectedVersion)
}

func UpdatePassportInfoByDID(did string, input models.Passport, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	return fabric.UpdatePassportInfoByDID(did, input, expectedVersion)
}

func UpdateVisasByDID(did string, input []models.Visa, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	return fabric.UpdateVisasByDID(did, input, expectedVersion)
}

func UpdateForeignVisitsByDID(did string, input []models.ForeignVisit, expectedVersion int) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if expectedVersion <= 0 {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "expectedVersion must be a positive integer")
	}
	return fabric.UpdateForeignVisitsByDID(did, input, expectedVersion)
}

func AddOrUpdateDocumentHashByDID(did string, documentID string, documentHash string) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if strings.TrimSpace(documentID) == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "documentId is required")
	}
	if strings.TrimSpace(documentHash) == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "documentHash is required")
	}
	return fabric.AddOrUpdateDocumentHashByDID(did, documentID, documentHash)
}

func DeleteDocumentHashByDID(did string, documentID string) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if strings.TrimSpace(documentID) == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "documentId is required")
	}
	return fabric.DeleteDocumentHashByDID(did, documentID)
}

func GetDocumentHashByDID(did string, documentID string) (string, error) {
	if did == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "did is required")
	}
	if strings.TrimSpace(documentID) == "" {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "documentId is required")
	}
	return fabric.GetDocumentHashByDID(did, documentID)
}
