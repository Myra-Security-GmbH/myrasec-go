package myrasec

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// getSSLMethods returns SSL certificate related API calls
func getSSLMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"getSSLCertificate": {
			Name:               "getSSLCertificate",
			Action:             "domain/%d/ssl/certificates/%d",
			Method:             http.MethodGet,
			Result:             SSLCertificate{},
			ResponseDecodeFunc: decodeSingleElementResponse,
		},
		"listSSLCertificates": {
			Name:   "listSSLCertificates",
			Action: "domain/%d/ssl/certificates",
			Method: http.MethodGet,
			Result: []SSLCertificate{},
		},
		"createSSLCertificate": {
			Name:               "createSSLCertificate",
			Action:             "domain/%d/certificates",
			Method:             http.MethodPost,
			Result:             SSLCertificate{},
			ResponseDecodeFunc: decodeSSLCertificateSaveResponse,
		},
		"updateSSLCertificate": {
			Name:               "updateSSLCertificate",
			Action:             "domain/%d/certificates/%d",
			Method:             http.MethodPut,
			Result:             SSLCertificate{},
			ResponseDecodeFunc: decodeSSLCertificateSaveResponse,
		},
		"validateSSLCertificate": {
			Name:               "validateSSLCertificate",
			Action:             "domain/%d/ssl/certificates/validate",
			Method:             http.MethodPost,
			Result:             SSLCertificateValidation{},
			ResponseDecodeFunc: decodeSSLCertificateValidationResponse,
		},
		"deleteSSLCertificate": {
			Name:   "deleteSSLCertificate",
			Action: "domain/%d/certificates/%d",
			Method: http.MethodDelete,
			Result: SSLCertificate{},
		},
	}
}

// Certificate serves as the base structure for SSL certificate data.
// It contains the raw PEM data and extracted metadata like validity dates and fingerprints.
type Certificate struct {
	// ID is the unique identifier for the certificate.
	// This value is server-generated and required for update and delete operations.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier for the certificate. Server-generated; required for updates and deletes, but ignored during creation."`

	// Created indicates when the certificate object was added to the system.
	// This is a server-managed, read-only value in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601 format). Server-managed, read-only."`

	// Modified serves as a version identifier for optimistic locking.
	// It records the last update time in ISO 8601 format. This field is required
	// for update and delete operations to ensure data consistency.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601 format). Required for updates and deletes to ensure data consistency (optimistic locking)."`

	// Subject is the Common Name (CN) or subject extracted from the certificate.
	// Read-only; automatically parsed from the uploaded PEM data.
	Subject string `json:"subject" jsonschema:"The Common Name (CN) extracted from the certificate. Read-only; automatically populated by the server."`

	// Algorithm specifies the signature algorithm used (e.g., SHA256withRSA).
	// Read-only; automatically parsed from the uploaded PEM data.
	Algorithm string `json:"algorithm" jsonschema:"The signature algorithm (e.g., 'SHA256withRSA'). Read-only; automatically populated by the server."`

	// ValidFrom indicates the start date of the certificate's validity period.
	// Read-only; automatically parsed from the uploaded PEM data.
	ValidFrom *types.DateTime `json:"validFrom" jsonschema:"The timestamp (ISO 8601) when the certificate becomes valid. Read-only; automatically populated by the server."`

	// ValidTo indicates the expiration date of the certificate.
	// Read-only; automatically parsed from the uploaded PEM data.
	ValidTo *types.DateTime `json:"validTo" jsonschema:"The timestamp (ISO 8601) when the certificate expires. Read-only; automatically populated by the server."`

	// Fingerprint is the unique hash (SHA1/SHA256) of the certificate.
	// Read-only; automatically parsed from the uploaded PEM data.
	Fingerprint string `json:"fingerprint" jsonschema:"The unique fingerprint hash of the certificate. Read-only; automatically populated by the server."`

	// SerialNumber is the serial number assigned by the CA.
	// Read-only; automatically parsed from the uploaded PEM data.
	SerialNumber string `json:"serialNumber" jsonschema:"The serial number assigned by the Certificate Authority. Read-only; automatically populated by the server."`

	// Cert contains the raw public certificate data in PEM format.
	// This is the primary input field for uploading a certificate.
	Cert string `json:"cert,omitempty" jsonschema:"The raw public certificate data in PEM format (-----BEGIN CERTIFICATE-----). Required when uploading a new certificate."`
}

// SSLCertificate represents a full SSL configuration object, including the private key
// and assignments to specific subdomains. It embeds the base Certificate metadata.
type SSLCertificate struct {
	*Certificate

	// SubjectAlternatives lists all SANs (Subject Alternative Names) covered by this certificate.
	// Read-only; automatically parsed from the uploaded PEM data.
	SubjectAlternatives []string `json:"subjectAlternatives" jsonschema:"List of Subject Alternative Names (SANs) and the CN covered by this certificate. Read-only; automatically populated by the server."`

	// Intermediates contains the chain of intermediate certificates. They are sent on create and
	// update and validated when the certificate is saved: a broken intermediate (wrong key, invalid
	// signature, not a CA, expired) rejects the save, a missing intermediate is a warning, and
	// certificates that do not belong to the chain are discarded with a warning. The server stores
	// only the verified chain, starting with the issuer of the leaf.
	Intermediates []SSLIntermediate `json:"intermediates,omitempty" jsonschema:"List of intermediate certificates required for the chain of trust. Sent on create and update and validated on save: a broken intermediate (wrong key, invalid signature, not a CA, expired) rejects the save, a missing intermediate is a warning, and certificates that do not belong to the chain are discarded with a warning. The server stores only the verified chain, starting with the issuer of the leaf."`

	// Wildcard indicates if the certificate is a wildcard certificate (*.domain.tld).
	// Read-only; automatically determined from the subject.
	Wildcard bool `json:"wildcard" jsonschema:"True if the certificate is a wildcard certificate (Subject starts with '*'). Read-only."`

	// ExtendedValidation indicates if the certificate has EV status (green bar).
	// Read-only; determined via OID matching (e.g., Google Chrome™ standards).
	ExtendedValidation bool `json:"extendedValidation" jsonschema:"True if the certificate is detected as Extended Validation (EV). Read-only."`

	// Subdomains is a list of FQDNs in the Myra system assigned to this certificate.
	Subdomains []string `json:"subdomains,omitempty" jsonschema:"List of subdomains (FQDNs) explicitly assigned to use this certificate."`

	// Key is the private key associated with the certificate in PEM format.
	// Required for new uploads. Write-only (usually not returned in GET requests for security).
	Key string `json:"key,omitempty" jsonschema:"The unencrypted private key in PEM format (-----BEGIN RSA PRIVATE KEY-----). Required when uploading a new certificate."`

	// CertRefreshForced allows overwriting an existing certificate even if the new one matches differently.
	// Use with caution to prevent accidental interruptions.
	CertRefreshForced bool `json:"certRefreshForced" jsonschema:"Safety override flag. If true, forces the certificate refresh even if validation errors occur (e.g., non-matching subjects). Use with caution."`

	// CertToRefresh is the ID of an existing certificate to replace/rotate.
	// Used to update a certificate without changing assigned IP addresses.
	CertToRefresh int `json:"certToRefresh,omitempty" jsonschema:"The ID of an existing certificate object to replace. Use this to rotate certificates while preserving IP assignments."`

	// SslConfigurationName specifies the TLS protocol and cipher suite profile.
	// Valid values: 'Myra-Global-TLS-Default', '2023-mozilla-intermediate', '2023-mozilla-modern'.
	SslConfigurationName string `json:"sslConfigurationName,omitempty" jsonschema:"The TLS configuration profile. Valid values: 'Myra-Global-TLS-Default', '2023-mozilla-intermediate', '2023-mozilla-modern'."`

	// Managed indicates if the certificate is automatically managed/renewed by the Myra platform (e.g., Let's Encrypt).
	// Read-only.
	Managed bool `json:"managed" jsonschema:"Indicates if this certificate is automatically managed and renewed by the Myra platform. Read-only."`
}

// SSLIntermediate represents an intermediate CA certificate in the chain.
type SSLIntermediate struct {
	*Certificate

	// Issuer is the name of the entity that signed this intermediate certificate.
	Issuer string `json:"issuer" jsonschema:"The name of the Issuer (CA) that signed this certificate. Read-only."`
}

// GetSSLCertificateContext returns a single SSL certificate with/for the given identifier
func (api *API) GetSSLCertificateContext(ctx context.Context, domainId int, id int) (*SSLCertificate, error) {
	if _, ok := api.methods["getSSLCertificate"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "getSSLCertificate")
	}

	definition := api.methods["getSSLCertificate"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, id)

	result, err := api.call(ctx, definition, map[string]string{})
	if err != nil {
		return nil, err
	}

	res, ok := result.(*SSLCertificate)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// GetSSLCertificate is equivalent to GetSSLCertificateContext with context.Background().
//
// Deprecated: use GetSSLCertificateContext.
func (api *API) GetSSLCertificate(domainId int, id int) (*SSLCertificate, error) {
	return api.GetSSLCertificateContext(context.Background(), domainId, id)
}

// ListSSLCertificatesContext returns a slice containing all visible SSL certificates for a domain
func (api *API) ListSSLCertificatesContext(ctx context.Context, domainId int, params map[string]string) ([]SSLCertificate, error) {
	if _, ok := api.methods["listSSLCertificates"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listSSLCertificates")
	}

	definition := api.methods["listSSLCertificates"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]SSLCertificate)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// ListSSLCertificates is equivalent to ListSSLCertificatesContext with context.Background().
//
// Deprecated: use ListSSLCertificatesContext.
func (api *API) ListSSLCertificates(domainId int, params map[string]string) ([]SSLCertificate, error) {
	return api.ListSSLCertificatesContext(context.Background(), domainId, params)
}

// CreateSSLCertificateContext creates a new SSL certificates on the passed domain (ID) using the MYRA API.
// Warnings the API returns next to the saved certificate are dropped; use
// CreateSSLCertificateWithWarningsContext to receive them.
func (api *API) CreateSSLCertificateContext(ctx context.Context, cert *SSLCertificate, domainId int) (*SSLCertificate, error) {
	saved, _, err := api.CreateSSLCertificateWithWarningsContext(ctx, cert, domainId)

	return saved, err
}

// CreateSSLCertificateWithWarningsContext creates a new SSL certificate on the passed domain (ID) and
// returns the warnings the API reported next to it (for example an incomplete chain). A rejected
// upload is an *APIError whose Violations carry the code and field of every blocking result; the
// API then stores nothing.
func (api *API) CreateSSLCertificateWithWarningsContext(ctx context.Context, cert *SSLCertificate, domainId int) (*SSLCertificate, []*Warning, error) {
	if _, ok := api.methods["createSSLCertificate"]; !ok {
		return nil, nil, fmt.Errorf("passed action [%s] is not supported", "createSSLCertificate")
	}

	definition := api.methods["createSSLCertificate"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	return api.saveSSLCertificate(ctx, definition, cert)
}

// CreateSSLCertificate is equivalent to CreateSSLCertificateContext with context.Background().
//
// Deprecated: use CreateSSLCertificateContext.
func (api *API) CreateSSLCertificate(cert *SSLCertificate, domainId int) (*SSLCertificate, error) {
	return api.CreateSSLCertificateContext(context.Background(), cert, domainId)
}

// UpdateSSLCertificateContext updates the passed SSL certificate using the MYRA API.
// Warnings the API returns next to the saved certificate are dropped; use
// UpdateSSLCertificateWithWarningsContext to receive them.
func (api *API) UpdateSSLCertificateContext(ctx context.Context, cert *SSLCertificate, domainId int) (*SSLCertificate, error) {
	saved, _, err := api.UpdateSSLCertificateWithWarningsContext(ctx, cert, domainId)

	return saved, err
}

// UpdateSSLCertificateWithWarningsContext updates the passed SSL certificate and returns the warnings
// the API reported next to it. A rejected update is an *APIError and leaves the stored certificate
// unchanged.
func (api *API) UpdateSSLCertificateWithWarningsContext(ctx context.Context, cert *SSLCertificate, domainId int) (*SSLCertificate, []*Warning, error) {
	if _, ok := api.methods["updateSSLCertificate"]; !ok {
		return nil, nil, fmt.Errorf("passed action [%s] is not supported", "updateSSLCertificate")
	}

	definition := api.methods["updateSSLCertificate"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, cert.ID)

	return api.saveSSLCertificate(ctx, definition, cert)
}

// UpdateSSLCertificate is equivalent to UpdateSSLCertificateContext with context.Background().
//
// Deprecated: use UpdateSSLCertificateContext.
func (api *API) UpdateSSLCertificate(cert *SSLCertificate, domainId int) (*SSLCertificate, error) {
	return api.UpdateSSLCertificateContext(context.Background(), cert, domainId)
}

// DeleteSSLCertificateContext deletes the passed SSL certificate using the MYRA API.
//
// The API refuses to delete a certificate that still has subdomains assigned. The call therefore
// sends two requests: an update that removes all subdomains from the certificate, then the delete.
// Like an update it needs the "id" and the "modified" value of the certificate.
//
// The delete releases the IP addresses of the certificate and its ID can no longer be used as
// CertToRefresh. To replace a certificate, create its successor with CertToRefresh and do not
// delete the old certificate first: the API removes it as part of the refresh.
//
// Deleting the last certificate of a managed SSL certificate request can delete the request too.
// Its automatic renewal ends with it.
//
// The returned certificate is the answer to the update: the certificate without subdomains, as it
// was right before the delete. Once the update succeeded, the passed certificate loses its
// subdomains too and takes the "modified" value the update returned.
//
// An error of the delete request is returned wrapped, errors.As still finds the *APIError. At that
// point the subdomains are already removed. When the API refused the delete, the certificate still
// exists and the passed certificate can be passed again. When the answer got lost, for example in
// a timeout, the certificate can be deleted all the same: read it again before a second call.
func (api *API) DeleteSSLCertificateContext(ctx context.Context, cert *SSLCertificate, domainId int) (*SSLCertificate, error) {
	for _, operation := range []string{"updateSSLCertificate", "deleteSSLCertificate"} {
		if _, ok := api.methods[operation]; !ok {
			return nil, fmt.Errorf("passed action [%s] is not supported", operation)
		}
	}

	if cert == nil || cert.Certificate == nil {
		return nil, errors.New("missing SSL certificate to delete")
	}

	// The update only has to remove the subdomains. It sends no intermediates, so the API keeps
	// the stored chain. A chain that is sent is validated again on save: an intermediate that
	// expired since the upload would reject the update and the certificate could not be deleted.
	unassign := *cert
	unassign.Subdomains = nil
	unassign.Intermediates = nil

	unassigned, err := api.UpdateSSLCertificateContext(ctx, &unassign, domainId)
	if err != nil {
		return nil, err
	}

	// The passed certificate follows the update. A second call with it then passes the version
	// check of the update when the delete below fails.
	cert.Subdomains = []string{}
	if unassigned.Certificate != nil && unassigned.Modified != nil {
		modified := *unassigned.Modified
		cert.Modified = &modified
	}

	definition := api.methods["deleteSSLCertificate"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, cert.ID)

	if _, err := api.call(ctx, definition, []byte{}); err != nil {
		return nil, fmt.Errorf("the subdomains of SSL certificate %d are removed, the delete failed: %w", cert.ID, err)
	}

	return unassigned, nil
}

// DeleteSSLCertificate is equivalent to DeleteSSLCertificateContext with context.Background().
//
// Deprecated: use DeleteSSLCertificateContext.
func (api *API) DeleteSSLCertificate(cert *SSLCertificate, domainId int) (*SSLCertificate, error) {
	return api.DeleteSSLCertificateContext(context.Background(), cert, domainId)
}

// sslCertificateSaveResult carries the saved certificate together with the warnings of the same
// response. The generic call path returns a single value, and the warnings only exist in the
// response envelope, so the save decoder has to hand both back through this wrapper.
type sslCertificateSaveResult struct {
	certificate *SSLCertificate
	warnings    []*Warning
}

// decodeSSLCertificateSaveResponse decodes the response of a certificate create or update and keeps
// the warningList, which the default decoder drops.
func decodeSSLCertificateSaveResponse(resp *http.Response, definition APIMethod) (any, error) {
	res, err := decodeBaseResponse(resp)
	if err != nil {
		return nil, err
	}

	result, err := prepareResult(*res, definition)
	if err != nil {
		return nil, err
	}

	certificate, ok := result.(*SSLCertificate)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	return &sslCertificateSaveResult{certificate: certificate, warnings: res.WarningList}, nil
}

func (api *API) saveSSLCertificate(ctx context.Context, definition APIMethod, cert *SSLCertificate) (*SSLCertificate, []*Warning, error) {
	result, err := api.call(ctx, definition, cert)
	if err != nil {
		return nil, nil, err
	}

	saved, ok := result.(*sslCertificateSaveResult)
	if !ok {
		return nil, nil, fmt.Errorf("unexpected result type %T", result)
	}

	return saved.certificate, saved.warnings, nil
}
