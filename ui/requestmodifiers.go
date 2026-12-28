package ui

import "github.com/lantervale/ember/internal/computed"

// RequestModifiers is how a url() asks for its picture or its font to be requested, beside its
// address: cross-origin(), referrer-policy() and integrity(). The zero value is
// a url() that says nothing of it.
type RequestModifiers = computed.RequestModifiers

// CrossOrigin is the mode of a request to another origin.
type CrossOrigin = computed.CrossOrigin

const (
	CrossOriginNone           = computed.CrossOriginNone
	CrossOriginAnonymous      = computed.CrossOriginAnonymous
	CrossOriginUseCredentials = computed.CrossOriginUseCredentials
)

// ReferrerPolicy is what a request says of the page it comes from, by the names of
// the Referrer Policy standard.
type ReferrerPolicy = computed.ReferrerPolicy

const (
	ReferrerPolicyNone                        = computed.ReferrerPolicyNone
	ReferrerPolicyNoReferrer                  = computed.ReferrerPolicyNoReferrer
	ReferrerPolicyNoReferrerWhenDowngrade     = computed.ReferrerPolicyNoReferrerWhenDowngrade
	ReferrerPolicySameOrigin                  = computed.ReferrerPolicySameOrigin
	ReferrerPolicyOrigin                      = computed.ReferrerPolicyOrigin
	ReferrerPolicyStrictOrigin                = computed.ReferrerPolicyStrictOrigin
	ReferrerPolicyOriginWhenCrossOrigin       = computed.ReferrerPolicyOriginWhenCrossOrigin
	ReferrerPolicyStrictOriginWhenCrossOrigin = computed.ReferrerPolicyStrictOriginWhenCrossOrigin
	ReferrerPolicyUnsafeURL                   = computed.ReferrerPolicyUnsafeURL
)
