# did-sdk-apis

Go + Gin backend service for the DID Platform.
Connects to Hyperledger Fabric and exposes REST API endpoints.

## Folder Structure

```
did-sdk-apis/
├── cmd/server/main.go       ← entry point
├── config/config.go         ← all constants and paths
├── fabric/chaincodesdk.go   ← gRPC connection + chaincode calls
├── models/user.go           ← request/response structs
├── services/user_service.go ← business logic + validation
├── handlers/user_handler.go ← HTTP request/response
├── routes/routes.go         ← Gin route registration
├── utils/response.go        ← sendSuccess, sendError helpers
├── middleware/auth.go        ← JWT auth (coming later)
├── go.mod
└── README.md
```

## Setup

### 1. Set environment variable
```bash
export TEST_NETWORK_PATH=/home/you/fabric-samples/test-network
```

### 2. Install dependencies
```bash
go mod tidy
```

### 3. Run the server
```bash
go run cmd/server/main.go
```

## API Endpoints

### Auth and common routes

- All `/api/users/*` and `/api/events/*` routes require header `X-API-Key`.
- API key value uses `BLOCKCHAIN_DID_API_KEY` for local development, or `BLOCKCHAIN_API_KEY` as fallback.

Health and docs routes:

```bash
GET http://localhost:8080/health
GET http://localhost:8080/swagger/index.html
```

### Users API (`/api/users`)

#### 1) RegisterUser

```bash
POST http://localhost:8080/api/users/RegisterUser
```

Body (JSON):

```json
{
  "id": "user001",
  "did": "did:example:user001",
  "userNameFirstName": "Muhammad",
  "userNameLastName": "Talha",
  "email": "talha@did.pk",
  "phoneNumber": "+923001234567",
  "nationalId": "35202-1234567-1",
  "walletPublicKey": "pk_abc123"
}
```

#### 2) GetUser

```bash
GET http://localhost:8080/api/users/GetUser/{did}
```

No request body.

#### 3) UpdateUserProfile

```bash
PUT http://localhost:8080/api/users/UpdateUserProfile/{did}?version=<positive-int>
```

- Query `version` is required and must be a positive integer (`1, 2, 3...`).
- Use `version` from `GetUser` response.

Body (JSON) - include one or more patch sections:

```json
{
  "basicInfo": {
    "firstName": "Muhammad",
    "middleName": "Bin",
    "lastName": "Talha",
    "suffix": "",
    "fatherHusbandName": "Abdul Karim",
    "placeOfBirth": "Lahore",
    "dateOfBirth": "1995-07-12",
    "gender": "Male",
    "maritalStatus": "Single",
    "nationality": "Pakistani",
    "nationalId": "35202-1234567-1"
  },
  "residenceInfo": {
    "currentCountry": "Pakistan",
    "currentState": "Punjab",
    "currentCity": "Lahore",
    "currentAddress": "Street 10, DHA",
    "permanentCountry": "Pakistan",
    "permanentState": "Punjab",
    "permanentCity": "Lahore",
    "permanentAddress": "Model Town"
  },
  "contactInfo": {
    "phoneNumbers": ["+923001234567"],
    "websites": ["https://example.com"],
    "emails": ["talha@did.pk"]
  },
  "educations": [
    {
      "schoolUniversity": "LUMS",
      "degree": "BS",
      "fieldOfStudy": "Computer Science",
      "graduationYear": "2018"
    }
  ],
  "experiences": [
    {
      "companyName": "OneOrg",
      "jobPosition": "Software Engineer",
      "country": "Pakistan",
      "currentlyWorking": true,
      "startMonth": "Jan",
      "startYear": "2020",
      "startingSalary": "120000",
      "endingSalary": "250000",
      "keyResponsibilities": "Backend and blockchain integrations"
    }
  ],
  "certifications": [
    {
      "certificateName": "AWS Solutions Architect",
      "instituteName": "Amazon",
      "issuedDate": "2023-02-15",
      "expiryDate": "2026-02-15",
      "country": "USA",
      "language": "English"
    }
  ],
  "memberships": [
    {
      "title": "IEEE Member",
      "membershipId": "IEEE-12345",
      "organization": "IEEE",
      "startDate": "2021-01-01",
      "issuingCountry": "USA",
      "expiryDate": "2026-01-01",
      "membershipLevel": "Professional",
      "valid": true
    }
  ],
  "passport": {
    "passportNumber": "AB1234567",
    "type": "Ordinary",
    "nationality": "Pakistani",
    "issuingCountry": "Pakistan",
    "issuingDate": "2021-03-10",
    "expiryDate": "2031-03-10",
    "valid": true
  },
  "visas": [
    {
      "passportNumber": "AB1234567",
      "visaNumber": "USVISA0001",
      "country": "USA",
      "issuingCountry": "Pakistan",
      "visaType": "B1/B2",
      "dateOfIssue": "2024-01-10",
      "dateOfExpiry": "2029-01-10",
      "expired": false
    }
  ],
  "foreignVisits": [
    {
      "organizationName": "OneOrg",
      "designation": "Engineer",
      "dateFrom": "2024-06-01",
      "dateTo": "2024-06-20",
      "country": "UAE",
      "city": "Dubai",
      "purposeOfVisit": "Conference"
    }
  ]
}
```

#### 4) UpdateBasicInfoByDID

```bash
PUT http://localhost:8080/api/users/UpdateBasicInfoByDID/{did}
```

Body (JSON):

```json
{
  "firstName": "Muhammad",
  "middleName": "Bin",
  "lastName": "Talha",
  "suffix": "",
  "fatherHusbandName": "Abdul Karim",
  "placeOfBirth": "Lahore",
  "dateOfBirth": "1995-07-12",
  "gender": "Male",
  "maritalStatus": "Single",
  "nationality": "Pakistani",
  "nationalId": "35202-1234567-1"
}
```

#### 5) UpdateResidenceInfoByDID

```bash
PUT http://localhost:8080/api/users/UpdateResidenceInfoByDID/{did}
```

Body (JSON):

```json
{
  "currentCountry": "Pakistan",
  "currentState": "Punjab",
  "currentCity": "Lahore",
  "currentAddress": "Street 10, DHA",
  "permanentCountry": "Pakistan",
  "permanentState": "Punjab",
  "permanentCity": "Lahore",
  "permanentAddress": "Model Town"
}
```

#### 6) UpdateContactInfoByDID

```bash
PUT http://localhost:8080/api/users/UpdateContactInfoByDID/{did}
```

Body (JSON):

```json
{
  "phoneNumbers": ["+923001234567", "+923331112233"],
  "websites": ["https://example.com", "https://portfolio.example.com"],
  "emails": ["talha@did.pk", "m.talha@example.com"]
}
```

#### 7) UpdateEducationsByDID

```bash
PUT http://localhost:8080/api/users/UpdateEducationsByDID/{did}
```

Body (JSON array):

```json
[
  {
    "schoolUniversity": "LUMS",
    "degree": "BS",
    "fieldOfStudy": "Computer Science",
    "graduationYear": "2018"
  }
]
```

#### 8) UpdateExperiencesByDID

```bash
PUT http://localhost:8080/api/users/UpdateExperiencesByDID/{did}
```

Body (JSON array):

```json
[
  {
    "companyName": "OneOrg",
    "jobPosition": "Software Engineer",
    "country": "Pakistan",
    "currentlyWorking": true,
    "startMonth": "Jan",
    "startYear": "2020",
    "startingSalary": "120000",
    "endingSalary": "250000",
    "keyResponsibilities": "Backend and blockchain integrations"
  }
]
```

#### 9) UpdateCertificationsByDID

```bash
PUT http://localhost:8080/api/users/UpdateCertificationsByDID/{did}
```

Body (JSON array):

```json
[
  {
    "certificateName": "AWS Solutions Architect",
    "instituteName": "Amazon",
    "issuedDate": "2023-02-15",
    "expiryDate": "2026-02-15",
    "country": "USA",
    "language": "English"
  }
]
```

#### 10) UpdateMembershipsByDID

```bash
PUT http://localhost:8080/api/users/UpdateMembershipsByDID/{did}
```

Body (JSON array):

```json
[
  {
    "title": "IEEE Member",
    "membershipId": "IEEE-12345",
    "organization": "IEEE",
    "startDate": "2021-01-01",
    "issuingCountry": "USA",
    "expiryDate": "2026-01-01",
    "membershipLevel": "Professional",
    "valid": true
  }
]
```

#### 11) UpdatePassportInfoByDID

```bash
PUT http://localhost:8080/api/users/UpdatePassportInfoByDID/{did}
```

Body (JSON):

```json
{
  "passportNumber": "AB1234567",
  "type": "Ordinary",
  "nationality": "Pakistani",
  "issuingCountry": "Pakistan",
  "issuingDate": "2021-03-10",
  "expiryDate": "2031-03-10",
  "valid": true
}
```

#### 12) UpdateVisasByDID

```bash
PUT http://localhost:8080/api/users/UpdateVisasByDID/{did}
```

Body (JSON array):

```json
[
  {
    "passportNumber": "AB1234567",
    "visaNumber": "USVISA0001",
    "country": "USA",
    "issuingCountry": "Pakistan",
    "visaType": "B1/B2",
    "dateOfIssue": "2024-01-10",
    "dateOfExpiry": "2029-01-10",
    "expired": false
  }
]
```

#### 13) UpdateForeignVisitsByDID

```bash
PUT http://localhost:8080/api/users/UpdateForeignVisitsByDID/{did}
```

Body (JSON array):

```json
[
  {
    "organizationName": "OneOrg",
    "designation": "Engineer",
    "dateFrom": "2024-06-01",
    "dateTo": "2024-06-20",
    "country": "UAE",
    "city": "Dubai",
    "purposeOfVisit": "Conference"
  }
]
```

#### 14) DeleteUser

```bash
DELETE http://localhost:8080/api/users/DeleteUser/{did}
```

No request body.

#### 15) GetDocumentHashByDID

```bash
GET http://localhost:8080/api/users/GetDocumentHashByDID/{did}?documentId=passportFront
```

No request body.

#### 16) AddOrUpdateDocumentHashByDID

```bash
PUT http://localhost:8080/api/users/AddOrUpdateDocumentHashByDID/{did}
```

Body (JSON):

```json
{
  "documentId": "passportFront",
  "documentHash": "sha256:abc123..."
}
```

#### 17) DeleteDocumentHashByDID

```bash
DELETE http://localhost:8080/api/users/DeleteDocumentHashByDID/{did}?documentId=passportFront
```

No request body.

### Events API (`/api/events`)

#### WaitTxEvent

```bash
GET http://localhost:8080/api/events/WaitTxEvent/{txId}?eventName=RegisterUser&timeoutSec=30
```

- Requires header `X-API-Key`.
- No request body.

Quick curl test:

```bash
curl -sS "http://localhost:8080/api/events/WaitTxEvent/<txId>?eventName=RegisterUser&timeoutSec=30" \
  -H "X-API-Key: local-dev-api-key"
```

Returns the matching event payload for the submitted transaction.

## Flow

```
Postman / FastAPI
      ↓  POST /api/users/RegisterUser … GET /api/users/GetUser/:did … etc.
routes/routes.go         → points to handler
      ↓
handlers/user_handler.go → decodes request body
      ↓
services/user_service.go → validates fields
      ↓
fabric/chaincodesdk.go   → SubmitTransaction to Fabric
      ↓
Blockchain Ledger ✅
```
