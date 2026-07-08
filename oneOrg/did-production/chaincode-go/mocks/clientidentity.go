package mocks

import (
	"crypto/x509"
	"sync"
)

type ClientIdentity struct {
	GetIDStub        func() (string, error)
	getIDMutex       sync.RWMutex
	getIDArgsForCall []struct{}
	getIDReturns     struct {
		result1 string
		result2 error
	}

	GetMSPIDStub        func() (string, error)
	getMSPIDMutex       sync.RWMutex
	getMSPIDArgsForCall []struct{}
	getMSPIDReturns     struct {
		result1 string
		result2 error
	}

	GetAttributeValueStub        func(string) (string, bool, error)
	getAttributeValueMutex       sync.RWMutex
	getAttributeValueArgsForCall []struct{ attrName string }
	getAttributeValueReturns     struct {
		result1 string
		result2 bool
		result3 error
	}

	AssertAttributeValueStub        func(string, string) error
	assertAttributeValueMutex       sync.RWMutex
	assertAttributeValueArgsForCall []struct{ attrName, attrValue string }
	assertAttributeValueReturns     struct {
		result1 error
	}

	GetX509CertificateStub    func() (*x509.Certificate, error)
	getX509CertificateMutex   sync.RWMutex
	getX509CertificateReturns struct {
		result1 *x509.Certificate
		result2 error
	}
}

func (fake *ClientIdentity) GetID() (string, error) {
	fake.getIDMutex.Lock()
	fake.getIDArgsForCall = append(fake.getIDArgsForCall, struct{}{})
	stub := fake.GetIDStub
	fakeReturns := fake.getIDReturns
	fake.getIDMutex.Unlock()
	if stub != nil {
		return stub()
	}
	return fakeReturns.result1, fakeReturns.result2
}

func (fake *ClientIdentity) GetIDReturns(result1 string, result2 error) {
	fake.getIDMutex.Lock()
	defer fake.getIDMutex.Unlock()
	fake.getIDReturns = struct {
		result1 string
		result2 error
	}{result1, result2}
}

func (fake *ClientIdentity) GetMSPID() (string, error) {
	fake.getMSPIDMutex.Lock()
	fake.getMSPIDArgsForCall = append(fake.getMSPIDArgsForCall, struct{}{})
	stub := fake.GetMSPIDStub
	fakeReturns := fake.getMSPIDReturns
	fake.getMSPIDMutex.Unlock()
	if stub != nil {
		return stub()
	}
	return fakeReturns.result1, fakeReturns.result2
}

func (fake *ClientIdentity) GetMSPIDReturns(result1 string, result2 error) {
	fake.getMSPIDMutex.Lock()
	defer fake.getMSPIDMutex.Unlock()
	fake.getMSPIDReturns = struct {
		result1 string
		result2 error
	}{result1, result2}
}

func (fake *ClientIdentity) GetAttributeValue(attrName string) (string, bool, error) {
	fake.getAttributeValueMutex.Lock()
	fake.getAttributeValueArgsForCall = append(fake.getAttributeValueArgsForCall, struct{ attrName string }{attrName})
	stub := fake.GetAttributeValueStub
	fakeReturns := fake.getAttributeValueReturns
	fake.getAttributeValueMutex.Unlock()
	if stub != nil {
		return stub(attrName)
	}
	return fakeReturns.result1, fakeReturns.result2, fakeReturns.result3
}

func (fake *ClientIdentity) GetAttributeValueReturns(result1 string, result2 bool, result3 error) {
	fake.getAttributeValueMutex.Lock()
	defer fake.getAttributeValueMutex.Unlock()
	fake.getAttributeValueReturns = struct {
		result1 string
		result2 bool
		result3 error
	}{result1, result2, result3}
}

func (fake *ClientIdentity) AssertAttributeValue(attrName, attrValue string) error {
	fake.assertAttributeValueMutex.Lock()
	fake.assertAttributeValueArgsForCall = append(fake.assertAttributeValueArgsForCall, struct{ attrName, attrValue string }{attrName, attrValue})
	stub := fake.AssertAttributeValueStub
	fakeReturns := fake.assertAttributeValueReturns
	fake.assertAttributeValueMutex.Unlock()
	if stub != nil {
		return stub(attrName, attrValue)
	}
	return fakeReturns.result1
}

func (fake *ClientIdentity) GetX509Certificate() (*x509.Certificate, error) {
	fake.getX509CertificateMutex.Lock()
	stub := fake.GetX509CertificateStub
	fakeReturns := fake.getX509CertificateReturns
	fake.getX509CertificateMutex.Unlock()
	if stub != nil {
		return stub()
	}
	return fakeReturns.result1, fakeReturns.result2
}
