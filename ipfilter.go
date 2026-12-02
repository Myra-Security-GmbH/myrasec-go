package myrasec

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// getIPFilterMethods returns IP Filter related API calls
func getIPFilterMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"getIPFilter": {
			Name:               "getIPFilter",
			Action:             "domain/%d/ip-filters/%s/%d",
			Method:             http.MethodGet,
			Result:             IPFilter{},
			ResponseDecodeFunc: decodeSingleElementResponse,
		},
		"listIPFilters": {
			Name:   "listIPFilters",
			Action: "domain/%d/ip-filters/%s",
			Method: http.MethodGet,
			Result: []IPFilter{},
		},
		"createIPFilter": {
			Name:   "createIPFilter",
			Action: "domain/%d/ip-filters/%s",
			Method: http.MethodPost,
			Result: IPFilter{},
		},
		"updateIPFilter": {
			Name:   "updateIPFilter",
			Action: "domain/%d/ip-filters/%s/%d",
			Method: http.MethodPut,
			Result: IPFilter{},
		},
		"deleteIPFilter": {
			Name:   "deleteIPFilter",
			Action: "domain/%d/ip-filters/%s/%d",
			Method: http.MethodDelete,
			Result: IPFilter{},
		},
		"exportIPFilters": {
			Name:               "exportIPFilters",
			Action:             "domain/%d/ip-filters/%s/export",
			Method:             http.MethodGet,
			ResponseDecodeFunc: decodeStringValue,
		},
		"importIPFilters": {
			Name:               "importIPFilters",
			Action:             "domain/%d/ip-filters/%s/import?type=%s",
			Method:             http.MethodPost,
			ResponseDecodeFunc: decodeIPFilterImportResponse,
		},
	}
}

// decodeIPFilterImportResponse decodes the answer of the IP filter import: an envelope
// without an object. The API reports the entries it refused as violations, with or without
// the error flag of the envelope, so a violation is returned as an APIError.
func decodeIPFilterImportResponse(resp *http.Response, definition APIMethod) (any, error) {
	res, err := decodeBaseResponse(resp)
	if err != nil {
		return nil, err
	}

	if len(res.ViolationList) > 0 {
		return nil, newAPIErrorFromEnvelope(resp.StatusCode, res.ErrorMessage, res.ViolationList)
	}

	return nil, nil
}

// IPFilter represents an access control rule for a specific subdomain.
// It allows blocking or whitelisting of traffic based on IP addresses or CIDR ranges.
type IPFilter struct {
	// ID is the unique identifier for the IP filter.
	// This value is server-generated and required for update and delete operations.
	ID int `json:"id,omitempty" jsonschema:"The unique identifier for the IP filter. Server-generated; required for updates and deletes, but ignored during creation."`

	// Created indicates when the filter was added.
	// This is a server-managed, read-only value in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601 format). Server-managed, read-only."`

	// Modified serves as a version identifier for optimistic locking.
	// It records the last update time in ISO 8601 format. This field is required
	// for update and delete operations to ensure data consistency.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601 format). Required for updates and deletes to ensure data consistency (optimistic locking)."`

	// ExpireDate schedules the automatic deactivation of the filter.
	// If nil, the filter remains active until manually disabled or deleted.
	ExpireDate *types.DateTime `json:"expireDate,omitempty" jsonschema:"The timestamp (ISO 8601) when the filter will be automatically deactivated. If null, the filter remains active indefinitely."`

	// Value is the IP address or CIDR range to match.
	// Supports IPv4 and IPv6. Note: IPv6 ranges are restricted to /128.
	Value string `json:"value" jsonschema:"The IP address or CIDR notation (e.g., '1.2.3.4' or '10.0.0.0/24'). Supports IPv4 and IPv6. Note: IPv6 is limited to /128 subnets."`

	// Type defines the action to take when the filter matches.
	// Valid values are BLACKLIST, WHITELIST or WHITELIST_REQUEST_LIMITER.
	Type string `json:"type" jsonschema:"The action type for the filter. Valid values: 'BLACKLIST', 'WHITELIST', 'WHITELIST_REQUEST_LIMITER'."`

	// Comment provides a descriptive note for the filter rule.
	Comment string `json:"comment,omitempty" jsonschema:"A descriptive comment or note for this IP filter."`

	// Enabled controls whether the filter is currently active.
	Enabled bool `json:"enabled" jsonschema:"Indicates if the IP filter rule is currently active (enabled) or inactive."`

	// SubDomainName is the FQDN of the subdomain this filter applies to.
	// This value is typically set via the URL context and is immutable on the object itself.
	SubDomainName string `json:"subDomainName" jsonschema:"The FQDN of the subdomain this filter belongs to. Immutable; usually inferred from the URL parameter or set once during creation."`
}

// GetIPFilterContext returns a single ip filter with/for the given identifier
func (api *API) GetIPFilterContext(ctx context.Context, domainId int, subDomainName string, id int) (*IPFilter, error) {
	if _, ok := api.methods["getIPFilter"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "getIPFilter")
	}

	definition := api.methods["getIPFilter"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName, id)

	result, err := api.call(ctx, definition, map[string]string{})
	if err != nil {
		return nil, err
	}

	res, ok := result.(*IPFilter)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// GetIPFilter is equivalent to GetIPFilterContext with context.Background().
//
// Deprecated: use GetIPFilterContext.
func (api *API) GetIPFilter(domainId int, subDomainName string, id int) (*IPFilter, error) {
	return api.GetIPFilterContext(context.Background(), domainId, subDomainName, id)
}

// ListIPFiltersContext returns a slice containing all visible ip filters for a subdomain
func (api *API) ListIPFiltersContext(ctx context.Context, domainId int, subDomainName string, params map[string]string) ([]IPFilter, error) {
	if _, ok := api.methods["listIPFilters"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listIPFilters")
	}

	definition := api.methods["listIPFilters"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]IPFilter)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// ListIPFilters is equivalent to ListIPFiltersContext with context.Background().
//
// Deprecated: use ListIPFiltersContext.
func (api *API) ListIPFilters(domainId int, subDomainName string, params map[string]string) ([]IPFilter, error) {
	return api.ListIPFiltersContext(context.Background(), domainId, subDomainName, params)
}

// CreateIPFilterContext creates a new ip filter for the passed subdomain (name) using the MYRA API
func (api *API) CreateIPFilterContext(ctx context.Context, filter *IPFilter, domainId int, subDomainName string) (*IPFilter, error) {
	if _, ok := api.methods["createIPFilter"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "createIPFilter")
	}

	definition := api.methods["createIPFilter"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName)

	result, err := api.call(ctx, definition, filter)
	if err != nil {
		return nil, err
	}
	res, ok := result.(*IPFilter)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// CreateIPFilter is equivalent to CreateIPFilterContext with context.Background().
//
// Deprecated: use CreateIPFilterContext.
func (api *API) CreateIPFilter(filter *IPFilter, domainId int, subDomainName string) (*IPFilter, error) {
	return api.CreateIPFilterContext(context.Background(), filter, domainId, subDomainName)
}

// UpdateIPFilterContext updates the passed ip filter using the MYRA API
func (api *API) UpdateIPFilterContext(ctx context.Context, filter *IPFilter, domainId int, subDomainName string) (*IPFilter, error) {
	if _, ok := api.methods["updateIPFilter"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "updateIPFilter")
	}

	definition := api.methods["updateIPFilter"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName, filter.ID)

	result, err := api.call(ctx, definition, filter)
	if err != nil {
		return nil, err
	}
	res, ok := result.(*IPFilter)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// UpdateIPFilter is equivalent to UpdateIPFilterContext with context.Background().
//
// Deprecated: use UpdateIPFilterContext.
func (api *API) UpdateIPFilter(filter *IPFilter, domainId int, subDomainName string) (*IPFilter, error) {
	return api.UpdateIPFilterContext(context.Background(), filter, domainId, subDomainName)
}

// DeleteIPFilterContext deletes the passed ip filter using the MYRA API
func (api *API) DeleteIPFilterContext(ctx context.Context, filter *IPFilter, domainId int, subDomainName string) (*IPFilter, error) {
	if _, ok := api.methods["deleteIPFilter"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "deleteIPFilter")
	}

	definition := api.methods["deleteIPFilter"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName, filter.ID)

	_, err := api.call(ctx, definition, filter)
	if err != nil {
		return nil, err
	}
	return filter, nil
}

// DeleteIPFilter is equivalent to DeleteIPFilterContext with context.Background().
//
// Deprecated: use DeleteIPFilterContext.
func (api *API) DeleteIPFilter(filter *IPFilter, domainId int, subDomainName string) (*IPFilter, error) {
	return api.DeleteIPFilterContext(context.Background(), filter, domainId, subDomainName)
}

// ipFilterTypes are the values the API knows as the type of an IP filter. ALLOWLIST, BLOCKLIST
// and ALLOWLIST_REQUEST_LIMITER are other names for WHITELIST, BLACKLIST and
// WHITELIST_REQUEST_LIMITER.
var ipFilterTypes = []string{
	"WHITELIST",
	"BLACKLIST",
	"WHITELIST_REQUEST_LIMITER",
	"ALLOWLIST",
	"BLOCKLIST",
	"ALLOWLIST_REQUEST_LIMITER",
}

// checkIPFilterType returns an error for a type the API does not know. The export and the
// import do not refuse such a type themselves: they stop filtering by type instead.
func checkIPFilterType(filterType string) error {
	if slices.Contains(ipFilterTypes, filterType) {
		return nil
	}

	return fmt.Errorf("[%s] is not an IP filter type, expected one of %s", filterType, strings.Join(ipFilterTypes, ", "))
}

// ExportIPFiltersContext returns the IP filters of a subdomain as a CSV file.
//
// filterType limits the export to one type: BLACKLIST, WHITELIST or
// WHITELIST_REQUEST_LIMITER. The API knows them as BLOCKLIST, ALLOWLIST and
// ALLOWLIST_REQUEST_LIMITER too. Any other value is refused without a request, because the
// API ignores a type it does not know and exports the filters of all types then. The file
// has no column for the type: with an empty filterType the filters of all types are exported
// and cannot be told apart anymore.
//
// The first line holds the column names "IP,Expires on,Comments". Every further line is one
// filter: the address in CIDR notation, the expire date (empty without one) and the comment.
// Enabled and disabled filters are exported alike. The API writes the comment as it is, a
// comma or a quote in it is not escaped.
func (api *API) ExportIPFiltersContext(ctx context.Context, domainId int, subDomainName string, filterType string) (string, error) {
	if _, ok := api.methods["exportIPFilters"]; !ok {
		return "", fmt.Errorf("passed action [%s] is not supported", "exportIPFilters")
	}

	definition := api.methods["exportIPFilters"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName)

	params := map[string]string{}
	if filterType != "" {
		if err := checkIPFilterType(filterType); err != nil {
			return "", err
		}
		params["type"] = filterType
	}

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return "", err
	}

	csv, ok := result.(string)
	if !ok {
		return "", fmt.Errorf("unexpected result type %T", result)
	}

	return csv, nil
}

// ImportIPFiltersContext imports IP filters of the type filterType into a subdomain. The
// type is BLACKLIST, WHITELIST or WHITELIST_REQUEST_LIMITER. The API knows them as BLOCKLIST,
// ALLOWLIST and ALLOWLIST_REQUEST_LIMITER too. Any other value is refused without a request:
// the API does not refuse an unknown type, it matches existing filters of all types then and
// changes them.
//
// csv holds one filter per line: the address or range, optionally followed by an expire date
// and a comment, separated by commas. A line with column names, like the first line of an
// export, is not allowed.
//
// A filter of the same type that exists for the address already is updated: its prefix
// length, expire date and comment are replaced by the values of the line. Every imported
// filter is enabled.
//
// The API imports line by line. An entry it refuses is not created, all other lines are
// imported anyway. The returned APIError then has the status code 201 and the violations of
// the refused entries. The violations do not tell which line they belong to. Their number
// need not match the number of refused lines. A refused line for a filter that exists
// already can still change that filter, so read the filters after such an error.
func (api *API) ImportIPFiltersContext(ctx context.Context, domainId int, subDomainName string, filterType string, csv string) error {
	if _, ok := api.methods["importIPFilters"]; !ok {
		return fmt.Errorf("passed action [%s] is not supported", "importIPFilters")
	}

	// The API answers a request without type with status 400 and no message.
	if filterType == "" {
		return errors.New("missing IP filter type for the import")
	}
	if err := checkIPFilterType(filterType); err != nil {
		return err
	}

	definition := api.methods["importIPFilters"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName, url.QueryEscape(filterType))

	// The CSV is the request body as it is. The request keeps the JSON content type of every
	// other request: the request signature is calculated with it.
	_, err := api.call(ctx, definition, []byte(csv))

	return err
}
