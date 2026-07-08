package businessprofile

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

const maxBusinessLogoBytes = 2048

func isHexString(s string) bool {
	for _, r := range s {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
			continue
		}
		return false
	}
	return true
}

// validateBusinessLogoRef ensures the logo field is a URL, IPFS reference, or hash — not an inline data/blob payload.
func validateBusinessLogoRef(logo string) error {
	if len(logo) > maxBusinessLogoBytes {
		return fmt.Errorf("businessIdentity.businessLogo exceeds max length (%d bytes); store a URL, IPFS CID, or hash only", maxBusinessLogoBytes)
	}
	lower := strings.ToLower(logo)
	if strings.HasPrefix(lower, "data:") {
		return fmt.Errorf("businessIdentity.businessLogo must not be a data URL or embedded binary; use https URL, ipfs://, or a content hash")
	}
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return nil
	}
	if strings.HasPrefix(lower, "ipfs://") || strings.HasPrefix(lower, "ipns://") {
		return nil
	}
	if len(logo) >= 32 && len(logo) <= 128 && isHexString(logo) {
		return nil
	}
	if strings.HasPrefix(logo, "Qm") && len(logo) >= 46 && len(logo) <= 128 {
		return nil
	}
	if strings.HasPrefix(lower, "baf") && len(logo) >= 50 && len(logo) <= 128 {
		return nil
	}
	return fmt.Errorf("businessIdentity.businessLogo must be an https URL, ipfs/ipns URI, hex content hash (32–128 chars), or an IPFS CID")
}

func unmarshalBusinessProfile(businessProfileJSON string) (*BusinessProfile, error) {

	var businessProfile BusinessProfile
	if err := json.Unmarshal([]byte(businessProfileJSON), &businessProfile); err != nil {
		return nil, fmt.Errorf("failed to unmarshal businessProfileJSON: %w", err)
	}
	return &businessProfile, nil
}

func trimBusinessProfile(businessProfile *BusinessProfile) {
	businessProfile.BusinessID = strings.TrimSpace(businessProfile.BusinessID)
	businessProfile.UserDID = strings.TrimSpace(businessProfile.UserDID)
	businessProfile.BusinessIdentity.Country = strings.TrimSpace(businessProfile.BusinessIdentity.Country)
	businessProfile.BusinessIdentity.State = strings.TrimSpace(businessProfile.BusinessIdentity.State)
	businessProfile.BusinessIdentity.City = strings.TrimSpace(businessProfile.BusinessIdentity.City)
	businessProfile.BusinessIdentity.BusinessType = strings.TrimSpace(businessProfile.BusinessIdentity.BusinessType)
	businessProfile.BusinessIdentity.BusinessName = strings.TrimSpace(businessProfile.BusinessIdentity.BusinessName)
	businessProfile.BusinessIdentity.BusinessLogo = strings.TrimSpace(businessProfile.BusinessIdentity.BusinessLogo)
	businessProfile.BusinessIdentity.AddressLine1 = strings.TrimSpace(businessProfile.BusinessIdentity.AddressLine1)
	businessProfile.BusinessIdentity.AddressLine2 = strings.TrimSpace(businessProfile.BusinessIdentity.AddressLine2)
	businessProfile.BusinessIdentity.PostalCode = strings.TrimSpace(businessProfile.BusinessIdentity.PostalCode)
	businessProfile.BusinessIdentity.OfficeType = strings.TrimSpace(businessProfile.BusinessIdentity.OfficeType)
	businessProfile.BusinessIdentity.Coordinates = strings.TrimSpace(businessProfile.BusinessIdentity.Coordinates)
	businessProfile.Categories.BusinessIntroduction = strings.TrimSpace(businessProfile.Categories.BusinessIntroduction)
	businessProfile.Categories.SelectedCategories = trimStringSlice(businessProfile.Categories.SelectedCategories)
	businessProfile.Categories.SelectedSubCategories = trimStringSlice(businessProfile.Categories.SelectedSubCategories)
	businessProfile.LegalRegistration.RegistrationCertificateNo = strings.TrimSpace(businessProfile.LegalRegistration.RegistrationCertificateNo)
	businessProfile.LegalRegistration.IssueDate = strings.TrimSpace(businessProfile.LegalRegistration.IssueDate)
	businessProfile.LegalRegistration.Status = strings.TrimSpace(businessProfile.LegalRegistration.Status)
	businessProfile.LegalRegistration.RegistrationCertificate = strings.TrimSpace(businessProfile.LegalRegistration.RegistrationCertificate)
	for i := range businessProfile.OwnershipControl {
		businessProfile.OwnershipControl[i].FullName = strings.TrimSpace(businessProfile.OwnershipControl[i].FullName)
		businessProfile.OwnershipControl[i].CNICNumber = strings.TrimSpace(businessProfile.OwnershipControl[i].CNICNumber)
		businessProfile.OwnershipControl[i].OwnershipPct = strings.TrimSpace(businessProfile.OwnershipControl[i].OwnershipPct)
		businessProfile.OwnershipControl[i].ContactNumber = strings.TrimSpace(businessProfile.OwnershipControl[i].ContactNumber)
		businessProfile.OwnershipControl[i].EmailAddress = strings.ToLower(strings.TrimSpace(businessProfile.OwnershipControl[i].EmailAddress))
	}
}

func validateBusinessProfile(businessProfile *BusinessProfile) error {

	if businessProfile.BusinessID == "" {
		return fmt.Errorf("businessID is required")
	}

	if businessProfile.UserDID == "" {
		return fmt.Errorf("userDID is required")
	}

	if businessProfile.BusinessIdentity.Country == "" {
		return fmt.Errorf("businessIdentity.Country is required")
	}

	if businessProfile.BusinessIdentity.State == "" {
		return fmt.Errorf("businessIdentity.State is required")
	}

	if businessProfile.BusinessIdentity.City == "" {
		return fmt.Errorf("businessIdentity.City is required")
	}
	if businessProfile.BusinessIdentity.BusinessType == "" {
		return fmt.Errorf("businessIdentity.businessType is required")
	}
	if businessProfile.BusinessIdentity.BusinessName == "" {
		return fmt.Errorf("businessIdentity.businessName is required")
	}
	if businessProfile.BusinessIdentity.BusinessLogo == "" {
		return fmt.Errorf("businessIdentity.businessLogo is required")
	}
	if err := validateBusinessLogoRef(businessProfile.BusinessIdentity.BusinessLogo); err != nil {
		return err
	}
	if businessProfile.BusinessIdentity.AddressLine1 == "" {
		return fmt.Errorf("businessIdentity.addressLine1 is required")
	}
	if businessProfile.BusinessIdentity.OfficeType == "" {
		return fmt.Errorf("businessIdentity.officeType is required")
	}
	if businessProfile.BusinessIdentity.Coordinates == "" {
		return fmt.Errorf("businessIdentity.coordinates is required")
	}

	if businessProfile.Categories.BusinessIntroduction == "" {
		return fmt.Errorf("categories.businessIntroduction is required")
	}
	if len(businessProfile.Categories.SelectedCategories) == 0 {
		return fmt.Errorf("categories.selectedCategories is required")
	}
	if len(businessProfile.Categories.SelectedSubCategories) == 0 {
		return fmt.Errorf("categories.selectedSubCategories is required")
	}
	if businessProfile.LegalRegistration.RegistrationCertificateNo == "" {
		return fmt.Errorf("legalRegistration.registrationCertificateNo is required")
	}
	if businessProfile.LegalRegistration.IssueDate == "" {
		return fmt.Errorf("legalRegistration.issueDate is required")
	}
	if businessProfile.LegalRegistration.Status == "" {
		return fmt.Errorf("legalRegistration.status is required")
	}
	if businessProfile.LegalRegistration.RegistrationCertificate == "" {
		return fmt.Errorf("legalRegistration.registrationCertificate is required")
	}

	if len(businessProfile.OwnershipControl) == 0 {
		return fmt.Errorf("ownershipControl is required")
	}
	for _, owner := range businessProfile.OwnershipControl {
		if owner.FullName == "" {
			return fmt.Errorf("ownershipControl.fullName is required")
		}
		if owner.CNICNumber == "" {
			return fmt.Errorf("ownershipControl.cnicNumber is required")
		}
		if owner.OwnershipPct == "" {
			return fmt.Errorf("ownershipControl.ownershipPct is required")
		}
		if owner.ContactNumber == "" {
			return fmt.Errorf("ownershipControl.contactNumber is required")
		}
	}
	if len(businessProfile.Documents.Items) == 0 {
		return fmt.Errorf("documents is required")
	}
	for _, document := range businessProfile.Documents.Items {
		if document.DocumentName == "" {
			return fmt.Errorf("documents.items.documentName is required")
		}
		if document.DocumentHash == "" {
			return fmt.Errorf("documents.items.documentHash is required")
		}
	}

	return nil
}

func trimStringSlice(values []string) []string {
	if len(values) == 0 {
		return values
	}

	trimmed := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" {
			trimmed = append(trimmed, v)
		}
	}
	return trimmed
}

func businessAlreadyExists(ctx contractapi.TransactionContextInterface, compositeKey string) (bool, error) {
	existing, err := ctx.GetStub().GetState(compositeKey)
	if err != nil {
		return false, fmt.Errorf("failed to read ledger: %w", err)
	}
	return existing != nil, nil
}

func addBusinessInfo(ctx contractapi.TransactionContextInterface, compositeKey string, businessProfile *BusinessProfile) error {

	now, err := getTxTimestamp(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx timestamp: %w", err)
	}

	businessProfile.DocType = docTypeBusinessProfile
	businessProfile.CreatedAt = now
	businessProfile.UpdatedAt = now
	businessProfile.Version = 1

	return nil
}

// Delete from ledger
func deleteFromLedger(ctx contractapi.TransactionContextInterface, compositeKey string) error {
	err := ctx.GetStub().DelState(compositeKey)
	if err != nil {
		return fmt.Errorf("failed to delete from ledger: %w", err)
	}
	return nil
}

func updateBusinessProfileInfo(ctx contractapi.TransactionContextInterface, businessProfile *BusinessProfile) error {
	now, err := getTxTimestamp(ctx)
	if err != nil {
		return fmt.Errorf("failed to get tx timestamp: %w", err)
	}

	businessProfile.UpdatedAt = now
	businessProfile.Version++
	return nil
}
