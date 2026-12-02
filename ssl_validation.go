package myrasec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// Values of SSLCertificateValidation.Operation: what saving the checked object would do.
const (
	// SSLCertificateOperationCreate is the upload of a new certificate.
	SSLCertificateOperationCreate = "create"

	// SSLCertificateOperationRenew replaces the certificate named by CertToRefresh.
	SSLCertificateOperationRenew = "renew"

	// SSLCertificateOperationUpdateIntermediates changes the intermediates of the stored
	// certificate named by ID.
	SSLCertificateOperationUpdateIntermediates = "updateIntermediates"
)

// Values of SSLCertificateValidationFinding.Severity.
const (
	// SSLCertificateFindingBlock marks a finding that makes the upload invalid.
	SSLCertificateFindingBlock = "block"

	// SSLCertificateFindingWarn marks a finding that leaves the upload valid.
	SSLCertificateFindingWarn = "warn"
)

// SSLCertificateValidation is the result of ValidateSSLCertificateContext: what the API
// found in an SSL certificate upload that was checked and not saved.
type SSLCertificateValidation struct {
	// Operation is what saving the checked object would do, one of the
	// SSLCertificateOperation constants. The API derives it from ID and CertToRefresh.
	Operation string `json:"operation" jsonschema:"What saving the checked object would do. Possible values: 'create', 'renew', 'updateIntermediates'."`

	// Valid is true when there is no finding with the severity block and no check is
	// pending. The API runs the checks again when the certificate is saved.
	Valid bool `json:"valid" jsonschema:"True when there is no finding with the severity 'block' and no check is pending."`

	// Complete is false while a check could not run, see Pending.
	Complete bool `json:"complete" jsonschema:"False while a check could not run because input is missing or unreadable."`

	// Findings are the results of the checks.
	Findings []SSLCertificateValidationFinding `json:"findings" jsonschema:"The results of the checks, with the severity 'block' or 'warn'."`

	// Pending lists the checks that could not run because input is missing or unreadable.
	Pending []SSLCertificateValidationPendingCheck `json:"pending" jsonschema:"The checks that could not run because input is missing or unreadable."`

	// SelectedChain names the request fields that hold the intermediates the API would
	// save, the field with the issuer of the certificate first, for example
	// "intermediates[1].cert".
	//
	// SelectedChain, RemovedRoots and Unrelated name fields, not certificates. Each list
	// names a field once. A field that holds several certificates can be in more than one
	// list. "cert" is named when the certificate field carries certificates of its chain.
	SelectedChain []string `json:"selectedChain" jsonschema:"The request fields that hold the intermediates the API would save, the field with the issuer of the certificate first. A field with several certificates can also be listed in 'removedRoots' or 'unrelated'."`

	// RemovedRoots names the request fields that hold a root certificate. The API does not
	// save root certificates. The other certificates of such a field can still be part of
	// the saved chain, so the field itself must not be dropped because it is named here.
	RemovedRoots []string `json:"removedRoots" jsonschema:"The request fields that hold a root certificate. The API does not save root certificates; other certificates of the same field can still be saved."`

	// Unrelated names the request fields that hold a certificate that is not part of the
	// chain of the certificate.
	Unrelated []string `json:"unrelated" jsonschema:"The request fields that hold a certificate that is not part of the chain of the certificate."`

	// EvaluatedAt is the time the checks ran at.
	EvaluatedAt *types.DateTime `json:"evaluatedAt,omitempty" jsonschema:"The time the checks ran at (ISO 8601 format)."`
}

// SSLCertificateValidationFinding is one result of the checks of an SSL certificate upload.
type SSLCertificateValidationFinding struct {
	// Code identifies the result, for example "LEAF_EXPIRED" or "KEY_CERTIFICATE_MISMATCH".
	Code string `json:"code" jsonschema:"The code of the result, for example 'LEAF_EXPIRED'."`

	// Severity is SSLCertificateFindingBlock or SSLCertificateFindingWarn.
	Severity string `json:"severity" jsonschema:"The severity of the result. Possible values: 'block', 'warn'."`

	// PropertyPath names the request field the finding belongs to: "cert", "key",
	// "password", "intermediates[n].cert", "intermediates" for the chain as a whole or "id"
	// for the stored certificate.
	PropertyPath string `json:"propertyPath" jsonschema:"The request field the finding belongs to, for example 'cert', 'key' or 'intermediates[0].cert'."`

	// Parameters holds the values the message of the finding is built from, for example
	// "subject", "date", "days", "count" or "index". Nil when the finding has none.
	Parameters SSLCertificateValidationParameters `json:"parameters,omitempty" jsonschema:"The values the message of the finding is built from, for example 'subject', 'date' or 'index'."`

	// Message is the text of the finding. The API returns the texts in separate lists, the
	// SDK copies the matching one here. Empty when the answer carried no text for the finding.
	Message string `json:"message,omitempty" jsonschema:"The text of the finding."`
}

// SSLCertificateValidationParameters holds the named values of a finding.
type SSLCertificateValidationParameters map[string]any

// UnmarshalJSON accepts the empty JSON array the API returns for a finding without
// parameters, with or without white space between the brackets.
func (p *SSLCertificateValidationParameters) UnmarshalJSON(b []byte) error {
	trimmed := bytes.TrimSpace(b)
	if bytes.Equal(trimmed, []byte("null")) {
		*p = nil
		return nil
	}

	// The array is decoded, not compared with "[]": "[ ]" and an empty array spread over
	// several lines are empty as well. An array with elements is refused below like any
	// other value that is no object.
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var elements []json.RawMessage
		if err := json.Unmarshal(b, &elements); err != nil {
			return err
		}

		if len(elements) == 0 {
			*p = nil
			return nil
		}
	}

	var parameters map[string]any
	if err := json.Unmarshal(b, &parameters); err != nil {
		return err
	}

	*p = parameters

	return nil
}

// SSLCertificateValidationPendingCheck is a check that could not run.
type SSLCertificateValidationPendingCheck struct {
	// Check names the check: "certificate", "keyMatch" or "chain".
	Check string `json:"check" jsonschema:"The check that could not run. Possible values: 'certificate', 'keyMatch', 'chain'."`

	// Reason says why it could not run: "CERTIFICATE_MISSING", "CERTIFICATE_UNREADABLE",
	// "KEY_MISSING" or "KEY_UNUSABLE".
	Reason string `json:"reason" jsonschema:"Why the check could not run. Possible values: 'CERTIFICATE_MISSING', 'CERTIFICATE_UNREADABLE', 'KEY_MISSING', 'KEY_UNUSABLE'."`
}

// sslCertificateValidationMessage is an entry of the violation or warning list of the
// validation answer: the text of the finding with the same code and field.
type sslCertificateValidationMessage struct {
	PropertyPath string                             `json:"propertyPath"`
	Code         string                             `json:"code"`
	Message      string                             `json:"message"`
	Translations map[string]string                  `json:"translations"`
	Parameters   SSLCertificateValidationParameters `json:"parameters"`
}

// decodeSSLCertificateValidationResponse decodes the answer of the validation call.
//
// The API answers an upload with blocking findings with status 200, "error": true and the
// result in "data". The standard decoders would turn that into an error and drop the
// result, so the answer is decoded here: the result is returned whenever there is one.
func decodeSSLCertificateValidationResponse(resp *http.Response, _ APIMethod) (any, error) {
	var envelope struct {
		Error         bool                              `json:"error"`
		ErrorMessage  string                            `json:"errorMessage"`
		ViolationList []sslCertificateValidationMessage `json:"violationList"`
		WarningList   []sslCertificateValidationMessage `json:"warningList"`
		Data          []SSLCertificateValidation        `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, err
	}

	if len(envelope.Data) == 0 {
		if !envelope.Error {
			return nil, errors.New("unexpected API response: no validation result")
		}

		violations := make([]*Violation, 0, len(envelope.ViolationList))
		for _, violation := range envelope.ViolationList {
			violations = append(violations, &Violation{Path: violation.PropertyPath, Message: violation.Message, Code: violation.Code, Translations: violation.Translations, Parameters: violation.Parameters})
		}

		apiErr := newAPIErrorFromEnvelope(resp.StatusCode, envelope.ErrorMessage, violations)
		for _, warning := range envelope.WarningList {
			apiErr.Warnings = append(apiErr.Warnings, &Warning{Path: warning.PropertyPath, Message: warning.Message, Code: warning.Code, Translations: warning.Translations, Parameters: warning.Parameters})
		}

		return nil, apiErr
	}

	result := envelope.Data[0]

	blocks, warnings := envelope.ViolationList, envelope.WarningList
	for i := range result.Findings {
		finding := &result.Findings[i]
		if finding.Severity == SSLCertificateFindingBlock {
			finding.Message, blocks = takeSSLCertificateValidationMessage(blocks, finding)
		} else {
			finding.Message, warnings = takeSSLCertificateValidationMessage(warnings, finding)
		}
	}

	return &result, nil
}

// takeSSLCertificateValidationMessage returns the text of the first message with the code
// and field of the finding and the messages without it, so that two findings with the same
// code and field each get their own text.
func takeSSLCertificateValidationMessage(messages []sslCertificateValidationMessage, finding *SSLCertificateValidationFinding) (string, []sslCertificateValidationMessage) {
	for i, message := range messages {
		if message.Code != finding.Code || message.PropertyPath != finding.PropertyPath {
			continue
		}

		rest := make([]sslCertificateValidationMessage, 0, len(messages)-1)
		rest = append(rest, messages[:i]...)
		rest = append(rest, messages[i+1:]...)

		return message.Message, rest
	}

	return "", messages
}

// ValidateSSLCertificateContext checks an SSL certificate upload for the passed domain and
// saves nothing. The passed object is the one CreateSSLCertificateContext or
// UpdateSSLCertificateContext would take:
//
//   - without ID and CertToRefresh the API checks a new upload,
//   - with CertToRefresh it checks the renewal of that certificate,
//   - with ID it checks the passed intermediates against the stored certificate. Cert and
//     Key of the passed object are not read. Without intermediates there is nothing to
//     check: the result is valid and has no findings.
//
// Every attribute is optional, so a certificate can be checked before its key is at hand.
// The checks that could not run are in Pending of the result.
//
// An upload the API would refuse is no error: the function returns the result with Valid
// false and the reasons in Findings. An error is returned when the checks could not run at
// all. The API answers these cases with status 403:
//
//   - the user may not manage the certificates of the domain,
//   - the certificate named by ID or CertToRefresh does not exist or belongs to another
//     domain,
//   - the user may not edit the certificate named by ID.
//
// The API runs the checks again when the certificate is saved. A valid result does not
// guarantee that a later save succeeds.
func (api *API) ValidateSSLCertificateContext(ctx context.Context, cert *SSLCertificate, domainId int) (*SSLCertificateValidation, error) {
	if _, ok := api.methods["validateSSLCertificate"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "validateSSLCertificate")
	}

	if cert == nil {
		return nil, errors.New("missing SSL certificate to validate")
	}

	definition := api.methods["validateSSLCertificate"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	result, err := api.call(ctx, definition, cert)
	if err != nil {
		return nil, err
	}

	validation, ok := result.(*SSLCertificateValidation)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return validation, nil
}
