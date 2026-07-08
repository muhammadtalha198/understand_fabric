# Swagger / API test samples

Use this file when testing in **Swagger UI** or Postman. Replace placeholder values with real DIDs, business IDs, and versions from your ledger.

**Auth:** set your API key header (often `X-API-Key`; see `BLOCKCHAIN_DID_API_KEY_HEADER` in env).

**Path vs body:** for `UpdateBusinessProfile`, the URL path `businessID` and `userDID` must match the JSON fields `businessID` and `userDID` **exactly** (including `did:` not `id:`).

**Section PUTs** (`UpdateBasicInfoByDID`, `UpdateResidenceInfoByDID`, `UpdateContactInfoByDID`, and every other `Update*ByDID` under `/api/users/`): send query **`version`** with the user’s current on-chain **`version`** from **`GetUser`** (same optimistic-locking rule as **`UpdateUserProfile`**).

**Business logo:** `businessIdentity.businessLogo` must be a short off-chain reference only — `http(s)://` or `ipfs://` / `ipns://` URL, hex content hash (32–128 chars), or IPFS CID. Do not send `data:` URLs or embedded base64 images.

**Pure JSON files:** for a one-click body without this guide, see `docs/swagger-bodies/*.json` (one file per endpoint that has a body).

---

## POST `/api/users/RegisterUser`

**Body**

```json
{
  "id": "user-internal-001",
  "did": "did:example:123456789abcdefghi",
  "userNameFirstName": "Ada",
  "userNameLastName": "Lovelace",
  "email": "ada@example.com",
  "phoneNumber": "+15551234567",
  "nationalId": "NID-123456",
  "walletPublicKey": "-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA...\n-----END PUBLIC KEY-----"
}
```

**Note:** on register the chaincode sets `isVerified` to `true` (users are verified off-chain before this on-chain registration step).

---

## GET `/api/users/GetUser/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Body:** none

---

## PUT `/api/users/UpdateUserProfile/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user version (e.g. `1`)

**Body**

```json
{
  "basicInfo": {
    "firstName": "Ada",
    "middleName": "",
    "lastName": "Lovelace",
    "suffix": "",
    "fatherHusbandName": "",
    "placeOfBirth": "London",
    "dateOfBirth": "1815-12-10",
    "gender": "female",
    "maritalStatus": "single",
    "nationality": "British",
    "nationalId": "NID-123456"
  },
  "residenceInfo": {
    "currentCountry": "UK",
    "currentState": "England",
    "currentCity": "London",
    "currentAddress": "1 Example Street",
    "permanentCountry": "UK",
    "permanentState": "England",
    "permanentCity": "London",
    "permanentAddress": "1 Example Street"
  },
  "contactInfo": {
    "phoneNumbers": ["+15551234567"],
    "websites": ["https://example.com"],
    "emails": ["ada@example.com"]
  },
  "educations": [
    {
      "schoolUniversity": "Example University",
      "degree": "BSc",
      "fieldOfStudy": "Mathematics",
      "graduationYear": "1838"
    }
  ],
  "experiences": [
    {
      "companyName": "Analytical Engines Ltd",
      "jobPosition": "Researcher",
      "country": "UK",
      "currentlyWorking": false,
      "startMonth": "01",
      "startYear": "1840",
      "startingSalary": "",
      "endingSalary": "",
      "keyResponsibilities": "Algorithm design"
    }
  ],
  "certifications": [
    {
      "certificateName": "Example Certificate",
      "instituteName": "Example Institute",
      "issuedDate": "2020-01-15",
      "expiryDate": "2025-01-15",
      "country": "UK",
      "language": "en"
    }
  ],
  "memberships": [
    {
      "title": "Member",
      "membershipId": "MEM-001",
      "organization": "Example Society",
      "startDate": "2021-01-01",
      "issuingCountry": "UK",
      "expiryDate": "2026-01-01",
      "membershipLevel": "standard",
      "valid": true
    }
  ],
  "passport": {
    "passportNumber": "AB1234567",
    "type": "P",
    "nationality": "British",
    "issuingCountry": "UK",
    "issuingDate": "2018-01-01",
    "expiryDate": "2028-01-01",
    "valid": true
  },
  "visas": [
    {
      "passportNumber": "AB1234567",
      "visaNumber": "V-999",
      "country": "US",
      "issuingCountry": "US",
      "visaType": "B1",
      "dateOfIssue": "2023-01-01",
      "dateOfExpiry": "2024-01-01",
      "expired": false
    }
  ],
  "foreignVisits": [
    {
      "organizationName": "Example Corp",
      "designation": "Visitor",
      "dateFrom": "2023-06-01",
      "dateTo": "2023-06-14",
      "country": "US",
      "city": "New York",
      "purposeOfVisit": "Conference"
    }
  ]
}
```

---

## PUT `/api/users/UpdateBasicInfoByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user `version` from `GetUser` (e.g. `1`)

**Body**

```json
{
  "firstName": "Ada",
  "middleName": "",
  "lastName": "Lovelace",
  "suffix": "",
  "fatherHusbandName": "",
  "placeOfBirth": "London",
  "dateOfBirth": "1815-12-10",
  "gender": "female",
  "maritalStatus": "single",
  "nationality": "British",
  "nationalId": "NID-123456"
}
```

---

## PUT `/api/users/UpdateResidenceInfoByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user `version` from `GetUser` (e.g. `1`)

**Body**

```json
{
  "currentCountry": "UK",
  "currentState": "England",
  "currentCity": "London",
  "currentAddress": "1 Example Street",
  "permanentCountry": "UK",
  "permanentState": "England",
  "permanentCity": "London",
  "permanentAddress": "1 Example Street"
}
```

---

## PUT `/api/users/UpdateContactInfoByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user `version` from `GetUser` (e.g. `1`)

**Body**

```json
{
  "phoneNumbers": ["+15551234567"],
  "websites": ["https://example.com"],
  "emails": ["ada@example.com"]
}
```

---

## PUT `/api/users/UpdateEducationsByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user `version` from `GetUser` (e.g. `1`)

**Body** (JSON array)

```json
[
  {
    "schoolUniversity": "Example University",
    "degree": "BSc",
    "fieldOfStudy": "Mathematics",
    "graduationYear": "1838"
  }
]
```

---

## PUT `/api/users/UpdateExperiencesByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user `version` from `GetUser` (e.g. `1`)

**Body**

```json
[
  {
    "companyName": "Analytical Engines Ltd",
    "jobPosition": "Researcher",
    "country": "UK",
    "currentlyWorking": false,
    "startMonth": "01",
    "startYear": "1840",
    "startingSalary": "",
    "endingSalary": "",
    "keyResponsibilities": "Algorithm design"
  }
]
```

---

## PUT `/api/users/UpdateCertificationsByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user `version` from `GetUser` (e.g. `1`)

**Body**

```json
[
  {
    "certificateName": "Example Certificate",
    "instituteName": "Example Institute",
    "issuedDate": "2020-01-15",
    "expiryDate": "2025-01-15",
    "country": "UK",
    "language": "en"
  }
]
```

---

## PUT `/api/users/UpdateMembershipsByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user `version` from `GetUser` (e.g. `1`)

**Body**

```json
[
  {
    "title": "Member",
    "membershipId": "MEM-001",
    "organization": "Example Society",
    "startDate": "2021-01-01",
    "issuingCountry": "UK",
    "expiryDate": "2026-01-01",
    "membershipLevel": "standard",
    "valid": true
  }
]
```

---

## PUT `/api/users/UpdatePassportInfoByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user `version` from `GetUser` (e.g. `1`)

**Body**

```json
{
  "passportNumber": "AB1234567",
  "type": "P",
  "nationality": "British",
  "issuingCountry": "UK",
  "issuingDate": "2018-01-01",
  "expiryDate": "2028-01-01",
  "valid": true
}
```

---

## PUT `/api/users/UpdateVisasByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user `version` from `GetUser` (e.g. `1`)

**Body**

```json
[
  {
    "passportNumber": "AB1234567",
    "visaNumber": "V-999",
    "country": "US",
    "issuingCountry": "US",
    "visaType": "B1",
    "dateOfIssue": "2023-01-01",
    "dateOfExpiry": "2024-01-01",
    "expired": false
  }
]
```

---

## PUT `/api/users/UpdateForeignVisitsByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `version` → must match current on-chain user `version` from `GetUser` (e.g. `1`)

**Body**

```json
[
  {
    "organizationName": "Example Corp",
    "designation": "Visitor",
    "dateFrom": "2023-06-01",
    "dateTo": "2023-06-14",
    "country": "US",
    "city": "New York",
    "purposeOfVisit": "Conference"
  }
]
```

---

## GET `/api/users/GetDocumentHashByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `documentId` → `passport-scan`

**Body:** none

---

## PUT `/api/users/AddOrUpdateDocumentHashByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Body**

```json
{
  "documentId": "passport-scan",
  "documentHash": "a591a6d40bf420404a011733cfb7b190d62c65bf0bcda32b57b277d9ad9f146e"
}
```

---

## DELETE `/api/users/DeleteDocumentHashByDID/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Query:** `documentId` → `passport-scan`

**Body:** none

---

## DELETE `/api/users/DeleteUser/{did}`

**Path:** `did` → `did:example:123456789abcdefghi`

**Body:** none

---

## POST `/api/businessprofiles/CreateBusinessProfile`

**Body**

```json
{
  "docType": "businessProfile",
  "businessID": "biz-001",
  "userDID": "did:example:123456789abcdefghi",
  "businessIdentity": {
    "country": "UK",
    "state": "England",
    "city": "London",
    "businessType": "LLC",
    "businessName": "Example Analytics Ltd",
    "businessLogo": "https://example.com/logo.png",
    "addressLine1": "10 Fleet Street",
    "addressLine2": "Suite 100",
    "postalCode": "EC4Y 1AA",
    "officeType": "HQ",
    "coordinates": "51.5115,-0.1059"
  },
  "categories": {
    "businessIntroduction": "We build analytical tools.",
    "selectedCategories": ["Technology"],
    "selectedSubCategories": ["Software"]
  },
  "legalRegistration": {
    "registrationCertificateNo": "REG-778899",
    "issueDate": "2022-03-01",
    "status": "active",
    "documentHash": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "ownershipControl": [
    {
      "fullName": "Jane Owner",
      "cnicNumber": "CNIC-112233",
      "ownershipPct": "60",
      "contactNumber": "+447700900123",
      "emailAddress": "jane@example.com"
    }
  ],
  "documents": {
    "items": [
      {
        "documentName": "Certificate of incorporation",
        "documentHash": "d4735e3a265e16eee03f59718b9b6d71930bbda1891a79f63f194013ba752217"
      }
    ]
  },
  "createdAt": "2025-05-01T10:00:00Z",
  "updatedAt": "2025-05-01T10:00:00Z",
  "version": 1
}
```

---

## GET `/api/businessprofiles/GetBusinessProfile/{businessID}/{userDID}`

**Path**

- `businessID` → `biz-001`
- `userDID` → `did:example:123456789abcdefghi`

**Body:** none

---

## GET `/api/businessprofiles/GetBusinessesByUserDID/{userDID}`

**Path:** `userDID` → `did:example:123456789abcdefghi`

**Body:** none

---

## POST `/api/businessprofiles/RepairUserBusinessIndex/{userDID}`

**Path:** `userDID` → `did:example:123456789abcdefghi`

**Body:** none

---

## PUT `/api/businessprofiles/UpdateBusinessProfile/{businessID}/{userDID}`

**Path** (must match the two fields inside the JSON body)

- `businessID` → `biz-001`
- `userDID` → `did:example:123456789abcdefghi`

**Body** — set `version` to the current profile version from `GetBusinessProfile`.

```json
{
  "docType": "businessProfile",
  "businessID": "biz-001",
  "userDID": "did:example:123456789abcdefghi",
  "businessIdentity": {
    "country": "UK",
    "state": "England",
    "city": "London",
    "businessType": "LLC",
    "businessName": "Example Analytics Ltd (updated)",
    "businessLogo": "https://example.com/logo-v2.png",
    "addressLine1": "10 Fleet Street",
    "addressLine2": "Suite 200",
    "postalCode": "EC4Y 1AA",
    "officeType": "HQ",
    "coordinates": "51.5115,-0.1059"
  },
  "categories": {
    "businessIntroduction": "Updated introduction text.",
    "selectedCategories": ["Technology", "Consulting"],
    "selectedSubCategories": ["Software", "Data"]
  },
  "legalRegistration": {
    "registrationCertificateNo": "REG-778899",
    "issueDate": "2022-03-01",
    "status": "active",
    "documentHash": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  },
  "ownershipControl": [
    {
      "fullName": "Jane Owner",
      "cnicNumber": "CNIC-112233",
      "ownershipPct": "55",
      "contactNumber": "+447700900123",
      "emailAddress": "jane@example.com"
    }
  ],
  "documents": {
    "items": [
      {
        "documentName": "Certificate of incorporation",
        "documentHash": "d4735e3a265e16eee03f59718b9b6d71930bbda1891a79f63f194013ba752217"
      }
    ]
  },
  "createdAt": "2025-05-01T10:00:00Z",
  "updatedAt": "2025-05-01T10:00:00Z",
  "version": 1
}
```

---

## DELETE `/api/businessprofiles/DeleteBusinessProfile/{businessID}/{userDID}`

**Path**

- `businessID` → `biz-001`
- `userDID` → `did:example:123456789abcdefghi`

**Body:** none

---

## GET `/api/events/WaitTxEvent/{txId}`

**Path:** `txId` → paste a `txId` returned from a successful write (register, update, create business, etc.)

**Body:** none
