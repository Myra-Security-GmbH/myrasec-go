package myrasec

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

// TestValidateSSLCertificateBlocked covers an upload the API would refuse. The API answers
// it with status 200 and "error": true. That is no error for the caller: the result comes
// back with Valid false, the findings and their texts.
func TestValidateSSLCertificateBlocked(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /domain/5/ssl/certificates/validate": {Status: http.StatusOK, Body: `{
			"error": true,
			"violationList": [
				{"propertyPath": "cert", "code": "LEAF_EXPIRED", "message": "Certificate has expired.", "translations": {"en": "Certificate has expired.", "de": "Zertifikat ist abgelaufen."}, "parameters": {"date": "2021-01-01"}},
				{"propertyPath": "intermediates[1].cert", "code": "INTERMEDIATE_UNPARSEABLE", "message": "Certificate chain could not be read."}
			],
			"warningList": [
				{"propertyPath": "cert", "code": "LEAF_WEAK_KEY", "message": "The key of the certificate is weak."}
			],
			"data": [{
				"operation": "create",
				"valid": false,
				"complete": false,
				"findings": [
					{"code": "LEAF_EXPIRED", "severity": "block", "propertyPath": "cert", "parameters": {"date": "2021-01-01", "subject": "CN=www.example.com"}},
					{"code": "LEAF_WEAK_KEY", "severity": "warn", "propertyPath": "cert", "parameters": []},
					{"code": "INTERMEDIATE_UNPARSEABLE", "severity": "block", "propertyPath": "intermediates[1].cert", "parameters": {"index": 1}}
				],
				"pending": [{"check": "keyMatch", "reason": "KEY_MISSING"}],
				"selectedChain": [],
				"removedRoots": [],
				"unrelated": [],
				"evaluatedAt": "2026-01-10T09:00:00+0000"
			}]
		}`},
	})

	cert := &SSLCertificate{
		Certificate:   &Certificate{Cert: "-----BEGIN CERTIFICATE-----"},
		Intermediates: []SSLIntermediate{{Certificate: &Certificate{Cert: "first"}}, {Certificate: &Certificate{Cert: "second"}}},
	}

	validation, err := api.ValidateSSLCertificateContext(context.Background(), cert, 5)
	if err != nil {
		t.Fatalf("Expected no error for a blocked upload, got %v", err)
	}

	sent := requests.last(t)
	if sent.Method != http.MethodPost || sent.Path != "/domain/5/ssl/certificates/validate" {
		t.Errorf("Expected POST /domain/5/ssl/certificates/validate, got %s %s", sent.Method, sent.Path)
	}

	var body struct {
		ID            *int   `json:"id"`
		Cert          string `json:"cert"`
		Key           string `json:"key"`
		Intermediates []struct {
			Cert string `json:"cert"`
		} `json:"intermediates"`
	}
	if err := json.Unmarshal(sent.Body, &body); err != nil {
		t.Fatalf("Expected a JSON body, got %q: %v", sent.Body, err)
	}
	if body.ID != nil || body.Cert != "-----BEGIN CERTIFICATE-----" || body.Key != "" {
		t.Errorf("Expected the certificate without id and key, got %s", sent.Body)
	}
	if len(body.Intermediates) != 2 || body.Intermediates[0].Cert != "first" || body.Intermediates[1].Cert != "second" {
		t.Errorf("Expected both intermediates in their order, got %s", sent.Body)
	}

	if validation.Operation != SSLCertificateOperationCreate || validation.Valid || validation.Complete {
		t.Errorf("Expected an invalid, incomplete create, got %+v", validation)
	}

	want := []SSLCertificateValidationFinding{
		{Code: "LEAF_EXPIRED", Severity: SSLCertificateFindingBlock, PropertyPath: "cert", Parameters: SSLCertificateValidationParameters{"date": "2021-01-01", "subject": "CN=www.example.com"}, Message: "Certificate has expired."},
		{Code: "LEAF_WEAK_KEY", Severity: SSLCertificateFindingWarn, PropertyPath: "cert", Message: "The key of the certificate is weak."},
		{Code: "INTERMEDIATE_UNPARSEABLE", Severity: SSLCertificateFindingBlock, PropertyPath: "intermediates[1].cert", Parameters: SSLCertificateValidationParameters{"index": float64(1)}, Message: "Certificate chain could not be read."},
	}
	if !reflect.DeepEqual(validation.Findings, want) {
		t.Errorf("Expected the findings\n%+v\ngot\n%+v", want, validation.Findings)
	}

	if len(validation.Pending) != 1 || validation.Pending[0] != (SSLCertificateValidationPendingCheck{Check: "keyMatch", Reason: "KEY_MISSING"}) {
		t.Errorf("Expected the pending key check, got %+v", validation.Pending)
	}

	if validation.EvaluatedAt == nil || validation.EvaluatedAt.UTC().Format("2006-01-02 15:04") != "2026-01-10 09:00" {
		t.Errorf("Expected the time of the checks, got %v", validation.EvaluatedAt)
	}
}

// TestValidateSSLCertificateValid covers an upload with a warning only: valid, with the
// chain the API would save.
func TestValidateSSLCertificateValid(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /domain/5/ssl/certificates/validate": {Status: http.StatusOK, Body: `{
			"error": false,
			"violationList": [],
			"warningList": [{"propertyPath": "intermediates", "code": "CHAIN_INTERMEDIATE_MISSING", "message": "Incomplete certificate chain."}],
			"data": [{
				"operation": "renew",
				"valid": true,
				"complete": true,
				"findings": [{"code": "CHAIN_INTERMEDIATE_MISSING", "severity": "warn", "propertyPath": "intermediates", "parameters": {"subject": "CN=Example CA"}}],
				"pending": [],
				"selectedChain": ["intermediates[1].cert", "intermediates[0].cert"],
				"removedRoots": ["intermediates[2].cert"],
				"unrelated": ["intermediates[3].cert"],
				"evaluatedAt": "2026-01-10T09:00:00+0000"
			}]
		}`},
	})

	cert := &SSLCertificate{Certificate: &Certificate{Cert: "-----BEGIN CERTIFICATE-----"}, Key: "-----BEGIN PRIVATE KEY-----", CertToRefresh: 12}

	validation, err := api.ValidateSSLCertificateContext(context.Background(), cert, 5)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(requests.last(t).Body, &body); err != nil {
		t.Fatalf("Expected a JSON body, got %v", err)
	}
	if body["certToRefresh"] != float64(12) || body["key"] != "-----BEGIN PRIVATE KEY-----" {
		t.Errorf("Expected the key and the certificate to renew in the body, got %v", body)
	}

	if validation.Operation != SSLCertificateOperationRenew || !validation.Valid || !validation.Complete {
		t.Errorf("Expected a valid, complete renewal, got %+v", validation)
	}
	if len(validation.Findings) != 1 || validation.Findings[0].Message != "Incomplete certificate chain." || validation.Findings[0].Severity != SSLCertificateFindingWarn {
		t.Errorf("Expected the warning with its text, got %+v", validation.Findings)
	}
	if len(validation.Pending) != 0 {
		t.Errorf("Expected no pending check, got %+v", validation.Pending)
	}
	if !reflect.DeepEqual(validation.SelectedChain, []string{"intermediates[1].cert", "intermediates[0].cert"}) {
		t.Errorf("Expected the selected chain in the order of the API, got %v", validation.SelectedChain)
	}
	if !reflect.DeepEqual(validation.RemovedRoots, []string{"intermediates[2].cert"}) || !reflect.DeepEqual(validation.Unrelated, []string{"intermediates[3].cert"}) {
		t.Errorf("Expected the removed root and the unrelated certificate, got %v and %v", validation.RemovedRoots, validation.Unrelated)
	}
}

// TestValidateSSLCertificateMessages checks how the texts reach the findings: two findings
// with the same code and field each get their own text, a block finding never takes a
// warning text and a finding without a text stays without one.
func TestValidateSSLCertificateMessages(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/5/ssl/certificates/validate": {Status: http.StatusOK, Body: `{
			"error": true,
			"violationList": [
				{"propertyPath": "cert", "code": "CONTAINER_NO_CERTIFICATE", "message": "first block"},
				{"propertyPath": "cert", "code": "CONTAINER_NO_CERTIFICATE", "message": "second block"}
			],
			"warningList": [
				{"propertyPath": "key", "code": "KEY_REQUIRED", "message": "a warning with the code of a block"}
			],
			"data": [{
				"operation": "create",
				"valid": false,
				"complete": true,
				"findings": [
					{"code": "CONTAINER_NO_CERTIFICATE", "severity": "block", "propertyPath": "cert", "parameters": {"block": 1}},
					{"code": "KEY_REQUIRED", "severity": "block", "propertyPath": "key", "parameters": []},
					{"code": "CONTAINER_NO_CERTIFICATE", "severity": "block", "propertyPath": "cert", "parameters": {"block": 2}},
					{"code": "CONTAINER_NO_CERTIFICATE", "severity": "block", "propertyPath": "cert", "parameters": {"block": 3}}
				],
				"pending": []
			}]
		}`},
	})

	validation, err := api.ValidateSSLCertificateContext(context.Background(), &SSLCertificate{}, 5)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	want := []string{"first block", "", "second block", ""}
	if len(validation.Findings) != len(want) {
		t.Fatalf("Expected %d findings, got %+v", len(want), validation.Findings)
	}
	for i, message := range want {
		if got := validation.Findings[i].Message; got != message {
			t.Errorf("Expected the text %q for the finding %d, got %q", message, i, got)
		}
	}
	if validation.EvaluatedAt != nil {
		t.Errorf("Expected no time without evaluatedAt, got %v", validation.EvaluatedAt)
	}
}

// TestValidateSSLCertificateMessagesByField checks that a text is matched by code and
// field: the same code at several fields, with the texts in another order than the findings.
func TestValidateSSLCertificateMessagesByField(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/5/ssl/certificates/validate": {Status: http.StatusOK, Body: `{
			"error": true,
			"violationList": [
				{"propertyPath": "intermediates[1].cert", "code": "INTERMEDIATE_UNPARSEABLE", "message": "second intermediate"},
				{"propertyPath": "intermediates[0].cert", "code": "INTERMEDIATE_UNPARSEABLE", "message": "first intermediate"}
			],
			"warningList": [],
			"data": [{
				"operation": "updateIntermediates",
				"valid": false,
				"complete": true,
				"findings": [
					{"code": "INTERMEDIATE_UNPARSEABLE", "severity": "block", "propertyPath": "intermediates[0].cert", "parameters": {"index": 0}},
					{"code": "INTERMEDIATE_UNPARSEABLE", "severity": "block", "propertyPath": "intermediates[1].cert", "parameters": {"index": 1}},
					{"code": "INTERMEDIATE_UNPARSEABLE", "severity": "block", "propertyPath": "intermediates[2].cert", "parameters": {"index": 2}}
				],
				"pending": []
			}]
		}`},
	})

	validation, err := api.ValidateSSLCertificateContext(context.Background(), &SSLCertificate{Certificate: &Certificate{ID: 7}}, 5)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	want := []string{"first intermediate", "second intermediate", ""}
	if len(validation.Findings) != len(want) {
		t.Fatalf("Expected %d findings, got %+v", len(want), validation.Findings)
	}
	for i, message := range want {
		if got := validation.Findings[i].Message; got != message {
			t.Errorf("Expected the text %q for the finding %d, got %q", message, i, got)
		}
	}
}

// TestValidateSSLCertificateWithoutResult covers the answers without a result: an error
// envelope is returned as APIError with its violations, anything else is an error too.
func TestValidateSSLCertificateWithoutResult(t *testing.T) {
	t.Run("error envelope", func(t *testing.T) {
		api, _ := newTestAPI(t, map[string]testResponse{
			"POST /domain/5/ssl/certificates/validate": {Status: http.StatusOK, Body: `{"error": true, "errorMessage": "not possible", "violationList": [{"propertyPath": "cert", "message": "This value is not valid.", "code": "CERT_INVALID", "translations": {"de": "Dieser Wert ist ungültig."}, "parameters": {"index": 0}}], "warningList": [{"propertyPath": "intermediates", "message": "The chain has no intermediate certificate.", "code": "CHAIN_INTERMEDIATE_MISSING", "parameters": []}], "data": []}`},
		})

		validation, err := api.ValidateSSLCertificateContext(context.Background(), &SSLCertificate{}, 5)

		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("Expected an *APIError, got %v", err)
		}
		if apiErr.ErrorMessage != "not possible" || len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "cert" || apiErr.Violations[0].Message != "This value is not valid." {
			t.Errorf("Expected the message and the violation of the envelope, got %+v", apiErr)
		}
		if v := apiErr.Violations[0]; v.Code != "CERT_INVALID" || v.Translations["de"] != "Dieser Wert ist ungültig." || v.Parameters["index"] != float64(0) {
			t.Errorf("Expected the code, translations and parameters of the violation, got %+v", v)
		}
		if len(apiErr.Warnings) != 1 || apiErr.Warnings[0].Code != "CHAIN_INTERMEDIATE_MISSING" || apiErr.Warnings[0].Path != "intermediates" || apiErr.Warnings[0].Parameters != nil {
			t.Errorf("Expected the warning of the envelope, got %+v", apiErr.Warnings)
		}
		if validation != nil {
			t.Errorf("Expected no result, got %+v", validation)
		}
	})

	for name, body := range map[string]string{
		"empty data": `{"error": false, "violationList": [], "warningList": [], "data": []}`,
		"no data":    `{"error": false}`,
	} {
		t.Run(name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"POST /domain/5/ssl/certificates/validate": {Status: http.StatusOK, Body: body},
			})

			validation, err := api.ValidateSSLCertificateContext(context.Background(), &SSLCertificate{}, 5)
			if err == nil {
				t.Fatalf("Expected an error, got the result %+v", validation)
			}
			if validation != nil {
				t.Errorf("Expected no result, got %+v", validation)
			}
		})
	}
}

// sslValidationAnswerWithParameters returns a valid answer with one finding that carries
// the passed JSON as its parameters.
func sslValidationAnswerWithParameters(parameters string) string {
	return `{"error": false, "violationList": [], "warningList": [], "data": [{"operation": "create", "valid": true, "complete": true, "findings": [{"code": "LEAF_EXPIRES_SOON", "severity": "warn", "propertyPath": "cert", "parameters": ` + parameters + `}], "pending": []}]}`
}

// TestValidateSSLCertificateUndecodable covers an answer the JSON decoder refuses. The
// error of the decoder itself reaches the caller and there is no result: an answer that is
// no JSON does not end in the error of the missing result, an answer with a result whose
// parameters have the wrong type does not end in that result.
func TestValidateSSLCertificateUndecodable(t *testing.T) {
	t.Run("no JSON", func(t *testing.T) {
		api, _ := newTestAPI(t, map[string]testResponse{
			"POST /domain/5/ssl/certificates/validate": {Status: http.StatusOK, Body: `<html>`},
		})

		validation, err := api.ValidateSSLCertificateContext(context.Background(), &SSLCertificate{}, 5)
		if _, ok := errors.AsType[*json.SyntaxError](err); !ok {
			t.Fatalf("Expected a *json.SyntaxError, got %v", err)
		}
		if validation != nil {
			t.Errorf("Expected no result, got %+v", validation)
		}
	})

	for name, parameters := range map[string]string{
		"text":                `"CN=www.example.com"`,
		"number":              `30`,
		"array with elements": `["CN=www.example.com"]`,
	} {
		t.Run("parameters as "+name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"POST /domain/5/ssl/certificates/validate": {Status: http.StatusOK, Body: sslValidationAnswerWithParameters(parameters)},
			})

			validation, err := api.ValidateSSLCertificateContext(context.Background(), &SSLCertificate{}, 5)
			if _, ok := errors.AsType[*json.UnmarshalTypeError](err); !ok {
				t.Fatalf("Expected a *json.UnmarshalTypeError, got %v", err)
			}
			if validation != nil {
				t.Errorf("Expected no result, got %+v", validation)
			}
		})
	}
}

// TestValidateSSLCertificateEmptyParameters checks that a finding without parameters is
// read however the API writes the empty array: compact, with a space or over several lines.
func TestValidateSSLCertificateEmptyParameters(t *testing.T) {
	for name, parameters := range map[string]string{
		"compact":   `[]`,
		"spaced":    `[ ]`,
		"multiline": "[\n\t\t\t\t\t]",
	} {
		t.Run(name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"POST /domain/5/ssl/certificates/validate": {Status: http.StatusOK, Body: sslValidationAnswerWithParameters(parameters)},
			})

			validation, err := api.ValidateSSLCertificateContext(context.Background(), &SSLCertificate{}, 5)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if len(validation.Findings) != 1 || validation.Findings[0].Parameters != nil {
				t.Errorf("Expected one finding without parameters, got %+v", validation.Findings)
			}
		})
	}
}

// TestValidateSSLCertificateRefused covers the statuses of a request the API does not
// check at all: they reach the caller as APIError.
func TestValidateSSLCertificateRefused(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"POST /domain/5/ssl/certificates/validate": {Status: status, Body: ""},
			})

			cert := &SSLCertificate{Certificate: &Certificate{ID: 99}}

			validation, err := api.ValidateSSLCertificateContext(context.Background(), cert, 5)

			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != status {
				t.Fatalf("Expected an *APIError with status %d but got %v", status, err)
			}
			if validation != nil {
				t.Errorf("Expected no result, got %+v", validation)
			}
		})
	}
}

// TestValidateSSLCertificateUnknownCertificate covers a certificate the API does not find
// for the domain: the answer has status 403 and a violation, both reach the caller.
func TestValidateSSLCertificateUnknownCertificate(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/5/ssl/certificates/validate": {Status: http.StatusForbidden, Body: `{"error": true, "violationList": [{"message": "The entity does not exist."}], "warningList": [], "data": []}`},
	})

	cert := &SSLCertificate{CertToRefresh: 99, Certificate: &Certificate{Cert: "-----BEGIN CERTIFICATE-----"}}

	validation, err := api.ValidateSSLCertificateContext(context.Background(), cert, 5)

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("Expected an *APIError with status 403 but got %v", err)
	}
	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Message != "The entity does not exist." {
		t.Errorf("Expected the violation of the answer, got %+v", apiErr.Violations)
	}
	if validation != nil {
		t.Errorf("Expected no result, got %+v", validation)
	}
}

// TestValidateSSLCertificateWithoutCertificate checks that nothing is sent without an object.
func TestValidateSSLCertificateWithoutCertificate(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{})

	if _, err := api.ValidateSSLCertificateContext(context.Background(), nil, 5); err == nil {
		t.Fatal("Expected an error without a certificate")
	}
	if sent := requests.all(); len(sent) != 0 {
		t.Errorf("Expected no request, got %v", sent)
	}
}

// TestValidateSSLCertificateUnsupported checks that nothing is sent when the client does
// not know the operation.
func TestValidateSSLCertificateUnsupported(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{})
	delete(api.methods, "validateSSLCertificate")

	validation, err := api.ValidateSSLCertificateContext(context.Background(), &SSLCertificate{}, 5)
	if err == nil || err.Error() != "passed action [validateSSLCertificate] is not supported" {
		t.Fatalf("Expected the error of the unsupported action, got %v", err)
	}
	if validation != nil {
		t.Errorf("Expected no result, got %+v", validation)
	}
	if sent := requests.all(); len(sent) != 0 {
		t.Errorf("Expected no request, got %v", sent)
	}
}

// TestValidateSSLCertificateUnexpectedResult checks that a decoded answer of another type
// is an error: the caller never gets a nil result without one.
func TestValidateSSLCertificateUnexpectedResult(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/5/ssl/certificates/validate": {Status: http.StatusOK, Body: `{"error": false}`},
	})

	definition := api.methods["validateSSLCertificate"]
	definition.ResponseDecodeFunc = func(*http.Response, APIMethod) (any, error) {
		return &SSLCertificate{}, nil
	}
	api.methods["validateSSLCertificate"] = definition

	validation, err := api.ValidateSSLCertificateContext(context.Background(), &SSLCertificate{}, 5)
	if err == nil || err.Error() != "unexpected result type *myrasec.SSLCertificate" {
		t.Fatalf("Expected the error of the unexpected result type, got %v", err)
	}
	if validation != nil {
		t.Errorf("Expected no result, got %+v", validation)
	}
}
