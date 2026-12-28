package computed

import "strings"

// CrossOrigin is the mode of a request to another origin: a url()'s
// cross-origin().
type CrossOrigin string

const (
	CrossOriginNone           CrossOrigin = ""
	CrossOriginAnonymous      CrossOrigin = "anonymous"
	CrossOriginUseCredentials CrossOrigin = "use-credentials"
)

// ReferrerPolicy is what a request says of the page it comes from: a url()'s
// referrer-policy(), by the names of the Referrer Policy standard.
type ReferrerPolicy string

const (
	ReferrerPolicyNone                        ReferrerPolicy = ""
	ReferrerPolicyNoReferrer                  ReferrerPolicy = "no-referrer"
	ReferrerPolicyNoReferrerWhenDowngrade     ReferrerPolicy = "no-referrer-when-downgrade"
	ReferrerPolicySameOrigin                  ReferrerPolicy = "same-origin"
	ReferrerPolicyOrigin                      ReferrerPolicy = "origin"
	ReferrerPolicyStrictOrigin                ReferrerPolicy = "strict-origin"
	ReferrerPolicyOriginWhenCrossOrigin       ReferrerPolicy = "origin-when-cross-origin"
	ReferrerPolicyStrictOriginWhenCrossOrigin ReferrerPolicy = "strict-origin-when-cross-origin"
	ReferrerPolicyUnsafeURL                   ReferrerPolicy = "unsafe-url"
)

// RequestModifiers is how a url() asks for its file to be requested, beside
// its address. The zero value asks for nothing.
type RequestModifiers struct {
	CrossOrigin    CrossOrigin
	ReferrerPolicy ReferrerPolicy
	// Integrity is the hashes the file must match one of, as an integrity
	// attribute writes them: "sha384-…".
	Integrity string
}

// A picture requested with modifiers is another picture than the one its
// address gives without, so it is named by both: requestPrefix, then each
// modifier and the address, a NUL between them. No address or hash read from a
// sheet holds a NUL, which CSS reads as U+FFFD.
const (
	requestSeparator = "\x00"
	requestPrefix    = "request" + requestSeparator
	requestParts     = 4
)

// RequestAddress names the picture of address requested with modifiers:
// address itself where there are none.
func RequestAddress(address string, modifiers RequestModifiers) string {
	if modifiers == (RequestModifiers{}) {
		return address
	}
	parts := []string{
		string(modifiers.CrossOrigin),
		string(modifiers.ReferrerPolicy),
		modifiers.Integrity,
		address,
	}

	return requestPrefix + strings.Join(parts, requestSeparator)
}

// RequestAt is the address and the modifiers of the picture name names, as
// RequestAddress took them; any other name is an address with no modifiers.
func RequestAt(name string) (string, RequestModifiers) {
	joined, modified := strings.CutPrefix(name, requestPrefix)
	if !modified {
		return name, RequestModifiers{}
	}
	parts := strings.SplitN(joined, requestSeparator, requestParts)
	if len(parts) != requestParts {
		return name, RequestModifiers{}
	}
	modifiers := RequestModifiers{
		CrossOrigin:    CrossOrigin(parts[0]),
		ReferrerPolicy: ReferrerPolicy(parts[1]),
		Integrity:      parts[2],
	}

	return parts[3], modifiers
}
