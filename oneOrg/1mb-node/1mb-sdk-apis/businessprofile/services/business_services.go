package services

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/muhammadtalha198/did-sdk-apis/apperrors"
	"github.com/muhammadtalha198/did-sdk-apis/businessprofile/fabric"
	"github.com/muhammadtalha198/did-sdk-apis/businessprofile/models"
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

func validateBusinessIdentity(identity models.BusinessIdentity) error {
	if err := validateNonEmpty("businessIdentity.country", identity.Country, 128); err != nil {
		return err
	}
	if err := validateNonEmpty("businessIdentity.state", identity.State, 128); err != nil {
		return err
	}
	if err := validateNonEmpty("businessIdentity.city", identity.City, 128); err != nil {
		return err
	}
	if err := validateNonEmpty("businessIdentity.businessType", identity.BusinessType, 128); err != nil {
		return err
	}
	if err := validateNonEmpty("businessIdentity.businessName", identity.BusinessName, 256); err != nil {
		return err
	}
	if err := validateNonEmpty("businessIdentity.addressLine1", identity.AddressLine1, 256); err != nil {
		return err
	}
	if err := validateNonEmpty("businessIdentity.postalCode", identity.PostalCode, 32); err != nil {
		return err
	}
	// Optional fields with max length checks when provided.
	if logo := strings.TrimSpace(identity.BusinessLogo); logo != "" && len(logo) > 2048 {
		return fmt.Errorf("businessIdentity.businessLogo exceeds max length of %d", 2048)
	}
	if addr2 := strings.TrimSpace(identity.AddressLine2); addr2 != "" && len(addr2) > 256 {
		return fmt.Errorf("businessIdentity.addressLine2 exceeds max length of %d", 256)
	}
	return nil
}

func validateCategories(categories models.CategoriesSection) error {
	if err := validateNonEmpty("categories.businessIntroduction", categories.BusinessIntroduction, 1024); err != nil {
		return err
	}
	for _, category := range categories.SelectedCategories {
		if err := validateNonEmpty("categories.selectedCategories", category, 64); err != nil {
			return err
		}
		if len(category) > 64 {
			return fmt.Errorf("categories.selectedCategories exceeds max length of %d", 64)
		}
	}

	for _, subCategory := range categories.SelectedSubCategories {
		if err := validateNonEmpty("categories.selectedSubCategories", subCategory, 64); err != nil {
			return err
		}
		if len(subCategory) > 64 {
			return fmt.Errorf("categories.selectedSubCategories exceeds max length of %d", 64)
		}
	}
	return nil
}

func validateLegalRegistration(legalRegistration models.LegalRegistration) error {

	if err := validateNonEmpty("legalRegistration.registrationCertificateNo", legalRegistration.RegistrationCertificateNo, 128); err != nil {
		return err
	}
	if err := validateNonEmpty("legalRegistration.issueDate", legalRegistration.IssueDate, 128); err != nil {
		return err
	}
	if err := validateNonEmpty("legalRegistration.status", legalRegistration.Status, 128); err != nil {
		return err
	}
	if err := validateNonEmpty("legalRegistration.registrationCertificate", legalRegistration.RegistrationCertificate, 2048); err != nil {
		return err
	}
	return nil
}

func validateOwnershipControl(ownershipControl models.OwnerShareholder) error {

	if err := validateNonEmpty("ownershipControl.fullName", ownershipControl.FullName, 128); err != nil {
		return err
	}

	if err := validateNonEmpty("ownershipControl.cnicNumber", ownershipControl.CNICNumber, 128); err != nil {
		return err
	}

	if err := validateNonEmpty("ownershipControl.ownershipPct", ownershipControl.OwnershipPct, 128); err != nil {
		return err
	}

	if err := validateNonEmpty("ownershipControl.contactNumber", ownershipControl.ContactNumber, 128); err != nil {
		return err
	}

	if err := validateNonEmpty("ownershipControl.emailAddress", ownershipControl.EmailAddress, 256); err != nil {
		return err
	}

	return nil
}

func validateDocuments(documents models.AdditionalDocuments) error {

	if len(documents.Items) == 0 {
		return fmt.Errorf("documents.items is required")
	}

	for _, document := range documents.Items {
		if err := validateNonEmpty("documents.items.documentName", document.DocumentName, 128); err != nil {
			return err
		}
		if err := validateNonEmpty("documents.items.documentHash", document.DocumentHash, 512); err != nil {
			return err
		}
	}

	return nil
}

func ValidateBusinessProfile(businessProfile *models.BusinessProfile) error {

	if businessProfile == nil {
		return apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "businessProfile is required")
	}

	if err := validateNonEmpty("businessID", businessProfile.BusinessID, 128); err != nil {
		return apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateNonEmpty("userDID", businessProfile.UserDID, 256); err != nil {
		return apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateBusinessIdentity(businessProfile.BusinessIdentity); err != nil {
		return apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}

	if err := validateCategories(businessProfile.Categories); err != nil {
		return apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateLegalRegistration(businessProfile.LegalRegistration); err != nil {
		return apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}

	for _, ownershipControl := range businessProfile.OwnershipControl {
		if err := validateOwnershipControl(ownershipControl); err != nil {
			return apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
		}
	}

	if err := validateDocuments(businessProfile.Documents); err != nil {
		return apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}

	return nil
}

func GetBusinessProfile(businessID string, userDID string) (*models.BusinessProfile, error) {

	if err := validateNonEmpty("businessID", businessID, 128); err != nil {
		return nil, apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateNonEmpty("userDID", userDID, 256); err != nil {
		return nil, apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	return fabric.GetBusinessProfile(userDID, businessID)
}

func GetBusinessesByUserDID(userDID string) ([]models.BusinessProfile, error) {
	if err := validateNonEmpty("userDID", userDID, 256); err != nil {
		return nil, apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	return fabric.GetBusinessesByUserDID(userDID)
}

// CreateBusinessProfile validates the request and submits the create transaction.
func CreateBusinessProfile(businessProfile *models.BusinessProfile) (string, error) {
	if err := ValidateBusinessProfile(businessProfile); err != nil {
		return "", err
	}
	return fabric.CreateBusinessProfile(businessProfile)
}

// UpdateBusinessProfile validates the patch and the path identifiers, then submits the update.
// Path-supplied userDID / businessID are authoritative — if the body disagrees we reject before hitting Fabric.
func UpdateBusinessProfile(userDID string, businessID string, businessProfile *models.BusinessProfile, expectedVersion int) (string, error) {

	if err := validateNonEmpty("businessID", businessID, 128); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateNonEmpty("userDID", userDID, 256); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := ValidateBusinessProfile(businessProfile); err != nil {
		return "", err
	}
	if businessProfile.BusinessID != businessID {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "businessID in path does not match request body")
	}
	if businessProfile.UserDID != userDID {
		return "", apperrors.NewFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "userDID in path does not match request body")
	}
	return fabric.UpdateBusinessProfile(userDID, businessID, businessProfile, expectedVersion)

}

// DeleteBusinessProfile validates path identifiers and submits the delete transaction.
func DeleteBusinessProfile(userDID string, businessID string) (string, error) {
	if err := validateNonEmpty("businessID", businessID, 128); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	if err := validateNonEmpty("userDID", userDID, 256); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	return fabric.DeleteBusinessProfile(userDID, businessID)
}

// RepairUserBusinessIndex rebuilds the index for a user DID from ledger profile rows.
func RepairUserBusinessIndex(userDID string) (string, error) {
	if err := validateNonEmpty("userDID", userDID, 256); err != nil {
		return "", apperrors.WrapFrom(apperrors.ErrorTypeValidation, apperrors.ErrorFromService, http.StatusBadRequest, "", err)
	}
	return fabric.RepairUserBusinessIndex(userDID)
}
