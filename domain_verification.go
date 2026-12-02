package myrasec

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// Values of DomainVerification.Blocker: why a domain is not verified.
const (
	// DomainVerificationBlockerForeignParent: the nearest verified domain above the name
	// belongs to another organization.
	DomainVerificationBlockerForeignParent = "foreign_parent"

	// DomainVerificationBlockerForeignChild: a verified domain or DNS zone of another
	// organization exists below the name.
	DomainVerificationBlockerForeignChild = "foreign_child"

	// DomainVerificationBlockerNameConflict: the name itself is a DNS record in a verified
	// domain of another organization.
	DomainVerificationBlockerNameConflict = "name_conflict"

	// DomainVerificationBlockerRecordConflict: a DNS record of the domain collides with a
	// record of a verified domain of another organization.
	DomainVerificationBlockerRecordConflict = "record_conflict"

	// DomainVerificationBlockerManualRevoked: the Myra support revoked the verification.
	// Only the support can verify the domain again.
	DomainVerificationBlockerManualRevoked = "manual_revoked"

	// DomainVerificationBlockerNeedsReview: the domain has no TXT record value to publish.
	// The Myra support has to verify it.
	DomainVerificationBlockerNeedsReview = "needs_review"
)

// Values of DomainVerification.LastCheckResult: the result of the last check for the TXT record.
const (
	// DomainVerificationResultNotChecked: no check has run yet.
	DomainVerificationResultNotChecked = "not_checked"

	// DomainVerificationResultNotFound: no TXT record was found at any of the record names.
	DomainVerificationResultNotFound = "not_found"

	// DomainVerificationResultWrongValue: a TXT record was found, but with another value.
	DomainVerificationResultWrongValue = "wrong_value"

	// DomainVerificationResultDNSError: the DNS lookup failed.
	DomainVerificationResultDNSError = "dns_error"

	// DomainVerificationResultFound: the TXT record was found with the expected value.
	DomainVerificationResultFound = "found"
)

// Values of DomainVerification.VerifiedBy: how a domain was verified.
const (
	// DomainVerifiedByTXT: the TXT record was found.
	DomainVerifiedByTXT = "txt"

	// DomainVerifiedByAgent: the Myra support verified the domain.
	DomainVerifiedByAgent = "agent"
)

// Values of Violation.Code in the APIError that CheckDomainVerificationContext returns when
// the API refuses to queue a check (status 409).
const (
	// DomainVerificationCodeAlreadyVerified: the domain is verified.
	DomainVerificationCodeAlreadyVerified = "DOMAIN_VERIFICATION_ALREADY_VERIFIED"

	// DomainVerificationCodeManualRevoked: the Myra support revoked the verification, only
	// the support can verify the domain again.
	DomainVerificationCodeManualRevoked = "DOMAIN_VERIFICATION_MANUAL_REVOKED"

	// DomainVerificationCodeTokenMissing: the domain has no TXT record value to publish, the
	// Myra support has to verify it.
	DomainVerificationCodeTokenMissing = "DOMAIN_VERIFICATION_TOKEN_MISSING" //nolint:gosec // G101: an error code of the API, not a credential

	// DomainVerificationCodeCheckedRecently: the last check ran less than a minute ago.
	// Request the check again later.
	DomainVerificationCodeCheckedRecently = "DOMAIN_VERIFICATION_CHECKED_RECENTLY"

	// DomainVerificationCodeVerificationMissing: the domain is not verified and has no
	// verification record, so there is no TXT record a check could look for.
	DomainVerificationCodeVerificationMissing = "DOMAIN_VERIFICATION_VERIFICATION_MISSING"
)

// getDomainVerificationMethods returns domain verification related API calls
func getDomainVerificationMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"getDomainVerification": {
			Name:               "getDomainVerification",
			Action:             "domains/%d/verification",
			Method:             http.MethodGet,
			Result:             DomainVerification{},
			ResponseDecodeFunc: decodeSingleElementResponse,
		},
		"checkDomainVerification": {
			Name:               "checkDomainVerification",
			Action:             "domains/%d/verification/check",
			Method:             http.MethodPost,
			ResponseDecodeFunc: decodeAcknowledgedResponse,
		},
	}
}

// decodeAcknowledgedResponse decodes the answer of a request the API only acknowledges: an
// envelope without an object. An error envelope is returned as an APIError, anything else
// is a success without a result.
func decodeAcknowledgedResponse(resp *http.Response, definition APIMethod) (any, error) {
	if _, err := decodeBaseResponse(resp); err != nil {
		return nil, err
	}

	return nil, nil
}

// DomainVerification is the verification status of a domain.
//
// A domain whose name overlaps with a verified domain of another organization is created
// pending verification: it is stored, but not published, until the TXT record described by
// RecordNames and RecordValue is found or the Myra support verifies the domain.
// The API omits attributes without a value. A domain that was verified on creation carries
// Verified, ForeignDescendantsExist and empty RecordNames and ConflictingNames only.
type DomainVerification struct {
	// Verified reports whether the domain is verified. Only verified domains are published
	// and get certificates.
	Verified bool `json:"verified" jsonschema:"Whether the domain is verified. Only verified domains are published and get certificates. Read-only."`

	// Blocker is the reason why the domain is pending, one of the DomainVerificationBlocker
	// constants. Empty for a verified domain.
	Blocker string `json:"blocker,omitempty" jsonschema:"Why the domain is pending. Possible values: 'foreign_parent', 'foreign_child', 'name_conflict', 'record_conflict', 'manual_revoked', 'needs_review'. Empty for a verified domain. Read-only."`

	// RecordNames are the names at which the TXT record may be published, in the order they
	// are checked. One of them is enough. Empty for a domain that was verified on creation.
	RecordNames []string `json:"recordNames,omitempty" jsonschema:"The names at which the verification TXT record may be published, in check order. Empty for a domain verified on creation. Read-only."`

	// RecordValue is the value of the TXT record to publish at one of the RecordNames.
	// Empty when the domain has none, the Myra support has to verify the domain then.
	RecordValue string `json:"recordValue,omitempty" jsonschema:"The value of the verification TXT record. Read-only."`

	// ConflictingNames are the DNS record names of this domain that another organization
	// holds too. Set for the blockers 'name_conflict' and 'record_conflict'. They have to be
	// resolved before a check can verify the domain.
	ConflictingNames []string `json:"conflictingNames,omitempty" jsonschema:"For the blockers 'name_conflict' and 'record_conflict': the DNS record names of this domain that another organization holds too. They have to be resolved before the next check can verify the domain. Read-only."`

	// ParentNSAtMyra reports whether the parent zone is delegated to the Myra name servers,
	// as seen by the last check. It tells where the TXT record belongs: in the DNS records
	// managed at Myra or at an external DNS provider. Nil until the first check.
	ParentNSAtMyra *bool `json:"parentNsAtMyra,omitempty" jsonschema:"Whether the parent zone is delegated to the Myra name servers, as seen by the last check. Unset until the first check. Read-only."`

	// LastCheckedAt is the time of the last check for the TXT record.
	LastCheckedAt *types.DateTime `json:"lastCheckedAt,omitempty" jsonschema:"When the TXT record was checked last (ISO 8601 format). Read-only."`

	// LastCheckResult is the result of the last check, one of the DomainVerificationResult
	// constants.
	LastCheckResult string `json:"lastCheckResult,omitempty" jsonschema:"The result of the last check. Possible values: 'not_checked', 'not_found', 'wrong_value', 'dns_error', 'found'. Read-only."`

	// VerifiedAt is the time the domain was verified. Nil for a pending domain and for a
	// domain that was verified on creation.
	VerifiedAt *types.DateTime `json:"verifiedAt,omitempty" jsonschema:"When the domain was verified (ISO 8601 format). Unset for a domain verified on creation. Read-only."`

	// VerifiedBy tells how the domain was verified: DomainVerifiedByTXT or
	// DomainVerifiedByAgent. Empty for a pending domain and for a domain that was verified
	// on creation.
	VerifiedBy string `json:"verifiedBy,omitempty" jsonschema:"How the domain was verified. Possible values: 'txt', 'agent'. Unset for a domain verified on creation. Read-only."`

	// ForeignDescendantsExist reports whether verified domains or DNS zones of other
	// organizations exist below this domain. The API evaluates it for verified domains only:
	// false on a pending domain does not prove that there are none.
	ForeignDescendantsExist bool `json:"foreignDescendantsExist" jsonschema:"Whether verified domains or DNS zones of other organizations exist below this domain. Only evaluated for verified domains. Read-only."`
}

// GetDomainVerificationContext returns the verification status of the domain with the given
// identifier. Reading the status does not trigger a check for the TXT record.
func (api *API) GetDomainVerificationContext(ctx context.Context, domainId int) (*DomainVerification, error) {
	if _, ok := api.methods["getDomainVerification"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "getDomainVerification")
	}

	definition := api.methods["getDomainVerification"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	result, err := api.call(ctx, definition, map[string]string{})
	if err != nil {
		return nil, err
	}

	verification, ok := result.(*DomainVerification)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return verification, nil
}

// CheckDomainVerificationContext asks the API to look for the TXT record of a domain that is
// pending verification. The check runs in the background: nil means it is queued, the result
// shows up in the status GetDomainVerificationContext returns. The API checks pending
// domains on its own as well, so a request only shortens the wait.
//
// The API refuses the request with status 409 when a check cannot verify the domain. The
// returned APIError then carries a violation whose Code is one of the DomainVerificationCode
// constants, for example DomainVerificationCodeCheckedRecently when the last check ran less
// than a minute ago.
func (api *API) CheckDomainVerificationContext(ctx context.Context, domainId int) error {
	if _, ok := api.methods["checkDomainVerification"]; !ok {
		return fmt.Errorf("passed action [%s] is not supported", "checkDomainVerification")
	}

	definition := api.methods["checkDomainVerification"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	// The request has no body.
	_, err := api.call(ctx, definition, []byte{})

	return err
}
