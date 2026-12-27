// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package windowscrypt

import "syscall"

type (
	Handle                      = syscall.Handle
	Pointer                     = syscall.Pointer
	Filetime                    = syscall.Filetime
	CertContext                 = syscall.CertContext
	CertChainContext            = syscall.CertChainContext
	CertSimpleChain             = syscall.CertSimpleChain
	CertChainPara               = syscall.CertChainPara
	CertChainPolicyPara         = syscall.CertChainPolicyPara
	CertChainPolicyStatus       = syscall.CertChainPolicyStatus
	SSLExtraCertChainPolicyPara = syscall.SSLExtraCertChainPolicyPara
)

const (
	X509_ASN_ENCODING                           = syscall.X509_ASN_ENCODING
	PKCS_7_ASN_ENCODING                         = syscall.PKCS_7_ASN_ENCODING
	CERT_STORE_PROV_MEMORY                      = syscall.CERT_STORE_PROV_MEMORY
	CERT_STORE_DEFER_CLOSE_UNTIL_LAST_FREE_FLAG = syscall.CERT_STORE_DEFER_CLOSE_UNTIL_LAST_FREE_FLAG
	CERT_STORE_ADD_ALWAYS                       = syscall.CERT_STORE_ADD_ALWAYS
	CERT_TRUST_NO_ERROR                         = syscall.CERT_TRUST_NO_ERROR
	CERT_TRUST_IS_NOT_TIME_VALID                = syscall.CERT_TRUST_IS_NOT_TIME_VALID
	CERT_TRUST_IS_NOT_VALID_FOR_USAGE           = syscall.CERT_TRUST_IS_NOT_VALID_FOR_USAGE
	CERT_CHAIN_POLICY_SSL                       = syscall.CERT_CHAIN_POLICY_SSL
	CERT_E_EXPIRED                              = syscall.CERT_E_EXPIRED
	CERT_E_CN_NO_MATCH                          = syscall.CERT_E_CN_NO_MATCH
	CERT_E_UNTRUSTEDROOT                        = syscall.CERT_E_UNTRUSTEDROOT
	AUTHTYPE_SERVER                             = syscall.AUTHTYPE_SERVER
	USAGE_MATCH_TYPE_OR                         = syscall.USAGE_MATCH_TYPE_OR
	USAGE_MATCH_TYPE_AND                        = syscall.USAGE_MATCH_TYPE_AND
)

var (
	CertCreateCertificateContext     = syscall.CertCreateCertificateContext
	CertFreeCertificateContext       = syscall.CertFreeCertificateContext
	CertOpenStore                    = syscall.CertOpenStore
	CertCloseStore                   = syscall.CertCloseStore
	CertAddCertificateContextToStore = syscall.CertAddCertificateContextToStore
	CertGetCertificateChain          = syscall.CertGetCertificateChain
	CertFreeCertificateChain         = syscall.CertFreeCertificateChain
	CertVerifyCertificateChainPolicy = syscall.CertVerifyCertificateChainPolicy
	UTF16PtrFromString               = syscall.UTF16PtrFromString
	NsecToFiletime                   = syscall.NsecToFiletime
)

func Available() bool  { return true }
func InitError() error { return nil }
