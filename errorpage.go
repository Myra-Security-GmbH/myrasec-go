package myrasec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// getErrorPageMethods returns Error Page related API calls
func getErrorPageMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"listErrorPages": {
			Name:   "listErrorPages",
			Action: "domain/%d/errorpages",
			Method: http.MethodGet,
			Result: []ErrorPage{},
		},
		"listErrorPagesGrouped": {
			Name:               "listErrorPagesGrouped",
			Action:             "domain/%d/errorpages-grouped",
			Method:             http.MethodGet,
			Result:             map[string][]ErrorPage{},
			ResponseDecodeFunc: decodeGroupedErrorPagesResponse,
		},
		"getErrorPage": {
			Name:               "getErrorPage",
			Action:             "domain/%d/errorpages/%d",
			Method:             http.MethodGet,
			Result:             ErrorPage{},
			ResponseDecodeFunc: decodeSingleElementResponse,
		},
		"createErrorPage": {
			Name:               "createErrorPage",
			Action:             "domain/%d/errorpages",
			Method:             http.MethodPost,
			Result:             ErrorPage{},
			ResponseDecodeFunc: decodeErrorPageResponse,
		},
		"updateErrorPage": {
			Name:               "updateErrorPage",
			Action:             "domain/%d/errorpages",
			Method:             http.MethodPost,
			Result:             ErrorPage{},
			ResponseDecodeFunc: decodeErrorPageResponse,
		},
		"deleteErrorPage": {
			Name:   "deleteErrorPage",
			Action: "domain/%d/errorpages",
			Method: http.MethodDelete,
			Result: ErrorPage{},
		},
	}
}

// errorPageUpdate
type errorPageUpdate struct {
	ID          int                     `json:"id,omitempty"`
	PageContent string                  `json:"pageContent,omitempty"`
	Selection   map[string]map[int]bool `json:"selection,omitempty"`
	Created     *types.DateTime         `json:"created,omitempty"`
	Modified    *types.DateTime         `json:"modified,omitempty"`
}

// ErrorPage represents a custom HTML error page configuration (e.g., 404, 500).
// Unlike other objects, it is uniquely identified by the combination of SubDomainName
// and ErrorCode, rather than the numeric ID.
type ErrorPage struct {
	// ID is the internal system identifier for the object.
	// This value is read-only and ignored for update and delete operations.
	ID int `json:"id,omitempty" jsonschema:"System-assigned numeric identifier. Read-only. This value is ignored during updates or deletes; use ErrorCode and SubDomainName to identify the resource instead."`

	// Created indicates when the error page was created.
	// This is a server-managed, read-only value in ISO 8601 format.
	Created *types.DateTime `json:"created,omitempty" jsonschema:"The timestamp of creation (ISO 8601 format). Server-managed, read-only. Informational only."`

	// Modified serves as a version identifier for optimistic locking.
	// It records the last update time in ISO 8601 format. This field is required
	// for update and delete operations to ensure data consistency.
	Modified *types.DateTime `json:"modified,omitempty" jsonschema:"The last update timestamp (ISO 8601 format). Required for updates and deletes to ensure data consistency (optimistic locking)."`

	// ErrorCode is the HTTP status code the error page is served for, or 9999 for blocked requests.
	// Valid values: 400, 404, 405, 413, 429, 500, 502, 503, 504, 9999.
	// Any other code is rejected by the API with an HTTP 400 whose violation message is
	// "Unsupported error code.".
	// This value is part of the composite unique key and is immutable once created.
	ErrorCode int `json:"errorCode,omitempty" jsonschema:"The HTTP status code the error page is served for, or 9999 for blocked requests. Valid values: 400, 404, 405, 413, 429, 500, 502, 503, 504, 9999. Any other code is rejected by the API with an HTTP 400 whose violation message is 'Unsupported error code.'. Part of the composite unique key. Immutable after creation."`

	// Content contains the raw HTML code to be rendered.
	Content string `json:"content,omitempty" jsonschema:"The raw HTML content to be displayed for this error page."`

	// SubDomainName is the FQDN for which this error page is configured.
	// This value is part of the composite unique key and is immutable once created.
	SubDomainName string `json:"subDomainName,omitempty" jsonschema:"The target subdomain FQDN (e.g., 'shop.example.com'). Part of the composite unique key. Immutable after creation."`
}

// GetErrorPageContext returns a single error page with/for the given identifier
func (api *API) GetErrorPageContext(ctx context.Context, domainId int, pageId int) (*ErrorPage, error) {
	if _, ok := api.methods["getErrorPage"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "getErrorPage")
	}

	definition := api.methods["getErrorPage"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, pageId)

	result, err := api.call(ctx, definition, map[string]string{})
	if err != nil {
		return nil, err
	}

	res, ok := result.(*ErrorPage)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// GetErrorPage is equivalent to GetErrorPageContext with context.Background().
//
// Deprecated: use GetErrorPageContext.
func (api *API) GetErrorPage(domainId int, pageId int) (*ErrorPage, error) {
	return api.GetErrorPageContext(context.Background(), domainId, pageId)
}

// ListErrorPagesContext returns a slice containing all error pages
func (api *API) ListErrorPagesContext(ctx context.Context, domainId int, params map[string]string) ([]ErrorPage, error) {
	if _, ok := api.methods["listErrorPages"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listErrorPages")
	}

	definition := api.methods["listErrorPages"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*[]ErrorPage)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return *res, nil
}

// ListErrorPages is equivalent to ListErrorPagesContext with context.Background().
//
// Deprecated: use ListErrorPagesContext.
func (api *API) ListErrorPages(domainId int, params map[string]string) ([]ErrorPage, error) {
	return api.ListErrorPagesContext(context.Background(), domainId, params)
}

// ListErrorPagesGroupedContext returns the error pages of a domain grouped by subdomain.
// The keys of the returned map are the subdomain names without a trailing dot.
//
// The entries carry no Content: the API leaves it out of this list. GetErrorPageContext
// returns it for a single error page, ListErrorPagesContext with "includeContent" for all
// error pages of the domain.
//
// The optional params are "search" (matches the subdomain name), "sort" ("subDomainName:asc"
// or "subDomainName:desc"), "page" and "pageSize". The paging counts subdomains, not error
// pages: a page holds all error pages of up to "pageSize" subdomains, 50 by default.
// A "pageSize" of "-1" is not available for this list.
func (api *API) ListErrorPagesGroupedContext(ctx context.Context, domainId int, params map[string]string) (map[string][]ErrorPage, error) {
	if _, ok := api.methods["listErrorPagesGrouped"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listErrorPagesGrouped")
	}

	definition := api.methods["listErrorPagesGrouped"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*map[string][]ErrorPage)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}

	// With caching enabled the decoded map is the one the cache holds and hands out on every
	// hit. The caller gets a copy of everything it can change: the map, the lists and the
	// timestamps of the error pages. A change to one result must not show up in later
	// answers. Two callers must not write to the same data either.
	return cloneGroupedErrorPages(*res), nil
}

// cloneGroupedErrorPages returns a deep copy of the passed error pages by subdomain: a new
// map with new lists whose entries point to timestamps of their own. A nil map stays nil,
// a nil list too.
func cloneGroupedErrorPages(grouped map[string][]ErrorPage) map[string][]ErrorPage {
	if grouped == nil {
		return nil
	}

	clone := make(map[string][]ErrorPage, len(grouped))
	for subDomainName, errorPages := range grouped {
		copied := slices.Clone(errorPages)
		for i := range copied {
			copied[i].Created = cloneDateTime(copied[i].Created)
			copied[i].Modified = cloneDateTime(copied[i].Modified)
		}
		clone[subDomainName] = copied
	}

	return clone
}

// cloneDateTime returns a copy of the passed timestamp. It returns nil for nil.
func cloneDateTime(dateTime *types.DateTime) *types.DateTime {
	if dateTime == nil {
		return nil
	}

	clone := *dateTime
	return &clone
}

// decodeGroupedErrorPagesResponse decodes the response of the grouped error page list.
// The API returns "data" as a JSON object with one attribute per subdomain. Without any
// error page it returns an empty list instead, so the standard decoders cannot be used.
func decodeGroupedErrorPagesResponse(resp *http.Response, _ APIMethod) (any, error) {
	var raw struct {
		Error         bool            `json:"error"`
		ErrorMessage  string          `json:"errorMessage"`
		ViolationList []*Violation    `json:"violationList,omitempty"`
		Data          json.RawMessage `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	if raw.Error {
		return nil, newAPIErrorFromEnvelope(resp.StatusCode, raw.ErrorMessage, raw.ViolationList)
	}

	pages := map[string][]ErrorPage{}

	data := bytes.TrimSpace(raw.Data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return &pages, nil
	}

	if data[0] == '[' {
		var list []json.RawMessage
		if err := json.Unmarshal(data, &list); err != nil {
			return nil, err
		}
		if len(list) > 0 {
			return nil, errors.New("unexpected API response: error pages are not grouped by subdomain")
		}
		return &pages, nil
	}

	if err := json.Unmarshal(data, &pages); err != nil {
		return nil, err
	}
	return &pages, nil
}

// CreateErrorPageContext creates a new error page using the MYRA API
func (api *API) CreateErrorPageContext(ctx context.Context, errorPage *ErrorPage, domainId int) (*ErrorPage, error) {
	if _, ok := api.methods["createErrorPage"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "createErrorPage")
	}

	definition := api.methods["createErrorPage"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	errorPageUpdate := convertErrorPageToErrorPageUpdate(errorPage)
	res, err := api.call(ctx, definition, errorPageUpdate)
	if err != nil {
		return nil, err
	}

	if err := enrichErrorPageIdentity(errorPage, res); err != nil {
		return nil, err
	}

	return errorPage, nil
}

// CreateErrorPage is equivalent to CreateErrorPageContext with context.Background().
//
// Deprecated: use CreateErrorPageContext.
func (api *API) CreateErrorPage(errorPage *ErrorPage, domainId int) (*ErrorPage, error) {
	return api.CreateErrorPageContext(context.Background(), errorPage, domainId)
}

// UpdateErrorPageContext updates the passed error page using the MYRA API
func (api *API) UpdateErrorPageContext(ctx context.Context, errorPage *ErrorPage, domainId int) (*ErrorPage, error) {
	if _, ok := api.methods["updateErrorPage"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "updateErrorPage")
	}

	definition := api.methods["updateErrorPage"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	errorPageUpdate := convertErrorPageToErrorPageUpdate(errorPage)
	res, err := api.call(ctx, definition, errorPageUpdate)
	if err != nil {
		return nil, err
	}

	if err := enrichErrorPageIdentity(errorPage, res); err != nil {
		return nil, err
	}

	return errorPage, nil
}

// UpdateErrorPage is equivalent to UpdateErrorPageContext with context.Background().
//
// Deprecated: use UpdateErrorPageContext.
func (api *API) UpdateErrorPage(errorPage *ErrorPage, domainId int) (*ErrorPage, error) {
	return api.UpdateErrorPageContext(context.Background(), errorPage, domainId)
}

// DeleteErrorPageContext deletes the passed error page using the MYRA API
func (api *API) DeleteErrorPageContext(ctx context.Context, errorPage *ErrorPage, domainId int) (*ErrorPage, error) {
	if _, ok := api.methods["deleteErrorPage"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "deleteErrorPage")
	}

	definition := api.methods["deleteErrorPage"]
	definition.Action = fmt.Sprintf(definition.Action, domainId)

	errorPageUpdate := convertErrorPageToErrorPageUpdate(errorPage)
	_, err := api.call(ctx, definition, errorPageUpdate)
	if err != nil {
		return nil, err
	}
	return errorPage, nil
}

// DeleteErrorPage is equivalent to DeleteErrorPageContext with context.Background().
//
// Deprecated: use DeleteErrorPageContext.
func (api *API) DeleteErrorPage(errorPage *ErrorPage, domainId int) (*ErrorPage, error) {
	return api.DeleteErrorPageContext(context.Background(), errorPage, domainId)
}

// decodeErrorPageResponse decodes the save (create/update) response of an error page.
// A server carrying the companion change echoes the persisted page(s) in the "data"
// envelope, so the first element is decoded into an *ErrorPage (carrying the
// server-assigned id, created and modified).
//
// A server without that change answers with an empty data array ({"data": []}); in
// that case a nil result is returned so the caller keeps the object it sent. The save
// endpoint is a bulk operation, but this client only ever selects a single
// subdomain/errorCode pair, so the response holds at most one element.
func decodeErrorPageResponse(resp *http.Response, definition APIMethod) (any, error) {
	res, err := decodeBaseResponse(resp)
	if err != nil {
		return nil, err
	}

	if res == nil || len(res.Data) == 0 {
		return nil, nil
	}

	return prepareSingleElementResult(*res, definition)
}

// enrichErrorPageIdentity copies the server-assigned identity fields (id, created,
// modified) from a decoded save response onto the error page the caller sent, leaving
// the caller's content/subdomain/code intact. When the save response was empty (res is
// nil, e.g. a server without the companion change), the caller's object is left
// unchanged. An unexpected result type is reported as an error, matching the rest of
// the package.
func enrichErrorPageIdentity(errorPage *ErrorPage, res any) error {
	if res == nil {
		return nil
	}

	created, ok := res.(*ErrorPage)
	if !ok {
		return fmt.Errorf("unexpected result type %T", res)
	}

	errorPage.ID = created.ID
	errorPage.Created = created.Created
	errorPage.Modified = created.Modified

	return nil
}

// convertErrorPageToErrorPageUpdate
func convertErrorPageToErrorPageUpdate(errorPage *ErrorPage) *errorPageUpdate {
	errorCode := map[int]bool{
		errorPage.ErrorCode: true,
	}
	selection := map[string]map[int]bool{
		errorPage.SubDomainName: errorCode,
	}

	return &errorPageUpdate{
		PageContent: errorPage.Content,
		Selection:   selection,
	}
}
