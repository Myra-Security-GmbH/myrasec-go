package myrasec

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// getDomainMethods returns Domain related API calls
func getDomainMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"getDomain": {
			Name:               "getDomain",
			Action:             "domains/%d",
			Method:             http.MethodGet,
			Result:             Domain{},
			ResponseDecodeFunc: decodeSingleElementResponse,
		},
		"listDomains": {
			Name:   "listDomains",
			Action: "domains",
			Method: http.MethodGet,
			Result: []Domain{},
		},
		"createDomain": {
			Name:   "createDomain",
			Action: "domains",
			Method: http.MethodPost,
			Result: Domain{},
		},
		"updateDomain": {
			Name:   "updateDomain",
			Action: "domains/%d",
			Method: http.MethodPut,
			Result: Domain{},
		},
		"deleteDomain": {
			Name:   "deleteDomain",
			Action: "domains/%d",
			Method: http.MethodDelete,
			Result: Domain{},
		},
	}
}

// Values of Domain.Environment.
const (
	DomainEnvironmentLive = "live"
	DomainEnvironmentTest = "test"
)

// Domain represents a website or zone managed by the Myra platform.
// It acts as the root object for all configuration settings, DNS records,
// and cache rules associated with a specific FQDN.
type Domain struct {
	// ID is the unique identifier for the domain.
	// This value is server-generated and required for update and delete operations.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier for the domain. Server-generated; required for updates and deletes, but ignored during creation."`

	// Created indicates when the domain was added to the system.
	// This is a server-managed, read-only value in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601 format). Server-managed, read-only."`

	// Modified serves as a version identifier for optimistic locking.
	// It records the last update time in ISO 8601 format. This field is required
	// for update and delete operations to ensure data consistency.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601 format). Required for updates and deletes to ensure data consistency (optimistic locking)."`

	// Name is the Fully Qualified Domain Name (FQDN).
	// This value is immutable once created.
	Name string `json:"name" jsonschema:"The Fully Qualified Domain Name (FQDN) (e.g., 'example.com'). Immutable after creation. To correct a typo, the domain must be deleted and recreated."`

	// AutoUpdate controls the immediate deployment of configuration changes.
	// If false, changes are saved to the database but not propagated to the edge/WAF
	// until re-enabled. Useful for performing atomic batch updates.
	AutoUpdate bool `json:"autoUpdate" jsonschema:"Controls deployment of config changes. If false, changes are saved only to the database and NOT deployed to the edge network until re-enabled. Use this for atomic batch updates."`

	// AutoDNS triggers an automatic DNS record import during creation.
	// Note: This relies on external DNS queries and may result in an incomplete list.
	AutoDNS bool `json:"autoDns" jsonschema:"If true during creation, the system attempts to scan and import existing DNS records. Note: Results may be incomplete depending on the DNS provider."`

	// Paused indicates if the WAF/Protection is currently suspended for this domain.
	Paused bool `json:"paused" jsonschema:"Indicates if the Myra protection/WAF is currently suspended (paused) for this domain."`

	// PausedUntil specifies the scheduled date for automatic reactivation of protection.
	PausedUntil *types.DateTime `json:"pausedUntil,omitempty" jsonschema:"The timestamp (ISO 8601) when protection will be automatically reactivated. Only relevant if 'paused' is true."`

	// Environment is the environment of the domain: "live" or "test", see the
	// DomainEnvironment constants. The API reads it on update only, a new domain is created
	// as "live". An update without it sets the domain to "live": read the domain, change it
	// and send it back to keep the stored value.
	Environment string `json:"environment,omitempty" jsonschema:"The environment of the domain. Possible values: 'live', 'test'. Read on update only: an update without it sets the domain to 'live'."`

	// Template is a text the API stores with the domain. It is written on create and on
	// every update: an update without it removes the stored value.
	Template string `json:"template,omitempty" jsonschema:"A text the API stores with the domain. Written on create and on every update: an update without it removes the stored value."`

	// Locked reports whether the domain is locked. The API refuses changes to a locked domain
	// and to most of the objects that belong to it, like DNS records, settings, WAF rules,
	// maintenances and tag assignments. Read-only.
	Locked bool `json:"locked,omitempty" jsonschema:"True when the domain is locked: the API refuses changes to it and to most of the objects that belong to it. Read-only."`

	// Maintenance reports whether at least one maintenance of the domain is marked as active
	// (Maintenance.Active). The API reports it for a domain with an active DNS record only.
	// Read-only.
	Maintenance bool `json:"maintenance,omitempty" jsonschema:"True when at least one maintenance of the domain is marked as active and the domain has an active DNS record. Read-only."`

	// OrganizationID is the ID of the organization the domain belongs to. Read-only.
	OrganizationID int `json:"organizationId,omitempty" jsonschema:"The ID of the organization the domain belongs to. Read-only."`

	// TagID is the ID of a tag that is assigned to the domain as a whole. Only the list
	// fills it and only when the "tagType" parameter names a tag type: it is a tag of that
	// type then, one of them when the domain has several. Read-only.
	TagID int `json:"tagId,omitempty" jsonschema:"The ID of a tag that is assigned to the domain as a whole. Filled by the list only, for the tag type passed as 'tagType'. Read-only."`

	// Reversed indicates if the domain is reversed.
	Reversed bool `json:"reversed" jsonschema:"Indicates whether the domain is reversed (boolean flag)."`

	// Verified reports whether the ownership of the domain is verified. A domain that is not
	// verified (false) is stored but not published and gets no certificates, no statistics and no
	// cache clears. A domain is created this way when its name overlaps with a domain of another
	// account; the support can also revoke the verification of an existing domain. The dashboard
	// shows the reason and what resolves it (a TXT record or the support). Read-only, the API
	// ignores it on writes. Nil when the API did not return it.
	Verified *bool `json:"verified,omitempty" jsonschema:"Whether the domain ownership is verified. False means the domain is not published and gets no certificates, statistics or cache clears: it was created with a name that overlaps with a domain of another account or the support revoked its verification. The dashboard shows the reason and the next step. Read-only."`
}

// IsPendingVerification reports whether the API returned the domain as not verified (Verified is
// false). A domain without the attribute (an API version without domain verification) is not pending.
func (d *Domain) IsPendingVerification() bool {
	return d.Verified != nil && !*d.Verified
}

// GetDomainContext returns a single domain with/for the given identifier
func (api *API) GetDomainContext(ctx context.Context, id int) (*Domain, error) {
	if _, ok := api.methods["getDomain"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "getDomain")
	}

	definition := api.methods["getDomain"]
	definition.Action = fmt.Sprintf(definition.Action, id)

	result, err := api.call(ctx, definition, map[string]string{})
	if err != nil {
		return nil, err
	}

	res, ok := result.(*Domain)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// GetDomain is equivalent to GetDomainContext with context.Background().
//
// Deprecated: use GetDomainContext.
func (api *API) GetDomain(id int) (*Domain, error) {
	return api.GetDomainContext(context.Background(), id)
}

// ListDomainsContext returns a slice containing all visible domains
//
// The optional params include "search", "page", "pageSize" and "tagType". A tag type
// ("CONFIG", "WAF", "CACHE" or "INFORMATION", in upper or lower case) as "tagType" fills
// Domain.TagID of every domain that has a tag of this type assigned as a whole. It does not
// filter the list.
func (api *API) ListDomainsContext(ctx context.Context, params map[string]string) ([]Domain, error) {
	if _, ok := api.methods["listDomains"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listDomains")
	}

	definition := api.methods["listDomains"]

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]Domain)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// ListDomains is equivalent to ListDomainsContext with context.Background().
//
// Deprecated: use ListDomainsContext.
func (api *API) ListDomains(params map[string]string) ([]Domain, error) {
	return api.ListDomainsContext(context.Background(), params)
}

// CreateDomainContext creates a new domain using the MYRA API
func (api *API) CreateDomainContext(ctx context.Context, domain *Domain) (*Domain, error) {
	if _, ok := api.methods["createDomain"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "createDomain")
	}

	definition := api.methods["createDomain"]

	result, err := api.call(ctx, definition, domain)
	if err != nil {
		return nil, err
	}
	res, ok := result.(*Domain)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// CreateDomain is equivalent to CreateDomainContext with context.Background().
//
// Deprecated: use CreateDomainContext.
func (api *API) CreateDomain(domain *Domain) (*Domain, error) {
	return api.CreateDomainContext(context.Background(), domain)
}

// UpdateDomainContext updates the passed domain using the MYRA API
func (api *API) UpdateDomainContext(ctx context.Context, domain *Domain) (*Domain, error) {
	if _, ok := api.methods["updateDomain"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "updateDomain")
	}

	definition := api.methods["updateDomain"]
	definition.Action = fmt.Sprintf(definition.Action, domain.ID)

	result, err := api.call(ctx, definition, domain)
	if err != nil {
		return nil, err
	}
	res, ok := result.(*Domain)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// UpdateDomain is equivalent to UpdateDomainContext with context.Background().
//
// Deprecated: use UpdateDomainContext.
func (api *API) UpdateDomain(domain *Domain) (*Domain, error) {
	return api.UpdateDomainContext(context.Background(), domain)
}

// DeleteDomainContext deletes the passed domain using the MYRA API
func (api *API) DeleteDomainContext(ctx context.Context, domain *Domain) (*Domain, error) {
	if _, ok := api.methods["deleteDomain"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "deleteDomain")
	}

	definition := api.methods["deleteDomain"]
	definition.Action = fmt.Sprintf(definition.Action, domain.ID)

	_, err := api.call(ctx, definition, domain)
	if err != nil {
		return nil, err
	}
	return domain, nil
}

// DeleteDomain is equivalent to DeleteDomainContext with context.Background().
//
// Deprecated: use DeleteDomainContext.
func (api *API) DeleteDomain(domain *Domain) (*Domain, error) {
	return api.DeleteDomainContext(context.Background(), domain)
}
