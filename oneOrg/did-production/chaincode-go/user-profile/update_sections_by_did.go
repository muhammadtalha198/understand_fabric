package chaincode

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

func (c *DIDContract) updateSectionByDID(ctx contractapi.TransactionContextInterface, did, sectionName, sectionJSON, eventName string, expectedVersion int) error {
	did = strings.TrimSpace(did)
	if did == "" {
		return fmt.Errorf("did cannot be empty")
	}

	if expectedVersion <= 0 {
		return fmt.Errorf("expectedVersion must be a positive integer (use the version from GetUser)")
	}

	sectionName = strings.TrimSpace(sectionName)
	if sectionName == "" {
		return fmt.Errorf("sectionName cannot be empty")
	}

	eventName = strings.TrimSpace(eventName)
	if eventName == "" {
		return fmt.Errorf("eventName cannot be empty")
	}

	if strings.TrimSpace(sectionJSON) == "" {
		return fmt.Errorf("%s JSON cannot be empty", sectionName)
	}

	var sectionBody json.RawMessage
	if err := json.Unmarshal([]byte(sectionJSON), &sectionBody); err != nil {
		return fmt.Errorf("invalid %s JSON: %w", sectionName, err)
	}
	if string(sectionBody) == "null" {
		return fmt.Errorf("%s JSON cannot be null", sectionName)
	}

	patchEnvelope, err := json.Marshal(map[string]json.RawMessage{
		sectionName: sectionBody,
	})
	if err != nil {
		return fmt.Errorf("failed to build %s patch envelope: %w", sectionName, err)
	}

	return c.updateUserProfileByDIDWithEvent(ctx, did, string(patchEnvelope), expectedVersion, eventName)
}

func (c *DIDContract) updateBasicInfoByDID(ctx contractapi.TransactionContextInterface, did string, basicInfoJSON string, expectedVersion int) error {
	return c.updateSectionByDID(ctx, did, "basicInfo", basicInfoJSON, eventUpdateBasicInfoByDID, expectedVersion)
}

func (c *DIDContract) updateResidenceInfoByDID(ctx contractapi.TransactionContextInterface, did string, residenceInfoJSON string, expectedVersion int) error {
	return c.updateSectionByDID(ctx, did, "residenceInfo", residenceInfoJSON, eventUpdateResidenceInfoByDID, expectedVersion)
}

func (c *DIDContract) updateContactInfoByDID(ctx contractapi.TransactionContextInterface, did string, contactInfoJSON string, expectedVersion int) error {
	return c.updateSectionByDID(ctx, did, "contactInfo", contactInfoJSON, eventUpdateContactInfoByDID, expectedVersion)
}

func (c *DIDContract) updateEducationsByDID(ctx contractapi.TransactionContextInterface, did string, educationsJSON string, expectedVersion int) error {
	return c.updateSectionByDID(ctx, did, "educations", educationsJSON, eventUpdateEducationsByDID, expectedVersion)
}

func (c *DIDContract) updateExperiencesByDID(ctx contractapi.TransactionContextInterface, did string, experiencesJSON string, expectedVersion int) error {
	return c.updateSectionByDID(ctx, did, "experiences", experiencesJSON, eventUpdateExperiencesByDID, expectedVersion)
}

func (c *DIDContract) updateCertificationsByDID(ctx contractapi.TransactionContextInterface, did string, certificationsJSON string, expectedVersion int) error {
	return c.updateSectionByDID(ctx, did, "certifications", certificationsJSON, eventUpdateCertificationsByDID, expectedVersion)
}

func (c *DIDContract) updateMembershipsByDID(ctx contractapi.TransactionContextInterface, did string, membershipsJSON string, expectedVersion int) error {
	return c.updateSectionByDID(ctx, did, "memberships", membershipsJSON, eventUpdateMembershipsByDID, expectedVersion)
}

func (c *DIDContract) updatePassportInfoByDID(ctx contractapi.TransactionContextInterface, did string, passportInfoJSON string, expectedVersion int) error {
	return c.updateSectionByDID(ctx, did, "passport", passportInfoJSON, eventUpdatePassportInfoByDID, expectedVersion)
}

func (c *DIDContract) updateVisasByDID(ctx contractapi.TransactionContextInterface, did string, visasJSON string, expectedVersion int) error {
	return c.updateSectionByDID(ctx, did, "visas", visasJSON, eventUpdateVisasByDID, expectedVersion)
}

func (c *DIDContract) updateForeignVisitsByDID(ctx contractapi.TransactionContextInterface, did string, foreignVisitsJSON string, expectedVersion int) error {
	return c.updateSectionByDID(ctx, did, "foreignVisits", foreignVisitsJSON, eventUpdateForeignVisitsByDID, expectedVersion)
}
