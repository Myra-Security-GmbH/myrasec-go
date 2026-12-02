package myrasec

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

func TestDomainVerifiedIsDecoded(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domains/1": {Status: http.StatusOK, Body: `{"error": false, "data": [{"id": 1, "name": "shop.example.com", "verified": false}]}`},
		"GET /domains/2": {Status: http.StatusOK, Body: `{"error": false, "data": [{"id": 2, "name": "example.com", "verified": true}]}`},
		"GET /domains/3": {Status: http.StatusOK, Body: `{"error": false, "data": [{"id": 3, "name": "example.org"}]}`},
	})

	cases := []struct {
		id       int
		verified *bool
		pending  bool
	}{
		{1, new(false), true},
		{2, new(true), false},
		// an API without domain verification sends no attribute: not pending
		{3, nil, false},
	}

	for _, c := range cases {
		domain, err := api.GetDomainContext(context.Background(), c.id)
		if err != nil {
			t.Fatalf("Expected not to get an error for domain [%d] but got [%s]", c.id, err.Error())
		}

		if (domain.Verified == nil) != (c.verified == nil) || (domain.Verified != nil && *domain.Verified != *c.verified) {
			t.Errorf("Domain [%d]: unexpected Verified [%v]", c.id, domain.Verified)
		}

		if domain.IsPendingVerification() != c.pending {
			t.Errorf("Domain [%d]: expected IsPendingVerification [%t]", c.id, c.pending)
		}
	}
}

func TestDomainVerifiedIsNotSentWhenUnset(t *testing.T) {
	body, err := json.Marshal(&Domain{Name: "example.com"})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if _, ok := decoded["verified"]; ok {
		t.Errorf("Expected a create payload without verified, got %s", body)
	}
}

func TestGetDomainVerification(t *testing.T) {
	checked := time.Date(2026, 10, 1, 10, 0, 0, 0, time.FixedZone("", 2*60*60))
	verified := time.Date(2026, 10, 2, 8, 30, 0, 0, time.FixedZone("", 2*60*60))

	tests := []struct {
		name string
		body string
		want DomainVerification
	}{
		{
			name: "pending with a record conflict",
			body: `{"error": false, "violationList": [], "warningList": [], "data": [{
				"verified": false,
				"blocker": "record_conflict",
				"recordNames": ["_myra-verification.shop.example.com", "_myra-verification.example.com"],
				"conflictingNames": ["api.shop.example.com"],
				"recordValue": "myra-domain-verification=0123456789abcdef",
				"parentNsAtMyra": false,
				"lastCheckedAt": "2026-10-01T10:00:00+0200",
				"lastCheckResult": "not_found",
				"foreignDescendantsExist": false
			}]}`,
			want: DomainVerification{
				Blocker:          DomainVerificationBlockerRecordConflict,
				RecordNames:      []string{"_myra-verification.shop.example.com", "_myra-verification.example.com"},
				ConflictingNames: []string{"api.shop.example.com"},
				RecordValue:      "myra-domain-verification=0123456789abcdef",
				ParentNSAtMyra:   BoolPtr(false),
				LastCheckedAt:    &types.DateTime{Time: checked},
				LastCheckResult:  DomainVerificationResultNotFound,
			},
		},
		{
			name: "verified by the TXT record",
			body: `{"error": false, "data": [{
				"verified": true,
				"recordNames": ["_myra-verification.shop.example.com"],
				"conflictingNames": [],
				"recordValue": "myra-domain-verification=0123456789abcdef",
				"parentNsAtMyra": true,
				"lastCheckedAt": "2026-10-01T10:00:00+0200",
				"lastCheckResult": "found",
				"verifiedAt": "2026-10-02T08:30:00+0200",
				"verifiedBy": "txt",
				"foreignDescendantsExist": true
			}]}`,
			want: DomainVerification{
				Verified:                true,
				RecordNames:             []string{"_myra-verification.shop.example.com"},
				ConflictingNames:        []string{},
				RecordValue:             "myra-domain-verification=0123456789abcdef",
				ParentNSAtMyra:          BoolPtr(true),
				LastCheckedAt:           &types.DateTime{Time: checked},
				LastCheckResult:         DomainVerificationResultFound,
				VerifiedAt:              &types.DateTime{Time: verified},
				VerifiedBy:              DomainVerifiedByTXT,
				ForeignDescendantsExist: true,
			},
		},
		{
			// A domain that was verified on creation has no verification record.
			name: "verified on creation",
			body: `{"error": false, "data": [{"verified": true, "recordNames": [], "conflictingNames": [], "foreignDescendantsExist": false}]}`,
			want: DomainVerification{Verified: true, RecordNames: []string{}, ConflictingNames: []string{}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				"GET /domains/7/verification": {Status: http.StatusOK, Body: tt.body},
			})

			got, err := api.GetDomainVerificationContext(context.Background(), 7)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}

			if !sameDomainVerification(*got, tt.want) {
				t.Errorf("Expected %+v, got %+v", tt.want, *got)
			}

			if query := requests.last(t).Query; len(query) != 0 {
				t.Errorf("Expected a request without query parameters, got %v", query)
			}
		})
	}
}

// sameDomainVerification compares two states, the times by instant.
func sameDomainVerification(a, b DomainVerification) bool {
	sameTime := func(x, y *types.DateTime) bool {
		if x == nil || y == nil {
			return x == y
		}

		return x.Equal(y.Time)
	}

	if !sameTime(a.LastCheckedAt, b.LastCheckedAt) || !sameTime(a.VerifiedAt, b.VerifiedAt) {
		return false
	}

	a.LastCheckedAt, b.LastCheckedAt = nil, nil
	a.VerifiedAt, b.VerifiedAt = nil, nil

	return reflect.DeepEqual(a, b)
}

func TestGetDomainVerificationErrors(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domains/7/verification": {Status: http.StatusForbidden},
		"GET /domains/8/verification": {Status: http.StatusOK, Body: `{"error": false, "data": []}`},
	})

	_, err := api.GetDomainVerificationContext(context.Background(), 7)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("Expected an *APIError with status 403, got %T: %v", err, err)
	}

	if _, err := api.GetDomainVerificationContext(context.Background(), 8); err == nil {
		t.Error("Expected an error for an answer without a status")
	}
}

func TestCheckDomainVerification(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /domains/7/verification/check": {Status: http.StatusAccepted, Body: `{"error": false, "violationList": [], "warningList": [], "data": []}`},
	})

	if err := api.CheckDomainVerificationContext(context.Background(), 7); err != nil {
		t.Fatalf("Expected a queued check to be no error, got %v", err)
	}

	if body := requests.last(t).Body; len(body) != 0 {
		t.Errorf("Expected a request without a body, got %s", body)
	}
}

func TestCheckDomainVerificationRefused(t *testing.T) {
	// The codes are spelled out as the API sends them, so a typo in a constant fails here.
	tests := []struct {
		name string
		sent string
		code string
	}{
		{"already verified", "DOMAIN_VERIFICATION_ALREADY_VERIFIED", DomainVerificationCodeAlreadyVerified},
		{"revoked by the support", "DOMAIN_VERIFICATION_MANUAL_REVOKED", DomainVerificationCodeManualRevoked},
		{"no record value", "DOMAIN_VERIFICATION_TOKEN_MISSING", DomainVerificationCodeTokenMissing},
		{"checked recently", "DOMAIN_VERIFICATION_CHECKED_RECENTLY", DomainVerificationCodeCheckedRecently},
		{"no verification record", "DOMAIN_VERIFICATION_VERIFICATION_MISSING", DomainVerificationCodeVerificationMissing},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"POST /domains/7/verification/check": {
					Status: http.StatusConflict,
					Body:   `{"error": true, "violationList": [{"propertyPath": "verified", "message": "The check was refused.", "code": "` + tt.sent + `"}], "warningList": []}`,
				},
			})

			err := api.CheckDomainVerificationContext(context.Background(), 7)

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("Expected an *APIError, got %T: %v", err, err)
			}

			if apiErr.StatusCode != http.StatusConflict {
				t.Errorf("Expected status 409, got %d", apiErr.StatusCode)
			}

			if len(apiErr.Violations) != 1 || apiErr.Violations[0].Code != tt.code || apiErr.Violations[0].Path != "verified" {
				t.Errorf("Expected a violation with the code %s, got %v", tt.code, apiErr)
			}
		})
	}
}

// An error envelope in an accepted answer is still an error.
func TestCheckDomainVerificationErrorEnvelope(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domains/7/verification/check": {Status: http.StatusAccepted, Body: `{"error": true, "violationList": [{"message": "refused"}]}`},
	})

	var apiErr *APIError
	if err := api.CheckDomainVerificationContext(context.Background(), 7); !errors.As(err, &apiErr) {
		t.Errorf("Expected an *APIError for an error envelope, got %T: %v", err, err)
	}
}

// TestDomainVerificationValues pins the constants to the values the API sends in the
// attributes blocker, lastCheckResult and verifiedBy.
func TestDomainVerificationValues(t *testing.T) {
	tests := []struct {
		blocker, result, verifiedBy string
		want                        DomainVerification
	}{
		{"foreign_parent", "not_checked", "txt", DomainVerification{Blocker: DomainVerificationBlockerForeignParent, LastCheckResult: DomainVerificationResultNotChecked, VerifiedBy: DomainVerifiedByTXT}},
		{"foreign_child", "not_found", "agent", DomainVerification{Blocker: DomainVerificationBlockerForeignChild, LastCheckResult: DomainVerificationResultNotFound, VerifiedBy: DomainVerifiedByAgent}},
		{"name_conflict", "wrong_value", "txt", DomainVerification{Blocker: DomainVerificationBlockerNameConflict, LastCheckResult: DomainVerificationResultWrongValue, VerifiedBy: DomainVerifiedByTXT}},
		{"record_conflict", "dns_error", "txt", DomainVerification{Blocker: DomainVerificationBlockerRecordConflict, LastCheckResult: DomainVerificationResultDNSError, VerifiedBy: DomainVerifiedByTXT}},
		{"manual_revoked", "found", "txt", DomainVerification{Blocker: DomainVerificationBlockerManualRevoked, LastCheckResult: DomainVerificationResultFound, VerifiedBy: DomainVerifiedByTXT}},
		{"needs_review", "not_checked", "agent", DomainVerification{Blocker: DomainVerificationBlockerNeedsReview, LastCheckResult: DomainVerificationResultNotChecked, VerifiedBy: DomainVerifiedByAgent}},
	}

	for _, tt := range tests {
		t.Run(tt.blocker, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"GET /domains/7/verification": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
					{"verified": false, "blocker": "` + tt.blocker + `", "lastCheckResult": "` + tt.result + `", "verifiedBy": "` + tt.verifiedBy + `", "foreignDescendantsExist": false}
				]}`},
			})

			got, err := api.GetDomainVerificationContext(context.Background(), 7)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("Expected %+v, got %+v", tt.want, *got)
			}
		})
	}
}
