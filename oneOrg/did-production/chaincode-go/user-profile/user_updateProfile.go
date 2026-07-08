package chaincode

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

func (c *DIDContract) updateUserProfileByDID(ctx contractapi.TransactionContextInterface, did string, profileJSON string, expectedVersion int) error {
	return c.updateUserProfileByDIDWithEvent(ctx, did, profileJSON, expectedVersion, eventUpdateUserProfile)
}

func (c *DIDContract) updateUserProfileByDIDWithEvent(ctx contractapi.TransactionContextInterface, did string, profileJSON string, expectedVersion int, eventName string) error {
	
	did = strings.TrimSpace(did)

	if did == "" {
		return fmt.Errorf("did cannot be empty")
	}

	if strings.TrimSpace(profileJSON) == "" {
		return fmt.Errorf("profileJSON JSON cannot be empty")
	}

	if err := c.verifydidOrg(ctx); err != nil {
		return err
	}

	compositeKey, err := c.createCompositeKey(ctx, did)
	if err != nil {
		return fmt.Errorf("failed to create composite key: %w", err)
	}

	user, err := getUserFromLedger(ctx, compositeKey, did)
	if err != nil {
		return err
	}

	if expectedVersion > 0 && user.Version != expectedVersion {
		return fmt.Errorf("version conflict: you read version %d but ledger has version %d — re-read and retry", expectedVersion, user.Version)
	}

	updatedUser, err := updateUser(ctx, compositeKey, user, profileJSON)
	if err != nil {
		return err
	}

	changedFields := make([]string, 0, len(updatedUser))
	for field := range updatedUser {
		changedFields = append(changedFields, field)
	}
	sort.Strings(changedFields)

	if err := emitEvent(ctx, eventName, map[string]interface{}{
		"id":            user.ID,
		"changedFields": changedFields,
	}); err != nil {
		return err
	}

	return nil
}

func updateUser(ctx contractapi.TransactionContextInterface, compositeKey string, user *DIDUser, profileJSON string) (map[string]interface{}, error) {

	var updated map[string]interface{}

	if err := json.Unmarshal([]byte(profileJSON), &updated); err != nil {
		return nil, fmt.Errorf("invalid profileJSON JSON: %w", err)
	}
	if len(updated) == 0 {
		return nil, fmt.Errorf("at least one field must be provided to update")
	}

	if val, ok := updated["basicInfo"]; ok {
		if err := storeBasicInfo(user, val); err != nil {
			return nil, err
		}
	}
	if val, ok := updated["residenceInfo"]; ok {
		if err := storeResidenceInfo(user, val); err != nil {
			return nil, err
		}
	}
	if val, ok := updated["contactInfo"]; ok {
		if err := storeContactInfo(user, val); err != nil {
			return nil, err
		}
	}
	if val, ok := updated["educations"]; ok {
		if err := DecodeJson(val, &user.Educations); err != nil {
			return nil, fmt.Errorf("educations: %w", err)
		}
	}
	if val, ok := updated["experiences"]; ok {
		if err := DecodeJson(val, &user.Experiences); err != nil {
			return nil, fmt.Errorf("experiences: %w", err)
		}
	}
	if val, ok := updated["certifications"]; ok {
		if err := DecodeJson(val, &user.Certifications); err != nil {
			return nil, fmt.Errorf("certifications: %w", err)
		}
	}
	if val, ok := updated["memberships"]; ok {
		if err := DecodeJson(val, &user.Memberships); err != nil {
			return nil, fmt.Errorf("memberships: %w", err)
		}
	}
	if val, ok := updated["passport"]; ok {
		if err := storePassportInfo(user, val); err != nil {
			return nil, err
		}
	}
	if val, ok := updated["visas"]; ok {
		if err := DecodeJson(val, &user.Visas); err != nil {
			return nil, fmt.Errorf("visas: %w", err)
		}
	}
	if val, ok := updated["foreignVisits"]; ok {
		if err := DecodeJson(val, &user.ForeignVisits); err != nil {
			return nil, fmt.Errorf("foreignVisits: %w", err)
		}
	}

	if err := validateCoreIdentityFields(*user); err != nil {
		return nil, err
	}

	now, err := getTxTimestamp(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tx timestamp: %w", err)
	}
	user.UpdatedAt = now
	user.Version++

	if err := addToLedger(ctx, compositeKey, user); err != nil {
		return nil, fmt.Errorf("failed to add to ledger: %w", err)
	}
	return updated, nil
}

func DecodeJson[T any](val interface{}, dest *T) error {
	raw, err := json.Marshal(val)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dest)
}

type basicInfoInput struct {
	FirstName         *string `json:"firstName"`
	MiddleName        *string `json:"middleName"`
	LastName          *string `json:"lastName"`
	Suffix            *string `json:"suffix"`
	FatherHusbandName *string `json:"fatherHusbandName"`
	PlaceOfBirth      *string `json:"placeOfBirth"`
	DateOfBirth       *string `json:"dateOfBirth"`
	Gender            *string `json:"gender"`
	MaritalStatus     *string `json:"maritalStatus"`
	Nationality       *string `json:"nationality"`
	NationalID        *string `json:"nationalId"`
}

type residenceInfoInput struct {
	CurrentCountry   *string `json:"currentCountry"`
	CurrentState     *string `json:"currentState"`
	CurrentCity      *string `json:"currentCity"`
	CurrentAddress   *string `json:"currentAddress"`
	PermanentCountry *string `json:"permanentCountry"`
	PermanentState   *string `json:"permanentState"`
	PermanentCity    *string `json:"permanentCity"`
	PermanentAddress *string `json:"permanentAddress"`
}

type contactInfoInput struct {
	PhoneNumbers *[]string `json:"phoneNumbers"`
	Websites     *[]string `json:"websites"`
	Emails       *[]string `json:"emails"`
}

type passportInfoInput struct {
	PassportNumber *string `json:"passportNumber"`
	Type           *string `json:"type"`
	Nationality    *string `json:"nationality"`
	IssuingCountry *string `json:"issuingCountry"`
	IssuingDate    *string `json:"issuingDate"`
	ExpiryDate     *string `json:"expiryDate"`
	Valid          *bool   `json:"valid"`
}

func storeBasicInfo(user *DIDUser, val interface{}) error {

	var p basicInfoInput

	if err := DecodeJson(val, &p); err != nil {
		return fmt.Errorf("basicInfo: %w", err)
	}
	if p.FirstName != nil {
		user.BasicInfo.FirstName = strings.TrimSpace(*p.FirstName)
	}
	if p.MiddleName != nil {
		user.BasicInfo.MiddleName = strings.TrimSpace(*p.MiddleName)
	}
	if p.LastName != nil {
		user.BasicInfo.LastName = strings.TrimSpace(*p.LastName)
	}
	if p.Suffix != nil {
		user.BasicInfo.Suffix = strings.TrimSpace(*p.Suffix)
	}
	if p.FatherHusbandName != nil {
		user.BasicInfo.FatherHusbandName = strings.TrimSpace(*p.FatherHusbandName)
	}
	if p.PlaceOfBirth != nil {
		user.BasicInfo.PlaceOfBirth = strings.TrimSpace(*p.PlaceOfBirth)
	}
	if p.DateOfBirth != nil {
		user.BasicInfo.DateOfBirth = strings.TrimSpace(*p.DateOfBirth)
	}
	if p.Gender != nil {
		user.BasicInfo.Gender = strings.TrimSpace(*p.Gender)
	}
	if p.MaritalStatus != nil {
		user.BasicInfo.MaritalStatus = strings.TrimSpace(*p.MaritalStatus)
	}
	if p.Nationality != nil {
		user.BasicInfo.Nationality = strings.TrimSpace(*p.Nationality)
	}
	if p.NationalID != nil {
		user.BasicInfo.NationalID = strings.TrimSpace(*p.NationalID)
	}
	return nil
}

func storeResidenceInfo(user *DIDUser, val interface{}) error {

	var p residenceInfoInput

	if err := DecodeJson(val, &p); err != nil {
		return fmt.Errorf("residenceInfo: %w", err)
	}
	if p.CurrentCountry != nil {
		user.ResidenceInfo.CurrentCountry = strings.TrimSpace(*p.CurrentCountry)
	}
	if p.CurrentState != nil {
		user.ResidenceInfo.CurrentState = strings.TrimSpace(*p.CurrentState)
	}
	if p.CurrentCity != nil {
		user.ResidenceInfo.CurrentCity = strings.TrimSpace(*p.CurrentCity)
	}
	if p.CurrentAddress != nil {
		user.ResidenceInfo.CurrentAddress = strings.TrimSpace(*p.CurrentAddress)
	}
	if p.PermanentCountry != nil {
		user.ResidenceInfo.PermanentCountry = strings.TrimSpace(*p.PermanentCountry)
	}
	if p.PermanentState != nil {
		user.ResidenceInfo.PermanentState = strings.TrimSpace(*p.PermanentState)
	}
	if p.PermanentCity != nil {
		user.ResidenceInfo.PermanentCity = strings.TrimSpace(*p.PermanentCity)
	}
	if p.PermanentAddress != nil {
		user.ResidenceInfo.PermanentAddress = strings.TrimSpace(*p.PermanentAddress)
	}
	return nil
}

func storeContactInfo(user *DIDUser, val interface{}) error {

	var p contactInfoInput

	if err := DecodeJson(val, &p); err != nil {
		return fmt.Errorf("contactInfo: %w", err)
	}
	if p.PhoneNumbers != nil {
		user.ContactInfo.PhoneNumbers = *p.PhoneNumbers
	}
	if p.Websites != nil {
		user.ContactInfo.Websites = *p.Websites
	}
	if p.Emails != nil {
		user.ContactInfo.Emails = *p.Emails
	}
	return nil
}

func storePassportInfo(user *DIDUser, val interface{}) error {

	var p passportInfoInput

	if err := DecodeJson(val, &p); err != nil {
		return fmt.Errorf("passport: %w", err)
	}
	if p.PassportNumber != nil {
		user.Passport.PassportNumber = strings.TrimSpace(*p.PassportNumber)
	}
	if p.Type != nil {
		user.Passport.Type = strings.TrimSpace(*p.Type)
	}
	if p.Nationality != nil {
		user.Passport.Nationality = strings.TrimSpace(*p.Nationality)
	}
	if p.IssuingCountry != nil {
		user.Passport.IssuingCountry = strings.TrimSpace(*p.IssuingCountry)
	}
	if p.IssuingDate != nil {
		user.Passport.IssuingDate = strings.TrimSpace(*p.IssuingDate)
	}
	if p.ExpiryDate != nil {
		user.Passport.ExpiryDate = strings.TrimSpace(*p.ExpiryDate)
	}
	if p.Valid != nil {
		user.Passport.Valid = *p.Valid
	}
	return nil
}

func validateCoreIdentityFields(user DIDUser) error {

	if user.BasicInfo.FirstName == "" {
		return fmt.Errorf("basicInfo.firstName is required")
	}
	if user.BasicInfo.LastName == "" {
		return fmt.Errorf("basicInfo.lastName is required")
	}
	if user.BasicInfo.NationalID == "" {
		return fmt.Errorf("basicInfo.nationalId is required")
	}
	if len(user.ContactInfo.PhoneNumbers) == 0 || strings.TrimSpace(user.ContactInfo.PhoneNumbers[0]) == "" {
		return fmt.Errorf("contactInfo.phoneNumbers is required")
	}
	if len(user.ContactInfo.Emails) == 0 || strings.TrimSpace(user.ContactInfo.Emails[0]) == "" {
		return fmt.Errorf("contactInfo.emails is required")
	}
	return nil
}
