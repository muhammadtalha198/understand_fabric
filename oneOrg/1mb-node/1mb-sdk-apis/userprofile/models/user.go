package models

// RegisterUserRequest — JSON body sent by your Web2 app / Postman
type RegisterUserRequest struct {
	ID              string `json:"id" binding:"required"`
	DID             string `json:"did" binding:"required"`
	FirstName       string `json:"userNameFirstName" binding:"required"`
	LastName        string `json:"userNameLastName" binding:"required"`
	Email           string `json:"email" binding:"required"`
	PhoneNumber     string `json:"phoneNumber" binding:"required"`
	NationalID      string `json:"nationalId" binding:"required"`
	WalletPublicKey string `json:"walletPublicKey" binding:"required"`
}

// UpdateUserRequest — JSON body for chaincode profile patch updates.
type UpdateUserRequest struct {
	BasicInfo      *BasicInfo       `json:"basicInfo,omitempty"`
	ResidenceInfo  *ResidenceInfo   `json:"residenceInfo,omitempty"`
	ContactInfo    *ContactInfo     `json:"contactInfo,omitempty"`
	Educations     *[]Education     `json:"educations,omitempty"`
	Experiences    *[]Experience    `json:"experiences,omitempty"`
	Certifications *[]Certification `json:"certifications,omitempty"`
	Memberships    *[]Membership    `json:"memberships,omitempty"`
	Passport       *Passport        `json:"passport,omitempty"`
	Visas          *[]Visa          `json:"visas,omitempty"`
	ForeignVisits  *[]ForeignVisit  `json:"foreignVisits,omitempty"`
}

type DocumentHashUpsertRequest struct {
	DocumentID   string `json:"documentId" binding:"required"`
	DocumentHash string `json:"documentHash" binding:"required"`
}

type BasicInfo struct {
	FirstName         string `json:"firstName,omitempty"`
	MiddleName        string `json:"middleName,omitempty"`
	LastName          string `json:"lastName,omitempty"`
	Suffix            string `json:"suffix,omitempty"`
	FatherHusbandName string `json:"fatherHusbandName,omitempty"`
	PlaceOfBirth      string `json:"placeOfBirth,omitempty"`
	DateOfBirth       string `json:"dateOfBirth,omitempty"`
	Gender            string `json:"gender,omitempty"`
	MaritalStatus     string `json:"maritalStatus,omitempty"`
	Nationality       string `json:"nationality,omitempty"`
	NationalID        string `json:"nationalId,omitempty"`
}

type ResidenceInfo struct {
	CurrentCountry   string `json:"currentCountry,omitempty"`
	CurrentState     string `json:"currentState,omitempty"`
	CurrentCity      string `json:"currentCity,omitempty"`
	CurrentAddress   string `json:"currentAddress,omitempty"`
	PermanentCountry string `json:"permanentCountry,omitempty"`
	PermanentState   string `json:"permanentState,omitempty"`
	PermanentCity    string `json:"permanentCity,omitempty"`
	PermanentAddress string `json:"permanentAddress,omitempty"`
}

type ContactInfo struct {
	PhoneNumbers []string `json:"phoneNumbers,omitempty"`
	Websites     []string `json:"websites,omitempty"`
	Emails       []string `json:"emails,omitempty"`
}

type Education struct {
	SchoolUniversity string `json:"schoolUniversity,omitempty"`
	Degree           string `json:"degree,omitempty"`
	FieldOfStudy     string `json:"fieldOfStudy,omitempty"`
	GraduationYear   string `json:"graduationYear,omitempty"`
}

type Experience struct {
	CompanyName         string `json:"companyName,omitempty"`
	JobPosition         string `json:"jobPosition,omitempty"`
	Country             string `json:"country,omitempty"`
	CurrentlyWorking    bool   `json:"currentlyWorking,omitempty"`
	StartMonth          string `json:"startMonth,omitempty"`
	StartYear           string `json:"startYear,omitempty"`
	StartingSalary      string `json:"startingSalary,omitempty"`
	EndingSalary        string `json:"endingSalary,omitempty"`
	KeyResponsibilities string `json:"keyResponsibilities,omitempty"`
}

type Certification struct {
	CertificateName string `json:"certificateName,omitempty"`
	InstituteName   string `json:"instituteName,omitempty"`
	IssuedDate      string `json:"issuedDate,omitempty"`
	ExpiryDate      string `json:"expiryDate,omitempty"`
	Country         string `json:"country,omitempty"`
	Language        string `json:"language,omitempty"`
}

type Membership struct {
	Title           string `json:"title,omitempty"`
	MembershipID    string `json:"membershipId,omitempty"`
	Organization    string `json:"organization,omitempty"`
	StartDate       string `json:"startDate,omitempty"`
	IssuingCountry  string `json:"issuingCountry,omitempty"`
	ExpiryDate      string `json:"expiryDate,omitempty"`
	MembershipLevel string `json:"membershipLevel,omitempty"`
	Valid           bool   `json:"valid,omitempty"`
}

type Passport struct {
	PassportNumber string `json:"passportNumber,omitempty"`
	Type           string `json:"type,omitempty"`
	Nationality    string `json:"nationality,omitempty"`
	IssuingCountry string `json:"issuingCountry,omitempty"`
	IssuingDate    string `json:"issuingDate,omitempty"`
	ExpiryDate     string `json:"expiryDate,omitempty"`
	Valid          bool   `json:"valid,omitempty"`
}

type Visa struct {
	PassportNumber string `json:"passportNumber,omitempty"`
	VisaNumber     string `json:"visaNumber,omitempty"`
	Country        string `json:"country,omitempty"`
	IssuingCountry string `json:"issuingCountry,omitempty"`
	VisaType       string `json:"visaType,omitempty"`
	DateOfIssue    string `json:"dateOfIssue,omitempty"`
	DateOfExpiry   string `json:"dateOfExpiry,omitempty"`
	Expired        bool   `json:"expired,omitempty"`
}

type ForeignVisit struct {
	OrganizationName string `json:"organizationName,omitempty"`
	Designation      string `json:"designation,omitempty"`
	DateFrom         string `json:"dateFrom,omitempty"`
	DateTo           string `json:"dateTo,omitempty"`
	Country          string `json:"country,omitempty"`
	City             string `json:"city,omitempty"`
	PurposeOfVisit   string `json:"purposeOfVisit,omitempty"`
}

// DIDUser mirrors the on-chain DIDUser struct returned by GetUser.
type DIDUser struct {
	DocType string `json:"docType"`
	ID      string `json:"id"`
	DID     string `json:"did"`

	PublicKey      string            `json:"publicKey,omitempty"`
	DocumentHashes map[string]string `json:"documentHashes,omitempty"`

	BasicInfo     *BasicInfo     `json:"basicInfo,omitempty"`
	ResidenceInfo *ResidenceInfo `json:"residenceInfo,omitempty"`
	ContactInfo   *ContactInfo   `json:"contactInfo,omitempty"`

	Educations     []Education     `json:"educations,omitempty"`
	Experiences    []Experience    `json:"experiences,omitempty"`
	Certifications []Certification `json:"certifications,omitempty"`
	Memberships    []Membership    `json:"memberships,omitempty"`
	Passport       *Passport       `json:"passport,omitempty"`
	Visas          []Visa          `json:"visas,omitempty"`
	ForeignVisits  []ForeignVisit  `json:"foreignVisits,omitempty"`
	IsVerified     bool            `json:"isVerified,omitempty"`
	CreatedAt      string          `json:"createdAt,omitempty"`
	UpdatedAt      string          `json:"updatedAt,omitempty"`
	Version        int             `json:"version,omitempty"`
}
