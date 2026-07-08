package businessprofile_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hyperledger/fabric-protos-go-apiv2/ledger/queryresult"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	businessprofile "github.com/swati-technologies/did-production/chaincode-go/business-profile"
	"github.com/swati-technologies/did-production/chaincode-go/mocks"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func setupBusinessMocks(mspID string) (*mocks.ChaincodeStub, *mocks.TransactionContext) {
	stub := &mocks.ChaincodeStub{}
	ctx := &mocks.TransactionContext{}
	identity := &mocks.ClientIdentity{}

	identity.GetMSPIDReturns(mspID, nil)
	ctx.GetStubReturns(stub)
	ctx.GetClientIdentityReturns(identity)

	stub.CreateCompositeKeyReturns("BusinessProfile\x00did:example:biz-1\x00biz-1\x00", nil)
	stub.GetTxTimestampReturns(&timestamppb.Timestamp{Seconds: 1700000000}, nil)

	return stub, ctx
}

func validBusinessJSON() string {
	return `{
		"businessID":"biz-1",
		"userDID":"did:example:biz-1",
		"businessIdentity":{
			"country":"Pakistan",
			"state":"Punjab",
			"city":"Lahore",
			"businessType":"Private Limited",
			"businessName":"Acme Labs",
			"businessLogo":"https://cdn.example.com/brands/acme/logo.png",
			"addressLine1":"Street 1",
			"addressLine2":"Block A",
			"postalCode":"54000",
			"officeType":"Head Office",
			"coordinates":"31.5204,74.3587"
		},
		"categories":{
			"businessIntroduction":"Technology services",
			"selectedCategories":["Technology"],
			"selectedSubCategories":["Software"]
		},
		"legalRegistration":{
			"registrationCertificateNo":"REG-123",
			"issueDate":"2024-01-10",
			"status":"Active",
			"documentHash":"hash-reg-1"
		},
		"ownershipControl":[
			{
				"fullName":"John Doe",
				"cnicNumber":"35202-1234567-1",
				"ownershipPct":"60",
				"contactNumber":"+923001112233",
				"emailAddress":"john@example.com"
			}
		],
		"documents":{
			"items":[
				{"documentName":"Tax Certificate","documentHash":"hash-doc-1"}
			]
		}
	}`
}

func existingBusinessBytes() []byte {
	profile := businessprofile.BusinessProfile{
		DocType:    "BusinessProfile",
		BusinessID: "biz-1",
		UserDID:    "did:example:biz-1",
		BusinessIdentity: businessprofile.BusinessIdentity{
			Country:      "Pakistan",
			State:        "Punjab",
			City:         "Lahore",
			BusinessType: "Private Limited",
			BusinessName: "Acme Labs",
			BusinessLogo: "https://cdn.example.com/brands/acme/logo.png",
			AddressLine1: "Street 1",
			AddressLine2: "Block A",
			PostalCode:   "54000",
			OfficeType:   "Head Office",
			Coordinates:  "31.5204,74.3587",
		},
		Categories: businessprofile.CategoriesSection{
			BusinessIntroduction:  "Technology services",
			SelectedCategories:    []string{"Technology"},
			SelectedSubCategories: []string{"Software"},
		},
		LegalRegistration: businessprofile.LegalRegistration{
			RegistrationCertificateNo: "REG-123",
			IssueDate:                 "2024-01-10",
			Status:                    "Active",
			RegistrationCertificate:   "hash-reg-1",
		},
		OwnershipControl: []businessprofile.OwnerShareholder{
			{
				FullName:      "John Doe",
				CNICNumber:    "35202-1234567-1",
				OwnershipPct:  "60",
				ContactNumber: "+923001112233",
				EmailAddress:  "john@example.com",
			},
		},
		Documents: businessprofile.AdditionalDocuments{
			Items: []businessprofile.BusinessDocument{
				{DocumentName: "Tax Certificate", DocumentHash: "hash-doc-1"},
			},
		},
		CreatedAt: "2024-01-01T00:00:00Z",
		UpdatedAt: "2024-01-01T00:00:00Z",
		Version:   1,
	}

	b, _ := json.Marshal(profile)
	return b
}

func TestCreateBusinessProfile_Success(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(nil, nil)

	contract := &businessprofile.BusinessProfileContract{}
	err := contract.CreateBusinessProfile(ctx, validBusinessJSON())
	require.NoError(t, err)

	// Two PutState calls: the business profile and the UserBusinessIndex row.
	assert.Equal(t, 2, stub.PutStateCallCount())
	assert.Equal(t, 1, stub.SetEventCallCount())

	eventName, _ := stub.SetEventArgsForCall(0)
	assert.Equal(t, "CreateBusinessProfile", eventName)

	_, savedBytes := stub.PutStateArgsForCall(0)
	var saved businessprofile.BusinessProfile
	require.NoError(t, json.Unmarshal(savedBytes, &saved))
	assert.Equal(t, "BusinessProfile", saved.DocType)
	assert.Equal(t, "biz-1", saved.BusinessID)
	assert.Equal(t, "did:example:biz-1", saved.UserDID)
	assert.Equal(t, 1, saved.Version)
	assert.NotEmpty(t, saved.CreatedAt)
	assert.NotEmpty(t, saved.UpdatedAt)
}

func TestCreateBusinessProfile_Duplicate(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)

	contract := &businessprofile.BusinessProfileContract{}
	err := contract.CreateBusinessProfile(ctx, validBusinessJSON())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestCreateBusinessProfile_WrongMSP(t *testing.T) {
	_, ctx := setupBusinessMocks("Org2MSP")

	contract := &businessprofile.BusinessProfileContract{}
	err := contract.CreateBusinessProfile(ctx, validBusinessJSON())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
}

func TestGetBusinessProfile_Success(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)

	contract := &businessprofile.BusinessProfileContract{}
	profile, err := contract.GetBusinessProfile(ctx, "did:example:biz-1", "biz-1")
	require.NoError(t, err)
	require.NotNil(t, profile)
	assert.Equal(t, "BusinessProfile", profile.DocType)
	assert.Equal(t, "biz-1", profile.BusinessID)
}

func TestGetBusinessProfile_NotFound(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(nil, nil)

	contract := &businessprofile.BusinessProfileContract{}
	profile, err := contract.GetBusinessProfile(ctx, "did:example:biz-1", "biz-1")
	require.Error(t, err)
	assert.Nil(t, profile)
	assert.Contains(t, err.Error(), "not found")
}

func TestUpdateBusinessProfile_Success(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)

	updatedJSON := `{
		"businessID":"biz-1",
		"userDID":"did:example:biz-1",
		"businessIdentity":{
			"country":"Pakistan",
			"state":"Punjab",
			"city":"Lahore",
			"businessType":"Private Limited",
			"businessName":"Acme Labs Updated",
			"businessLogo":"https://cdn.example.com/brands/acme/logo2.png",
			"addressLine1":"Street 2",
			"addressLine2":"Block B",
			"postalCode":"54000",
			"officeType":"Branch",
			"coordinates":"31.5204,74.3587"
		},
		"categories":{
			"businessIntroduction":"Technology services updated",
			"selectedCategories":["Technology"],
			"selectedSubCategories":["Software"]
		},
		"legalRegistration":{
			"registrationCertificateNo":"REG-123",
			"issueDate":"2024-01-10",
			"status":"Active",
			"documentHash":"hash-reg-1"
		},
		"ownershipControl":[
			{
				"fullName":"John Doe",
				"cnicNumber":"35202-1234567-1",
				"ownershipPct":"60",
				"contactNumber":"+923001112233",
				"emailAddress":"john@example.com"
			}
		],
		"documents":{
			"items":[
				{"documentName":"Tax Certificate","documentHash":"hash-doc-1"}
			]
		}
	}`

	contract := &businessprofile.BusinessProfileContract{}
	err := contract.UpdateBusinessProfile(ctx, "did:example:biz-1", "biz-1", updatedJSON, 1)
	require.NoError(t, err)

	assert.Equal(t, 1, stub.PutStateCallCount())
	assert.Equal(t, 1, stub.SetEventCallCount())
	eventName, _ := stub.SetEventArgsForCall(0)
	assert.Equal(t, "UpdateBusinessProfile", eventName)

	_, savedBytes := stub.PutStateArgsForCall(0)
	var saved businessprofile.BusinessProfile
	require.NoError(t, json.Unmarshal(savedBytes, &saved))
	assert.Equal(t, "Acme Labs Updated", saved.BusinessIdentity.BusinessName)
	assert.Equal(t, 2, saved.Version)
	assert.Equal(t, "2024-01-01T00:00:00Z", saved.CreatedAt)
}

func TestUpdateBusinessProfile_VersionConflict(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)

	contract := &businessprofile.BusinessProfileContract{}
	err := contract.UpdateBusinessProfile(ctx, "did:example:biz-1", "biz-1", validBusinessJSON(), 9)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "version conflict")
}

func TestDeleteBusinessProfile_Success(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)

	contract := &businessprofile.BusinessProfileContract{}
	err := contract.DeleteBusinessProfile(ctx, "did:example:biz-1", "biz-1")
	require.NoError(t, err)

	assert.Equal(t, 1, stub.DelStateCallCount())
	assert.Equal(t, 1, stub.SetEventCallCount())
	eventName, _ := stub.SetEventArgsForCall(0)
	assert.Equal(t, "DeleteBusinessProfile", eventName)
}

func TestCreateBusinessProfile_BusinessLogoDataURLRejected(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(nil, nil)
	base := validBusinessJSON()
	bad := strings.Replace(base, `"https://cdn.example.com/brands/acme/logo.png"`, `"data:image/png;base64,ABCDEF=="`, 1)
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.CreateBusinessProfile(ctx, bad)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "data URL")
}

func TestCreateBusinessProfile_EmptyJSON(t *testing.T) {
	_, ctx := setupBusinessMocks("DidMSP")
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.CreateBusinessProfile(ctx, "   ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestCreateBusinessProfile_InvalidJSON(t *testing.T) {
	_, ctx := setupBusinessMocks("DidMSP")
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.CreateBusinessProfile(ctx, "{")
	require.Error(t, err)
	assert.Contains(t, strings.ToLower(err.Error()), "unmarshal")
}

func TestCreateBusinessProfile_ValidationFieldMissing(t *testing.T) {
	base := validBusinessJSON()
	tests := []struct {
		name    string
		patchFn func(string) string
		substr  string
	}{
		{"missing businessID", func(s string) string { return strings.Replace(s, `"businessID":"biz-1"`, `"businessID":""`, 1) }, "businessID is required"},
		{"missing userDID", func(s string) string { return strings.Replace(s, `"userDID":"did:example:biz-1"`, `"userDID":""`, 1) }, "userDID is required"},
		{"missing country", func(s string) string { return strings.Replace(s, `"country":"Pakistan"`, `"country":""`, 1) }, "Country is required"},
		{"missing businessLogo", func(s string) string { return strings.Replace(s, `"businessLogo":"https://cdn.example.com/brands/acme/logo.png"`, `"businessLogo":""`, 1) }, "businessLogo is required"},
		{"missing coordinates", func(s string) string {
			return strings.Replace(s, `"coordinates":"31.5204,74.3587"`, `"coordinates":""`, 1)
		}, "coordinates is required"},
		{"empty selectedCategories", func(s string) string {
			return strings.Replace(s, `"selectedCategories":["Technology"]`, `"selectedCategories":[]`, 1)
		}, "selectedCategories is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub, ctx := setupBusinessMocks("DidMSP")
			stub.GetStateReturns(nil, nil)
			patched := tt.patchFn(base)
			contract := &businessprofile.BusinessProfileContract{}
			err := contract.CreateBusinessProfile(ctx, patched)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.substr)
		})
	}
}

func TestCreateBusinessProfile_EmptyDocumentItems(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(nil, nil)
	var root map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(validBusinessJSON()), &root))
	var docs map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(root["documents"], &docs))
	docs["items"] = json.RawMessage("[]")
	docsBytes, err := json.Marshal(docs)
	require.NoError(t, err)
	root["documents"] = json.RawMessage(docsBytes)
	patchedBytes, err := json.Marshal(root)
	require.NoError(t, err)

	contract := &businessprofile.BusinessProfileContract{}
	err = contract.CreateBusinessProfile(ctx, string(patchedBytes))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "documents is required")
}

func TestGetBusinessProfile_EmptyPathParams(t *testing.T) {
	_, ctx := setupBusinessMocks("DidMSP")
	contract := &businessprofile.BusinessProfileContract{}
	_, err := contract.GetBusinessProfile(ctx, "", "biz-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")

	_, err = contract.GetBusinessProfile(ctx, "did:example:biz-1", "  ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "businessID")
}

func TestGetBusinessProfile_WrongMSP(t *testing.T) {
	stub, ctx := setupBusinessMocks("Org2MSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)
	contract := &businessprofile.BusinessProfileContract{}
	_, err := contract.GetBusinessProfile(ctx, "did:example:biz-1", "biz-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
}

func TestGetBusinessProfile_StoredBusinessIDMismatch(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	p := businessprofile.BusinessProfile{
		DocType: "BusinessProfile", BusinessID: "other", UserDID: "did:example:biz-1",
		BusinessIdentity: businessprofile.BusinessIdentity{
			Country: "P", State: "S", City: "C", BusinessType: "T", BusinessName: "N", BusinessLogo: "L",
			AddressLine1: "A1", PostalCode: "P", OfficeType: "O", Coordinates: "0,0",
		},
		Categories:        businessprofile.CategoriesSection{BusinessIntroduction: "I", SelectedCategories: []string{"x"}, SelectedSubCategories: []string{"y"}},
		LegalRegistration: businessprofile.LegalRegistration{RegistrationCertificateNo: "r", IssueDate: "d", Status: "s", RegistrationCertificate: "h"},
		OwnershipControl:  []businessprofile.OwnerShareholder{{FullName: "f", CNICNumber: "c", OwnershipPct: "1", ContactNumber: "p"}},
		Documents:         businessprofile.AdditionalDocuments{Items: []businessprofile.BusinessDocument{{DocumentName: "n", DocumentHash: "h"}}},
	}
	b, _ := json.Marshal(p)
	stub.GetStateReturns(b, nil)
	contract := &businessprofile.BusinessProfileContract{}
	_, err := contract.GetBusinessProfile(ctx, "did:example:biz-1", "biz-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestUpdateBusinessProfile_EmptyJSON(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.UpdateBusinessProfile(ctx, "did:example:biz-1", "biz-1", " ", 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestUpdateBusinessProfile_NotFound(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(nil, nil)
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.UpdateBusinessProfile(ctx, "did:example:biz-1", "biz-1", validBusinessJSON(), 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestUpdateBusinessProfile_BusinessIDMismatchBody(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)
	bad := strings.Replace(validBusinessJSON(), `"businessID":"biz-1"`, `"businessID":"biz-OTHER"`, 1)
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.UpdateBusinessProfile(ctx, "did:example:biz-1", "biz-1", bad, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "businessID mismatch")
}

func TestUpdateBusinessProfile_UserDIDMismatchBody(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)
	bad := strings.Replace(validBusinessJSON(), `"userDID":"did:example:biz-1"`, `"userDID":"did:other:person"`, 1)
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.UpdateBusinessProfile(ctx, "did:example:biz-1", "biz-1", bad, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "userDID mismatch")
}

func TestUpdateBusinessProfile_ExpectedVersionZeroSkipsCheck(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)
	updated := strings.Replace(validBusinessJSON(), `"businessName":"Acme Labs"`, `"businessName":"V0OK"`, 1)
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.UpdateBusinessProfile(ctx, "did:example:biz-1", "biz-1", updated, 0)
	require.NoError(t, err)
}

func TestUpdateBusinessProfile_InvalidJSON(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(existingBusinessBytes(), nil)
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.UpdateBusinessProfile(ctx, "did:example:biz-1", "biz-1", "{", 1)
	require.Error(t, err)
}

func TestDeleteBusinessProfile_NotFound(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	stub.GetStateReturns(nil, nil)
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.DeleteBusinessProfile(ctx, "did:example:biz-1", "biz-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestDeleteBusinessProfile_EmptyDID(t *testing.T) {
	_, ctx := setupBusinessMocks("DidMSP")
	contract := &businessprofile.BusinessProfileContract{}
	err := contract.DeleteBusinessProfile(ctx, " ", "biz-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestGetBusinessesByUserDID_Success(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	idx := businessprofile.UserBusinessIndex{DocType: "BusinessProfile", UserDID: "did:example:biz-1", BusinessIDs: []string{"biz-1"}}
	idxBytes, _ := json.Marshal(idx)

	stub.CreateCompositeKeyStub = func(objectType string, attrs []string) (string, error) {
		if len(attrs) == 1 {
			return "idx-key-" + attrs[0], nil
		}
		return "prof-key-" + attrs[0] + "-" + attrs[1], nil
	}
	stub.GetStateStub = func(key string) ([]byte, error) {
		if strings.HasPrefix(key, "idx-key-") {
			return idxBytes, nil
		}
		if strings.HasPrefix(key, "prof-key-") {
			return existingBusinessBytes(), nil
		}
		return nil, nil
	}

	contract := &businessprofile.BusinessProfileContract{}
	list, err := contract.GetBusinessesByUserDID(ctx, "did:example:biz-1")
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "biz-1", list[0].BusinessID)
}

func TestGetBusinessesByUserDID_StaleIndexSkippedNoEvent(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	idx := businessprofile.UserBusinessIndex{DocType: "BusinessProfile", UserDID: "did:example:biz-1", BusinessIDs: []string{"biz-1", "ghost-biz"}}
	idxBytes, _ := json.Marshal(idx)

	stub.CreateCompositeKeyStub = func(objectType string, attrs []string) (string, error) {
		if len(attrs) == 1 {
			return "idx-key-" + attrs[0], nil
		}
		return "prof-key-" + attrs[0] + "-" + attrs[1], nil
	}
	stub.GetStateStub = func(key string) ([]byte, error) {
		if strings.HasPrefix(key, "idx-key-") {
			return idxBytes, nil
		}
		if strings.Contains(key, "ghost-biz") {
			return nil, nil
		}
		if strings.Contains(key, "biz-1") {
			return existingBusinessBytes(), nil
		}
		return nil, nil
	}

	contract := &businessprofile.BusinessProfileContract{}
	list, err := contract.GetBusinessesByUserDID(ctx, "did:example:biz-1")
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, 0, stub.SetEventCallCount(), "read path must not emit chaincode events")
}

func TestRepairUserBusinessIndex_AddsAndRemovesIDs(t *testing.T) {
	stub, ctx := setupBusinessMocks("DidMSP")
	idx := businessprofile.UserBusinessIndex{DocType: "BusinessProfile", UserDID: "did:example:biz-1", BusinessIDs: []string{"biz-1", "ghost"}}
	idxBytes, _ := json.Marshal(idx)

	iter := &mocks.StateQueryIterator{}
	iter.HasNextReturnsOnCall(0, true)
	iter.HasNextReturnsOnCall(1, false)
	iter.NextReturnsOnCall(0, &queryresult.KV{Key: "row1", Value: existingBusinessBytes()}, nil)

	stub.CreateCompositeKeyStub = func(objectType string, attrs []string) (string, error) {
		if len(attrs) == 1 {
			return "idx-key-" + attrs[0], nil
		}
		return "prof-key-" + attrs[0] + "-" + attrs[1], nil
	}
	stub.GetStateStub = func(key string) ([]byte, error) {
		if strings.HasPrefix(key, "idx-key-") {
			return idxBytes, nil
		}
		return nil, nil
	}
	stub.GetStateByPartialCompositeKeyReturns(iter, nil)
	stub.SplitCompositeKeyStub = func(key string) (string, []string, error) {
		return "BusinessProfile", []string{"did:example:biz-1", "biz-1"}, nil
	}

	contract := &businessprofile.BusinessProfileContract{}
	res, err := contract.RepairUserBusinessIndex(ctx, "did:example:biz-1")
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.Contains(t, res.Removed, "ghost")
	assert.Contains(t, res.After, "biz-1")
	assert.True(t, res.Repaired)
	assert.GreaterOrEqual(t, res.ScannedRecords, 1)
}

func TestRepairUserBusinessIndex_EmptyDID(t *testing.T) {
	_, ctx := setupBusinessMocks("DidMSP")
	contract := &businessprofile.BusinessProfileContract{}
	_, err := contract.RepairUserBusinessIndex(ctx, " ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot be empty")
}
