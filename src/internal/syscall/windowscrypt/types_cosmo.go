// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package windowscrypt

import (
	"errors"
	"strings"
	"unicode/utf16"
)

type Handle uintptr
type Pointer *struct{}
type Filetime struct{ LowDateTime, HighDateTime uint32 }
type CertContext struct {
	EncodingType uint32
	EncodedCert  *byte
	Length       uint32
	CertInfo     Pointer
	Store        Handle
}
type CertTrustStatus struct{ ErrorStatus, InfoStatus uint32 }
type CertChainContext struct {
	Size                                                uint32
	TrustStatus                                         CertTrustStatus
	ChainCount                                          uint32
	Chains                                              **CertSimpleChain
	LowerQualityChainCount                              uint32
	LowerQualityChains                                  **CertChainContext
	HasRevocationFreshnessTime, RevocationFreshnessTime uint32
}
type CertSimpleChain struct {
	Size                                                uint32
	TrustStatus                                         CertTrustStatus
	NumElements                                         uint32
	Elements                                            **CertChainElement
	TrustListInfo                                       Pointer
	HasRevocationFreshnessTime, RevocationFreshnessTime uint32
}
type CertChainElement struct {
	Size                                            uint32
	CertContext                                     *CertContext
	TrustStatus                                     CertTrustStatus
	RevocationInfo, IssuanceUsage, ApplicationUsage Pointer
	ExtendedErrorInfo                               *uint16
}
type CertEnhKeyUsage struct {
	Length           uint32
	UsageIdentifiers **byte
}
type CertUsageMatch struct {
	Type  uint32
	Usage CertEnhKeyUsage
}
type CertChainPara struct {
	Size                                                                       uint32
	RequestedUsage                                                             CertUsageMatch
	RequstedIssuancePolicy                                                     CertUsageMatch
	URLRetrievalTimeout, CheckRevocationFreshnessTime, RevocationFreshnessTime uint32
	CacheResync                                                                *Filetime
}
type CertChainPolicyPara struct {
	Size, Flags     uint32
	ExtraPolicyPara Pointer
}
type SSLExtraCertChainPolicyPara struct {
	Size, AuthType, Checks uint32
	ServerName             *uint16
}
type CertChainPolicyStatus struct {
	Size, Error, ChainIndex, ElementIndex uint32
	ExtraPolicyStatus                     Pointer
}

const (
	X509_ASN_ENCODING                           = 0x00000001
	PKCS_7_ASN_ENCODING                         = 0x00010000
	CERT_STORE_PROV_MEMORY                      = 2
	CERT_STORE_DEFER_CLOSE_UNTIL_LAST_FREE_FLAG = 4
	CERT_STORE_ADD_ALWAYS                       = 4
	CERT_TRUST_NO_ERROR                         = 0
	CERT_TRUST_IS_NOT_TIME_VALID                = 1
	CERT_TRUST_IS_NOT_VALID_FOR_USAGE           = 0x10
	CERT_CHAIN_POLICY_SSL                       = 4
	CERT_E_EXPIRED                              = 0x800B0101
	CERT_E_CN_NO_MATCH                          = 0x800B010F
	CERT_E_UNTRUSTEDROOT                        = 0x800B0109
	AUTHTYPE_SERVER                             = 2
	USAGE_MATCH_TYPE_AND                        = 0
	USAGE_MATCH_TYPE_OR                         = 1
)

func UTF16PtrFromString(s string) (*uint16, error) {
	if strings.IndexByte(s, 0) >= 0 {
		return nil, errors.New("x509: NUL in Windows server name")
	}
	return &utf16.Encode([]rune(s + "\x00"))[0], nil
}

func NsecToFiletime(nsec int64) Filetime {
	n := nsec/100 + 116444736000000000
	return Filetime{uint32(n), uint32(n >> 32)}
}
