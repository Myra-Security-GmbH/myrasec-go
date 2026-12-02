package myrasec

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// getMaintenanceMethods returns Maintenance related API calls
func getMaintenanceMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"listMaintenances": {
			Name:   "listMaintenances",
			Action: "domain/%d/%s/maintenances",
			Method: http.MethodGet,
			Result: []Maintenance{},
		},
		"listMaintenancesForDomain": {
			Name:   "listMaintenancesForDomain",
			Action: "domain/%d/maintenances",
			Method: http.MethodGet,
			Result: []Maintenance{},
		},
		"getMaintenance": {
			Name:               "getMaintenance",
			Action:             "domain/%d/maintenances/%d",
			Method:             http.MethodGet,
			Result:             Maintenance{},
			ResponseDecodeFunc: decodeSingleElementResponse,
		},
		"createMaintenance": {
			Name:   "createMaintenance",
			Action: "domain/%d/%s/maintenances",
			Method: http.MethodPost,
			Result: Maintenance{},
		},
		"updateMaintenance": {
			Name:   "updateMaintenance",
			Action: "domain/%d/%s/maintenances/%d",
			Method: http.MethodPut,
			Result: Maintenance{},
		},
		"deleteMaintenance": {
			Name:   "deleteMaintenance",
			Action: "domain/%d/%s/maintenances/%d",
			Method: http.MethodDelete,
			Result: Maintenance{},
		},
	}
}

// Maintenance represents a scheduled maintenance window for a specific domain (FQDN).
// It controls when the maintenance page is displayed to visitors.
type Maintenance struct {
	// ID is the unique identifier for the maintenance entry.
	// This value is server-generated and required for update and delete operations.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier for the maintenance entry. Server-generated; required for updates and deletes, but ignored during creation."`

	// Created indicates when the maintenance entry was created.
	// This is a server-managed, read-only value in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601 format). Server-managed, read-only."`

	// Modified serves as a version identifier for optimistic locking.
	// It records the last update time in ISO 8601 format. This field is required
	// for update and delete operations to ensure data consistency.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601 format). Required for updates and deletes to ensure data consistency (optimistic locking)."`

	// Start specifies when the maintenance window begins.
	// If nil, the maintenance starts immediately.
	Start *types.DateTime `json:"start,omitempty" jsonschema:"The start timestamp (ISO 8601). If null, maintenance starts immediately. Must be earlier than 'End'."`

	// End specifies when the maintenance window finishes.
	// Must be later than Start.
	End *types.DateTime `json:"end,omitempty" jsonschema:"The end timestamp (ISO 8601). Must be later than 'Start'."`

	// Active indicates if the maintenance mode is currently live.
	// This is a computed read-only value based on Start and End.
	Active bool `json:"active" jsonschema:"Read-only status flag indicating if maintenance is currently active. Do not set this directly; adjust 'start' and 'end' to control activation."`

	// Content contains the HTML code for the maintenance page.
	// Note: Avoid linking to resources on the maintenance domain itself.
	Content string `json:"content" jsonschema:"The raw HTML content. Important: Do not link to resources (images/CSS) hosted on the domain being put into maintenance. Use external domains or inline Base64 encoding for assets."`

	// ContentFrom allows copying content from another existing maintenance page.
	// If specified, the system copies the HTML from the referenced FQDN.
	ContentFrom string `json:"contentFrom,omitempty" jsonschema:"Optional: A valid FQDN to copy maintenance content from. If set, the content is copied from the referenced domain's existing maintenance page."`

	// FQDN is the fully qualified domain name this maintenance applies to.
	FQDN string `json:"fqdn" jsonschema:"The Fully Qualified Domain Name (FQDN) to apply maintenance mode to (e.g., 'www.example.com')."`

	// VHostID is the ID of the subdomain (VHost) the maintenance belongs to. Read-only, the
	// API ignores it on writes.
	VHostID int `json:"vhostId,omitempty" jsonschema:"The ID of the subdomain (VHost) the maintenance belongs to. Read-only."`
}

// ListMaintenancesContext returns a slice containing all maintenance pages for a subdomain
func (api *API) ListMaintenancesContext(ctx context.Context, domainId int, subDomainName string, params map[string]string) ([]Maintenance, error) {
	if _, ok := api.methods["listMaintenances"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listMaintenances")
	}

	definition := api.methods["listMaintenances"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]Maintenance)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// ListMaintenances is equivalent to ListMaintenancesContext with context.Background().
//
// Deprecated: use ListMaintenancesContext.
func (api *API) ListMaintenances(domainId int, subDomainName string, params map[string]string) ([]Maintenance, error) {
	return api.ListMaintenancesContext(context.Background(), domainId, subDomainName, params)
}

// ListMaintenancesForDomainContext returns the maintenance pages of all subdomains of a domain.
//
// The optional params are "search" (matches the content of a maintenance page),
// "presentAndFuture" ("true" returns the maintenance pages whose end date lies in the future,
// "false" the ones whose end date lies in the past), "page" and "pageSize".
// A maintenance page without an end date is in neither result.
// The API returns one page per request: the first 50 entries without paging params, all
// entries with a "pageSize" of "-1".
func (api *API) ListMaintenancesForDomainContext(ctx context.Context, domainId int, params map[string]string) ([]Maintenance, error) {
	if _, ok := api.methods["listMaintenancesForDomain"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listMaintenancesForDomain")
	}

	definition := api.methods["listMaintenancesForDomain"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]Maintenance)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// GetMaintenanceContext returns the maintenance page with the given identifier.
// The API answers an ID it does not find for the domain with an error (status 403). That
// includes the maintenance page of another domain.
func (api *API) GetMaintenanceContext(ctx context.Context, domainId int, maintenanceId int) (*Maintenance, error) {
	if _, ok := api.methods["getMaintenance"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "getMaintenance")
	}

	definition := api.methods["getMaintenance"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, maintenanceId)

	result, err := api.call(ctx, definition, map[string]string{})
	if err != nil {
		return nil, err
	}

	res, ok := result.(*Maintenance)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// CreateMaintenanceContext creates a new maintenance page for the passed subdomain (name) using the MYRA API
func (api *API) CreateMaintenanceContext(ctx context.Context, maintenance *Maintenance, domainId int, subDomainName string) (*Maintenance, error) {
	if _, ok := api.methods["createMaintenance"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "createMaintenance")
	}

	definition := api.methods["createMaintenance"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName)

	result, err := api.call(ctx, definition, maintenance)
	if err != nil {
		return nil, err
	}
	res, ok := result.(*Maintenance)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// CreateMaintenance is equivalent to CreateMaintenanceContext with context.Background().
//
// Deprecated: use CreateMaintenanceContext.
func (api *API) CreateMaintenance(maintenance *Maintenance, domainId int, subDomainName string) (*Maintenance, error) {
	return api.CreateMaintenanceContext(context.Background(), maintenance, domainId, subDomainName)
}

// UpdateMaintenanceContext updates the passed maintenance page using the MYRA API
func (api *API) UpdateMaintenanceContext(ctx context.Context, maintenance *Maintenance, domainId int, subDomainName string) (*Maintenance, error) {
	if _, ok := api.methods["updateMaintenance"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "updateMaintenance")
	}

	definition := api.methods["updateMaintenance"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName, maintenance.ID)

	result, err := api.call(ctx, definition, maintenance)
	if err != nil {
		return nil, err
	}
	res, ok := result.(*Maintenance)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// UpdateMaintenance is equivalent to UpdateMaintenanceContext with context.Background().
//
// Deprecated: use UpdateMaintenanceContext.
func (api *API) UpdateMaintenance(maintenance *Maintenance, domainId int, subDomainName string) (*Maintenance, error) {
	return api.UpdateMaintenanceContext(context.Background(), maintenance, domainId, subDomainName)
}

// DeleteMaintenanceContext deletes the passed maintenance page using the MYRA API
func (api *API) DeleteMaintenanceContext(ctx context.Context, maintenance *Maintenance, domainId int, subDomainName string) (*Maintenance, error) {
	if _, ok := api.methods["deleteMaintenance"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "deleteMaintenance")
	}

	definition := api.methods["deleteMaintenance"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName, maintenance.ID)

	_, err := api.call(ctx, definition, maintenance)
	if err != nil {
		return nil, err
	}
	return maintenance, nil
}

// DeleteMaintenance is equivalent to DeleteMaintenanceContext with context.Background().
//
// Deprecated: use DeleteMaintenanceContext.
func (api *API) DeleteMaintenance(maintenance *Maintenance, domainId int, subDomainName string) (*Maintenance, error) {
	return api.DeleteMaintenanceContext(context.Background(), maintenance, domainId, subDomainName)
}
