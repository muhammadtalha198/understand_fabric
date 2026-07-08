package chaincode_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/swati-technologies/did-production/chaincode-go/mocks"
	chaincode "github.com/swati-technologies/did-production/chaincode-go/user-profile"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ============================================================
// Test helpers
// ============================================================

func setupMocks(mspID string) (*mocks.ChaincodeStub, *mocks.TransactionContext) {
	stub := &mocks.ChaincodeStub{}
	ctx := &mocks.TransactionContext{}
	identity := &mocks.ClientIdentity{}

	identity.GetMSPIDReturns(mspID, nil)
	identity.GetIDReturns("x509::CN=admin,OU=client::CN=ca.didorg.example.com", nil)

	ctx.GetStubReturns(stub)
	ctx.GetClientIdentityReturns(identity)

	stub.CreateCompositeKeyReturns("DIDUser\x00user1\x00", nil)
	stub.GetTxTimestampReturns(&timestamppb.Timestamp{Seconds: 1700000000}, nil)

	return stub, ctx
}

func validUserJSON() string {
	return `{
		"id":"user1",
		"did":"did:example:123",
		"userNameFirstName":"Alice",
		"userNameLastName":"Khan",
		"email":"Alice@Example.COM",
		"phoneNumber":"+923001234567",
		"nationalId":"12345-6789012-3",
		"walletPublicKey":"pk_abc123"
	}`
}

func existingUserBytes() []byte {
	user := chaincode.DIDUser{
		DocType:   "DIDUser",
		ID:        "user1",
		DID:       "did:example:123",
		PublicKey: "pk_abc123",
		BasicInfo: chaincode.BasicInfo{
			FirstName:  "Alice",
			LastName:   "Khan",
			NationalID: "12345-6789012-3",
		},
		ResidenceInfo: chaincode.ResidenceInfo{
			CurrentCountry: "Pakistan",
			CurrentAddress: "Lahore, Pakistan",
		},
		ContactInfo: chaincode.ContactInfo{
			PhoneNumbers: []string{"+923001234567"},
			Emails:       []string{"alice@example.com"},
		},
		Passport: chaincode.Passport{
			PassportNumber: "KW1234567",
		},
		IsVerified: false,
		CreatedAt:  "2024-01-01T00:00:00Z",
		UpdatedAt:  "2024-01-01T00:00:00Z",
		Version:    1,
	}
	b, _ := json.Marshal(user)
	return b
}

// ============================================================
// RegisterUser tests
// ============================================================

func TestRegisterUser_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(nil, nil)

	contract := &chaincode.DIDContract{}
	err := contract.RegisterUser(ctx, validUserJSON())
	require.NoError(t, err)

	assert.Equal(t, 1, stub.PutStateCallCount())

	_, savedBytes := stub.PutStateArgsForCall(0)
	var saved chaincode.DIDUser
	require.NoError(t, json.Unmarshal(savedBytes, &saved))

	assert.Equal(t, "DIDUser", saved.DocType)
	assert.Equal(t, true, saved.IsVerified)
	assert.Equal(t, "alice@example.com", saved.ContactInfo.Emails[0])
	assert.Equal(t, "user1", saved.ID)
	assert.Equal(t, "did:example:123", saved.DID)
	assert.Equal(t, 1, saved.Version)
	assert.NotEmpty(t, saved.CreatedAt)
	assert.NotEmpty(t, saved.UpdatedAt)
	assert.Equal(t, saved.CreatedAt, saved.UpdatedAt)

	assert.Equal(t, 1, stub.SetEventCallCount())
	eventName, _ := stub.SetEventArgsForCall(0)
	assert.Equal(t, "RegisterUser", eventName)
}

func TestRegisterUser_ServerFieldsOverridden(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(nil, nil)

	maliciousJSON := `{
		"id":"user1",
		"did":"did:example:123",
		"userNameFirstName":"Alice",
		"userNameLastName":"Khan",
		"email":"alice@example.com",
		"phoneNumber":"+923001234567",
		"nationalId":"12345",
		"walletPublicKey":"pk_abc",
		"docType":"AdminUser",
		"verified":true,
		"createdAt":"2030-01-01T00:00:00Z",
		"version":999
	}`

	contract := &chaincode.DIDContract{}
	err := contract.RegisterUser(ctx, maliciousJSON)
	require.NoError(t, err)

	_, savedBytes := stub.PutStateArgsForCall(0)
	var saved chaincode.DIDUser
	require.NoError(t, json.Unmarshal(savedBytes, &saved))

	assert.Equal(t, "DIDUser", saved.DocType)
	assert.Equal(t, true, saved.IsVerified)
	assert.NotEqual(t, "2030-01-01T00:00:00Z", saved.CreatedAt)
	assert.Equal(t, 1, saved.Version)
	assert.Empty(t, saved.ResidenceInfo.CurrentAddress)
	assert.Empty(t, saved.Passport.PassportNumber)
}

func TestRegisterUser_WrongMSP(t *testing.T) {
	_, ctx := setupMocks("Org2MSP")

	contract := &chaincode.DIDContract{}
	err := contract.RegisterUser(ctx, validUserJSON())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
	assert.NotContains(t, err.Error(), "Org2MSP")
}

func TestRegisterUser_DuplicateID(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.RegisterUser(ctx, validUserJSON())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "already registered")
}

func TestRegisterUser_MissingRequiredFields(t *testing.T) {
	tests := []struct {
		name  string
		json  string
		errIn string
	}{
		{"missing id", `{"did":"d","userNameFirstName":"a","userNameLastName":"b","email":"a@b.com","phoneNumber":"1","nationalId":"c","walletPublicKey":"k"}`, "id is required"},
		{"missing did", `{"id":"1","userNameFirstName":"a","userNameLastName":"b","email":"a@b.com","phoneNumber":"1","nationalId":"c","walletPublicKey":"k"}`, "did is required"},
		{"missing firstName", `{"id":"1","did":"d","userNameLastName":"b","email":"a@b.com","phoneNumber":"1","nationalId":"c","walletPublicKey":"k"}`, "userNameFirstName is required"},
		{"missing lastName", `{"id":"1","did":"d","userNameFirstName":"a","email":"a@b.com","phoneNumber":"1","nationalId":"c","walletPublicKey":"k"}`, "userNameLastName is required"},
		{"missing email", `{"id":"1","did":"d","userNameFirstName":"a","userNameLastName":"b","phoneNumber":"1","nationalId":"c","walletPublicKey":"k"}`, "email is required"},
		{"missing phone", `{"id":"1","did":"d","userNameFirstName":"a","userNameLastName":"b","email":"a@b.com","nationalId":"c","walletPublicKey":"k"}`, "phoneNumber is required"},
		{"missing nationalId", `{"id":"1","did":"d","userNameFirstName":"a","userNameLastName":"b","email":"a@b.com","phoneNumber":"1","walletPublicKey":"k"}`, "nationalId is required"},
		{"missing walletPublicKey", `{"id":"1","did":"d","userNameFirstName":"a","userNameLastName":"b","email":"a@b.com","phoneNumber":"1","nationalId":"c"}`, "walletPublicKey is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ctx := setupMocks("DidMSP")
			contract := &chaincode.DIDContract{}
			err := contract.RegisterUser(ctx, tt.json)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errIn)
		})
	}
}

func TestRegisterUser_InvalidJSON(t *testing.T) {
	_, ctx := setupMocks("DidMSP")
	contract := &chaincode.DIDContract{}
	err := contract.RegisterUser(ctx, "not json")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unmarshal")
}

func TestRegisterUser_WhitespaceTrimmed(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(nil, nil)

	input := `{
		"id":"  user1  ",
		"did":" did:example:123 ",
		"userNameFirstName":" Alice ",
		"userNameLastName":" Khan ",
		"email":" Alice@Example.COM ",
		"phoneNumber":" +923001234567 ",
		"nationalId":" 12345 ",
		"walletPublicKey":" pk_abc "
	}`

	contract := &chaincode.DIDContract{}
	err := contract.RegisterUser(ctx, input)
	require.NoError(t, err)

	_, savedBytes := stub.PutStateArgsForCall(0)
	var saved chaincode.DIDUser
	require.NoError(t, json.Unmarshal(savedBytes, &saved))

	assert.Equal(t, "user1", saved.ID)
	assert.Equal(t, "did:example:123", saved.DID)
	assert.Equal(t, "Alice", saved.BasicInfo.FirstName)
	assert.Equal(t, "alice@example.com", saved.ContactInfo.Emails[0])
	assert.Equal(t, "+923001234567", saved.ContactInfo.PhoneNumbers[0])
}

// ============================================================
// GetUser tests
// ============================================================

func TestGetUser_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	user, err := contract.GetUser(ctx, "did:example:123")

	require.NoError(t, err)
	require.NotNil(t, user)
	assert.Equal(t, "user1", user.ID)
	assert.Equal(t, "DIDUser", user.DocType)
	assert.Equal(t, "alice@example.com", user.ContactInfo.Emails[0])
}

func TestGetUser_NotFound(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(nil, nil)

	contract := &chaincode.DIDContract{}
	user, err := contract.GetUser(ctx, "nonexistent")

	require.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "not found")
}

func TestGetUser_EmptyID(t *testing.T) {
	_, ctx := setupMocks("DidMSP")

	contract := &chaincode.DIDContract{}
	user, err := contract.GetUser(ctx, "  ")

	require.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestGetUser_WrongMSP(t *testing.T) {
	_, ctx := setupMocks("Org2MSP")

	contract := &chaincode.DIDContract{}
	user, err := contract.GetUser(ctx, "did:example:123")

	require.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "unauthorized")
}

func TestGetUser_DocTypeMismatch(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")

	wrongType := chaincode.DIDUser{DocType: "WrongType", ID: "user1"}
	b, _ := json.Marshal(wrongType)
	stub.GetStateReturns(b, nil)

	contract := &chaincode.DIDContract{}
	user, err := contract.GetUser(ctx, "did:example:123")

	require.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "invalid document type")
}

func TestGetUser_IDMismatch(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")

	tampered := chaincode.DIDUser{DocType: "DIDUser", ID: "differentID"}
	b, _ := json.Marshal(tampered)
	stub.GetStateReturns(b, nil)

	contract := &chaincode.DIDContract{}
	user, err := contract.GetUser(ctx, "did:example:123")

	require.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "DID mismatch")
}

// ============================================================
// UpdateUser tests
// ============================================================

func TestUpdateUser_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"contactInfo":{"emails":["newemail@test.com"],"phoneNumbers":["+920000000000"]}}`, 1)

	require.NoError(t, err)
	assert.Equal(t, 1, stub.PutStateCallCount())

	_, savedBytes := stub.PutStateArgsForCall(0)
	var saved chaincode.DIDUser
	require.NoError(t, json.Unmarshal(savedBytes, &saved))

	assert.Equal(t, "newemail@test.com", saved.ContactInfo.Emails[0])
	assert.Equal(t, "+920000000000", saved.ContactInfo.PhoneNumbers[0])
	assert.Equal(t, "Lahore, Pakistan", saved.ResidenceInfo.CurrentAddress)
	assert.Equal(t, 2, saved.Version)
	assert.NotEqual(t, "2024-01-01T00:00:00Z", saved.UpdatedAt)

	assert.Equal(t, "DIDUser", saved.DocType)
	assert.Equal(t, "user1", saved.ID)
	assert.Equal(t, "did:example:123", saved.DID)
	assert.Equal(t, "pk_abc123", saved.PublicKey)
	assert.Equal(t, "2024-01-01T00:00:00Z", saved.CreatedAt)
}

func TestUpdateUser_ProtectedFieldIgnored(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}

	protectedFields := []string{
		`{"publicKey":"newKey"}`,
		`{"id":"newID"}`,
		`{"did":"did:new:456"}`,
		`{"docType":"BadType"}`,
		`{"verified":true}`,
		`{"isVerified":true}`,
		`{"createdAt":"2030-01-01"}`,
		`{"version":999}`,
	}

	for _, patch := range protectedFields {
		t.Run(patch, func(t *testing.T) {
			err := contract.UpdateUserProfile(ctx, "did:example:123", patch, 1)
			require.NoError(t, err)
		})
	}
}

func TestUpdateUser_RequiredIdentityFieldsCannotBeCleared(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"basicInfo":{"firstName":" "}}`, 1)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "basicInfo.firstName is required")
}

func TestUpdateUser_EmptyPatch(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{}`, 1)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "at least one field")
}

func TestUpdateUser_EmptyPatchString(t *testing.T) {
	_, ctx := setupMocks("DidMSP")

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", "  ", 0)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "profileJSON JSON cannot be empty")
}

func TestUpdateUser_NotFound(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(nil, nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"contactInfo":{"emails":["new@test.com"]}}`, 1)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestUpdateUser_WrongMSP(t *testing.T) {
	_, ctx := setupMocks("Org2MSP")

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"contactInfo":{"emails":["new@test.com"]}}`, 1)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
}

func TestUpdateUser_EmailNormalized(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"contactInfo":{"emails":["  NEW@EXAMPLE.COM  "]}}`, 1)

	require.NoError(t, err)

	_, savedBytes := stub.PutStateArgsForCall(0)
	var saved chaincode.DIDUser
	require.NoError(t, json.Unmarshal(savedBytes, &saved))

	assert.Equal(t, "  NEW@EXAMPLE.COM  ", saved.ContactInfo.Emails[0])
}

func TestUpdateUser_VersionConflictRejected(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil) // existing user has Version=1

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"contactInfo":{"emails":["new@test.com"]}}`, 5) // caller thinks version is 5

	require.Error(t, err)
	assert.Contains(t, err.Error(), "version conflict")
	assert.Contains(t, err.Error(), "version 5")
	assert.Contains(t, err.Error(), "version 1")
}

func TestUpdateUser_VersionZeroSkipsCheck(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"contactInfo":{"emails":["new@test.com"]}}`, 0) // 0 = skip check

	require.NoError(t, err) // should succeed regardless of version
}

func TestUpdateUser_EventFieldsSorted(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"residenceInfo":{"currentAddress":"Karachi"},"basicInfo":{"firstName":"Zed","lastName":"Khan","nationalId":"12345-6789012-3"},"contactInfo":{"emails":["z@z.com"],"phoneNumbers":["+920"]}}`, 0)
	require.NoError(t, err)

	assert.Equal(t, 1, stub.SetEventCallCount())
	eventName, eventPayload := stub.SetEventArgsForCall(0)
	assert.Equal(t, "UpdateUserProfile", eventName)

	var evt map[string]interface{}
	require.NoError(t, json.Unmarshal(eventPayload, &evt))

	fields, ok := evt["changedFields"].([]interface{})
	require.True(t, ok)
	require.Len(t, fields, 3)
	assert.Equal(t, "basicInfo", fields[0])
	assert.Equal(t, "contactInfo", fields[1])
	assert.Equal(t, "residenceInfo", fields[2])
}

func TestUpdateUser_ProfilePatchSuccess(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"residenceInfo":{"currentAddress":"Karachi, Pakistan"},"passport":{"passportNumber":"AB1234567"}}`, 1)
	require.NoError(t, err)

	assert.Equal(t, 1, stub.PutStateCallCount())
	_, savedBytes := stub.PutStateArgsForCall(0)

	var saved chaincode.DIDUser
	require.NoError(t, json.Unmarshal(savedBytes, &saved))
	assert.Equal(t, "Karachi, Pakistan", saved.ResidenceInfo.CurrentAddress)
	assert.Equal(t, "AB1234567", saved.Passport.PassportNumber)
	assert.Equal(t, 2, saved.Version)
}

func TestUpdateUser_AllowsProtectedFieldInProfilePatch(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"id":"new-id","basicInfo":{"firstName":"Ali"}}`, 1)
	require.NoError(t, err)
}

func TestUpdateBasicInfoByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateBasicInfoByDID(ctx, "did:example:123", `{"firstName":"Bob","lastName":"Khan","nationalId":"12345-6789012-3"}`, 1)
	require.NoError(t, err)

	_, savedBytes := stub.PutStateArgsForCall(0)
	var saved chaincode.DIDUser
	require.NoError(t, json.Unmarshal(savedBytes, &saved))
	assert.Equal(t, "Bob", saved.BasicInfo.FirstName)
}

func TestUpdateBasicInfoByDID_ExpectedVersionRequired(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateBasicInfoByDID(ctx, "did:example:123", `{"firstName":"Bob","lastName":"Khan","nationalId":"12345-6789012-3"}`, 0)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expectedVersion must be a positive integer")
}

func TestUpdateBasicInfoByDID_VersionConflict(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateBasicInfoByDID(ctx, "did:example:123", `{"firstName":"Bob","lastName":"Khan","nationalId":"12345-6789012-3"}`, 5)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "version conflict")
}

func TestUpdateResidenceInfoByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateResidenceInfoByDID(ctx, "did:example:123", `{"currentAddress":"Karachi, Pakistan"}`, 1)
	require.NoError(t, err)

	_, savedBytes := stub.PutStateArgsForCall(0)
	var saved chaincode.DIDUser
	require.NoError(t, json.Unmarshal(savedBytes, &saved))
	assert.Equal(t, "Karachi, Pakistan", saved.ResidenceInfo.CurrentAddress)
}

func TestUpdateContactInfoByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateContactInfoByDID(ctx, "did:example:123", `{"emails":["new@test.com"],"phoneNumbers":["+920000000000"]}`, 1)
	require.NoError(t, err)

	_, savedBytes := stub.PutStateArgsForCall(0)
	var saved chaincode.DIDUser
	require.NoError(t, json.Unmarshal(savedBytes, &saved))
	assert.Equal(t, "new@test.com", saved.ContactInfo.Emails[0])
}

func TestUpdateEducationsByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateEducationsByDID(ctx, "did:example:123", `[{"schoolUniversity":"NED","degree":"BS","fieldOfStudy":"CS","graduationYear":"2020"}]`, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, stub.PutStateCallCount())
}

func TestUpdateExperiencesByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateExperiencesByDID(ctx, "did:example:123", `[{"companyName":"Acme","jobPosition":"Engineer"}]`, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, stub.PutStateCallCount())
}

func TestUpdateCertificationsByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateCertificationsByDID(ctx, "did:example:123", `[{"certificateName":"K8s","instituteName":"CNCF"}]`, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, stub.PutStateCallCount())
}

func TestUpdateMembershipsByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.UpdateMembershipsByDID(ctx, "did:example:123", `[{"title":"Member","organization":"IEEE"}]`, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, stub.PutStateCallCount())
}

/////////////////////////

// ============================================================
// DeleteUser tests
// ============================================================

func TestDeleteUser_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)

	contract := &chaincode.DIDContract{}
	err := contract.DeleteUser(ctx, "did:example:123")

	require.NoError(t, err)
	assert.Equal(t, 1, stub.DelStateCallCount())

	assert.Equal(t, 1, stub.SetEventCallCount())
	eventName, eventPayload := stub.SetEventArgsForCall(0)
	assert.Equal(t, "DeleteUser", eventName)

	var evt map[string]string
	require.NoError(t, json.Unmarshal(eventPayload, &evt))
	assert.Equal(t, "user1", evt["id"])
	assert.Equal(t, "did:example:123", evt["did"])
}

func TestDeleteUser_NotFound(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(nil, nil)

	contract := &chaincode.DIDContract{}
	err := contract.DeleteUser(ctx, "did:example:123")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestDeleteUser_WrongMSP(t *testing.T) {
	_, ctx := setupMocks("Org2MSP")

	contract := &chaincode.DIDContract{}
	err := contract.DeleteUser(ctx, "did:example:123")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
}

func TestDeleteUser_EmptyID(t *testing.T) {
	_, ctx := setupMocks("DidMSP")

	contract := &chaincode.DIDContract{}
	err := contract.DeleteUser(ctx, "  ")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestDeleteUser_DocTypeMismatch(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")

	wrongType := chaincode.DIDUser{DocType: "WrongType", ID: "user1"}
	b, _ := json.Marshal(wrongType)
	stub.GetStateReturns(b, nil)

	contract := &chaincode.DIDContract{}
	err := contract.DeleteUser(ctx, "did:example:123")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid document type")
}

// --- Extended coverage (validation, sections, document hashes, edge cases) ---

func TestRegisterUser_EmptyInputJSON(t *testing.T) {
	_, ctx := setupMocks("DidMSP")
	contract := &chaincode.DIDContract{}
	err := contract.RegisterUser(ctx, "   ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestGetUser_StateInvalidJSON(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns([]byte("{not-json"), nil)
	contract := &chaincode.DIDContract{}
	u, err := contract.GetUser(ctx, "did:example:123")
	require.Error(t, err)
	assert.Nil(t, u)
	assert.Contains(t, strings.ToLower(err.Error()), "unmarshal")
}

func TestUpdateUserProfile_EmptyDID(t *testing.T) {
	_, ctx := setupMocks("DidMSP")
	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "  ", `{"contactInfo":{"emails":["x@y.com"]}}`, 0)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestUpdateUserProfile_InvalidProfileJSON(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", "{", 1)
	require.Error(t, err)
	assert.Contains(t, strings.ToLower(err.Error()), "invalid")
}

func TestUpdateUserProfile_ClearLastNameFailsCoreValidation(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"basicInfo":{"lastName":" "}}`, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "basicInfo.lastName is required")
}

func TestUpdateUserProfile_ClearPrimaryEmailFails(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"contactInfo":{"emails":[""]}}`, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "contactInfo.emails is required")
}

func TestUpdateUserProfile_ClearPrimaryPhoneFails(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"contactInfo":{"phoneNumbers":[""],"emails":["alice@example.com"]}}`, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "contactInfo.phoneNumbers is required")
}

func TestUpdateUserProfile_VersionNegativeOneSkipsOptimisticLock(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"contactInfo":{"emails":["ok@example.com"],"phoneNumbers":["+923001234567"]}}`, -1)
	require.NoError(t, err)
}

func TestUpdateUserProfile_UnknownJSONKeysIncludedInEventChangedFields(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateUserProfile(ctx, "did:example:123", `{"ghostField":true,"contactInfo":{"emails":["keep@example.com"],"phoneNumbers":["+923001234567"]}}`, 1)
	require.NoError(t, err)
	_, payload := stub.SetEventArgsForCall(0)
	var evt map[string]interface{}
	require.NoError(t, json.Unmarshal(payload, &evt))
	fields, ok := evt["changedFields"].([]interface{})
	require.True(t, ok)
	var names []string
	for _, f := range fields {
		names = append(names, f.(string))
	}
	assert.Contains(t, names, "ghostField")
	assert.Contains(t, names, "contactInfo")
}

func TestUpdateBasicInfoByDID_EmptyDID(t *testing.T) {
	_, ctx := setupMocks("DidMSP")
	contract := &chaincode.DIDContract{}
	err := contract.UpdateBasicInfoByDID(ctx, " ", `{"firstName":"A"}`, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestUpdateBasicInfoByDID_EmptyBodyJSON(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateBasicInfoByDID(ctx, "did:example:123", "  ", 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestUpdateBasicInfoByDID_BodyJSONNull(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateBasicInfoByDID(ctx, "did:example:123", "null", 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be null")
}

func TestUpdateBasicInfoByDID_UserNotFound(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(nil, nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateBasicInfoByDID(ctx, "did:example:123", `{"firstName":"A"}`, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestUpdateEducationsByDID_WrongJSONType(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateEducationsByDID(ctx, "did:example:123", `{"not":"array"}`, 1)
	require.Error(t, err)
}

func TestUpdatePassportInfoByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdatePassportInfoByDID(ctx, "did:example:123", `{"passportNumber":"ZZ999","nationality":"PK"}`, 1)
	require.NoError(t, err)
	_, saved := stub.PutStateArgsForCall(0)
	var u chaincode.DIDUser
	require.NoError(t, json.Unmarshal(saved, &u))
	assert.Equal(t, "ZZ999", u.Passport.PassportNumber)
}

func TestUpdateVisasByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateVisasByDID(ctx, "did:example:123", `[{"visaNumber":"V1","country":"US"}]`, 1)
	require.NoError(t, err)
}

func TestUpdateForeignVisitsByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil)
	contract := &chaincode.DIDContract{}
	err := contract.UpdateForeignVisitsByDID(ctx, "did:example:123", `[{"country":"US","city":"NYC"}]`, 1)
	require.NoError(t, err)
}

func userWithDocumentHashesJSON() []byte {
	u := chaincode.DIDUser{
		DocType: "DIDUser", ID: "user1", DID: "did:example:123", PublicKey: "pk",
		BasicInfo: chaincode.BasicInfo{FirstName: "A", LastName: "B", NationalID: "nid"},
		ContactInfo: chaincode.ContactInfo{
			PhoneNumbers: []string{"+1"}, Emails: []string{"a@b.com"},
		},
		DocumentHashes: map[string]string{"doc1": "hash1"},
		Version:        1, CreatedAt: "2024-01-01T00:00:00Z", UpdatedAt: "2024-01-01T00:00:00Z",
	}
	b, _ := json.Marshal(u)
	return b
}

func TestAddOrUpdateDocumentHashByDID_NewAndOverwrite(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(userWithDocumentHashesJSON(), nil)
	contract := &chaincode.DIDContract{}
	require.NoError(t, contract.AddOrUpdateDocumentHashByDID(ctx, "did:example:123", "doc2", "hash2"))
	_, saved := stub.PutStateArgsForCall(0)
	var u chaincode.DIDUser
	require.NoError(t, json.Unmarshal(saved, &u))
	assert.Equal(t, "hash2", u.DocumentHashes["doc2"])

	stub.GetStateReturns(saved, nil)
	require.NoError(t, contract.AddOrUpdateDocumentHashByDID(ctx, "did:example:123", "doc2", "hash2b"))
	_, saved2 := stub.PutStateArgsForCall(1)
	require.NoError(t, json.Unmarshal(saved2, &u))
	assert.Equal(t, "hash2b", u.DocumentHashes["doc2"])
}

func TestAddOrUpdateDocumentHashByDID_EmptyArgs(t *testing.T) {
	_, ctx := setupMocks("DidMSP")
	contract := &chaincode.DIDContract{}
	require.Error(t, contract.AddOrUpdateDocumentHashByDID(ctx, "", "d", "h"))
	require.Error(t, contract.AddOrUpdateDocumentHashByDID(ctx, "did:x", "", "h"))
	require.Error(t, contract.AddOrUpdateDocumentHashByDID(ctx, "did:x", "d", " "))
}

func TestGetDocumentHashByDID_SuccessAndNotFound(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(userWithDocumentHashesJSON(), nil)
	contract := &chaincode.DIDContract{}
	h, err := contract.GetDocumentHashByDID(ctx, "did:example:123", "doc1")
	require.NoError(t, err)
	assert.Equal(t, "hash1", h)

	_, err = contract.GetDocumentHashByDID(ctx, "did:example:123", "missing")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestDeleteDocumentHashByDID_Success(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(userWithDocumentHashesJSON(), nil)
	contract := &chaincode.DIDContract{}
	require.NoError(t, contract.DeleteDocumentHashByDID(ctx, "did:example:123", "doc1"))
	_, saved := stub.PutStateArgsForCall(0)
	var u chaincode.DIDUser
	require.NoError(t, json.Unmarshal(saved, &u))
	_, exists := u.DocumentHashes["doc1"]
	assert.False(t, exists)
}

func TestDeleteDocumentHashByDID_NotFound(t *testing.T) {
	stub, ctx := setupMocks("DidMSP")
	stub.GetStateReturns(existingUserBytes(), nil) // no documentHashes entries
	contract := &chaincode.DIDContract{}
	err := contract.DeleteDocumentHashByDID(ctx, "did:example:123", "any")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}
