package businessprofile

// BusinessProfile stores a complete business onboarding profile.
type BusinessProfile struct {
	DocType           string              `json:"docType"`
	BusinessID        string              `json:"businessID"`
	UserDID           string              `json:"userDID"`
	BusinessIdentity  BusinessIdentity    `json:"businessIdentity"`
	Categories        CategoriesSection   `json:"categories"`
	LegalRegistration LegalRegistration   `json:"legalRegistration"`
	OwnershipControl  []OwnerShareholder  `json:"ownershipControl"`
	Documents         AdditionalDocuments `json:"documents"`
	CreatedAt         string              `json:"createdAt"`
	UpdatedAt         string              `json:"updatedAt"`
	Version           int                 `json:"version"`
}

type BusinessIdentity struct {
	Country      string `json:"country"`
	State        string `json:"state"`
	City         string `json:"city"`
	BusinessType string `json:"businessType"`
	BusinessName string `json:"businessName"`
	// BusinessLogo must be a short off-chain reference only (https/ipfs URL, IPFS CID, or hex hash). Embedded images are rejected at validation.
	BusinessLogo string `json:"businessLogo"`
	AddressLine1 string `json:"addressLine1"`
	AddressLine2 string `json:"addressLine2"`
	PostalCode   string `json:"postalCode"`
	OfficeType   string `json:"officeType"`
	Coordinates  string `json:"coordinates,omitempty"`
}

type CategoriesSection struct {
	BusinessIntroduction  string   `json:"businessIntroduction"`
	SelectedCategories    []string `json:"selectedCategories"`
	SelectedSubCategories []string `json:"selectedSubCategories"`
}

type LegalRegistration struct {
	RegistrationCertificateNo string `json:"registrationCertificateNo"`
	IssueDate                 string `json:"issueDate"`
	Status                    string `json:"status"`
	RegistrationCertificate   string `json:"documentHash"`
}

type OwnerShareholder struct {
	FullName      string `json:"fullName"`
	CNICNumber    string `json:"cnicNumber"`
	OwnershipPct  string `json:"ownershipPct"`
	ContactNumber string `json:"contactNumber"`
	EmailAddress  string `json:"emailAddress"`
}

type AdditionalDocuments struct {
	Items []BusinessDocument `json:"items"`
}

type BusinessDocument struct {
	DocumentName string `json:"documentName"`
	DocumentHash string `json:"documentHash"`
}

// UserBusinessIndex stores all business IDs linked to one user DID.
// It is persisted as a separate world-state record to support direct DID->IDs lookup.
type UserBusinessIndex struct {
	DocType     string   `json:"docType"`
	UserDID     string   `json:"userDID"`
	BusinessIDs []string `json:"businessIDs"`
}

// RepairBusinessIndexResult reports what changed after rebuilding a user's index.
type RepairBusinessIndexResult struct {
	UserDID        string   `json:"userDID"`
	Before         []string `json:"before"`
	After          []string `json:"after"`
	Added          []string `json:"added"`
	Removed        []string `json:"removed"`
	Repaired       bool     `json:"repaired"`
	ScannedRecords int      `json:"scannedRecords"`
}
