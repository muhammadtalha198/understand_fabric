package chaincode

// DIDUser and related types — simplified page-based profile model.

type BasicInfo struct {
	FirstName         string `json:"firstName"`
	MiddleName        string `json:"middleName"`
	LastName          string `json:"lastName"`
	Suffix            string `json:"suffix"`
	FatherHusbandName string `json:"fatherHusbandName"`
	PlaceOfBirth      string `json:"placeOfBirth"`
	DateOfBirth       string `json:"dateOfBirth"`
	Gender            string `json:"gender"`
	MaritalStatus     string `json:"maritalStatus"`
	Nationality       string `json:"nationality"`
	NationalID        string `json:"nationalId"`
}

type ResidenceInfo struct {
	CurrentCountry   string `json:"currentCountry"`
	CurrentState     string `json:"currentState"`
	CurrentCity      string `json:"currentCity"`
	CurrentAddress   string `json:"currentAddress"`
	PermanentCountry string `json:"permanentCountry"`
	PermanentState   string `json:"permanentState"`
	PermanentCity    string `json:"permanentCity"`
	PermanentAddress string `json:"permanentAddress"`
}

type ContactInfo struct {
	PhoneNumbers []string `json:"phoneNumbers"`
	Websites     []string `json:"websites"`
	Emails       []string `json:"emails"`
}

type Education struct {
	SchoolUniversity string `json:"schoolUniversity"`
	Degree           string `json:"degree"`
	FieldOfStudy     string `json:"fieldOfStudy"`
	GraduationYear   string `json:"graduationYear"`
}

type Experience struct {
	CompanyName         string `json:"companyName"`
	JobPosition         string `json:"jobPosition"`
	Country             string `json:"country"`
	CurrentlyWorking    bool   `json:"currentlyWorking"`
	StartMonth          string `json:"startMonth"`
	StartYear           string `json:"startYear"`
	StartingSalary      string `json:"startingSalary"`
	EndingSalary        string `json:"endingSalary"`
	KeyResponsibilities string `json:"keyResponsibilities"`
}

type Certification struct {
	CertificateName string `json:"certificateName"`
	InstituteName   string `json:"instituteName"`
	IssuedDate      string `json:"issuedDate"`
	ExpiryDate      string `json:"expiryDate"`
	Country         string `json:"country"`
	Language        string `json:"language"`
}

type Membership struct {
	Title           string `json:"title"`
	MembershipID    string `json:"membershipId"`
	Organization    string `json:"organization"`
	StartDate       string `json:"startDate"`
	IssuingCountry  string `json:"issuingCountry"`
	ExpiryDate      string `json:"expiryDate"`
	MembershipLevel string `json:"membershipLevel"`
	Valid           bool   `json:"valid"`
}

type Passport struct {
	PassportNumber string `json:"passportNumber"`
	Type           string `json:"type"`
	Nationality    string `json:"nationality"`
	IssuingCountry string `json:"issuingCountry"`
	IssuingDate    string `json:"issuingDate"`
	ExpiryDate     string `json:"expiryDate"`
	Valid          bool   `json:"valid"`
}

type Visa struct {
	PassportNumber string `json:"passportNumber"`
	VisaNumber     string `json:"visaNumber"`
	Country        string `json:"country"`
	IssuingCountry string `json:"issuingCountry"`
	VisaType       string `json:"visaType"`
	DateOfIssue    string `json:"dateOfIssue"`
	DateOfExpiry   string `json:"dateOfExpiry"`
	Expired        bool   `json:"expired"`
}

type ForeignVisit struct {
	OrganizationName string `json:"organizationName"`
	Designation      string `json:"designation"`
	DateFrom         string `json:"dateFrom"`
	DateTo           string `json:"dateTo"`
	Country          string `json:"country"`
	City             string `json:"city"`
	PurposeOfVisit   string `json:"purposeOfVisit"`
}

// DIDUser — full on-chain record (composite key DIDUser~<id>).
type DIDUser struct {
	DocType string `json:"docType"` // Always "DIDUser"
	ID      string `json:"id"`      // Backend ID
	DID     string `json:"did"`     // Unique Digital Identity

	IsVerified     bool              `json:"isVerified"`
	PublicKey      string            `json:"publicKey"`
	DocumentHashes map[string]string `json:"documentHashes"`

	BasicInfo     BasicInfo     `json:"basicInfo"`
	ResidenceInfo ResidenceInfo `json:"residenceInfo"`
	ContactInfo   ContactInfo   `json:"contactInfo"`

	Educations     []Education     `json:"educations"`
	Experiences    []Experience    `json:"experiences"`
	Certifications []Certification `json:"certifications"`
	Memberships    []Membership    `json:"memberships"`
	Passport       Passport        `json:"passport"`
	Visas          []Visa          `json:"visas"`
	ForeignVisits  []ForeignVisit  `json:"foreignVisits"`
	CreatedAt      string          `json:"createdAt"`
	UpdatedAt      string          `json:"updatedAt"`
	Version        int             `json:"version"`
}

type RegisterInfo struct {
	ID              string `json:"id"`
	DID             string `json:"did"`
	FirstName       string `json:"userNameFirstName"`
	LastName        string `json:"userNameLastName"`
	Email           string `json:"email"`
	PhoneNumber     string `json:"phoneNumber"`
	NationalID      string `json:"nationalId"`
	WalletPublicKey string `json:"walletPublicKey"`
}
