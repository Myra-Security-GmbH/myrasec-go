package myrasec

import (
	"context"
	"testing"
)

// ipFilterCrudAnswer is the filter 7 of www.example.com the way the API answers a write
// that left the passed modified date.
func ipFilterCrudAnswer(modified string) string {
	return `{"id": 7, "created": "` + crudCreated + `", "modified": "` + modified + `", "comment": "scanner", "type": "BLACKLIST", "enabled": true,
		"expireDate": "2027-01-01T00:00:00+0100", "value": "192.0.2.10/32", "subDomainName": "www.example.com"}`
}

// ipFilterCrudFilter returns the filter of ipFilterCrudAnswer. Without an ID it is the
// filter before its create.
func ipFilterCrudFilter(id int, modified string) *IPFilter {
	filter := &IPFilter{
		ExpireDate:    crudDate("2027-01-01T00:00:00+0100"),
		Value:         "192.0.2.10/32",
		Type:          "BLACKLIST",
		Comment:       "scanner",
		Enabled:       true,
		SubDomainName: "www.example.com",
	}
	if id > 0 {
		filter.ID = id
		filter.Created = crudDate(crudCreated)
		filter.Modified = crudDate(modified)
	}

	return filter
}

// ipFilterCrudCases holds the create, the update and the delete of an IP filter. The API
// takes the subdomain from the route. An update finds the filter by the ID of the body,
// compares its modified date and answers with a new one.
func ipFilterCrudCases() []crudCase {
	written := `"value": "192.0.2.10/32", "type": "BLACKLIST", "comment": "scanner", "enabled": true, "expireDate": "2027-01-01T00:00:00+0100"`

	return []crudCase{
		{
			name:      "CreateIPFilterContext",
			operation: "createIPFilter",
			route:     "POST /domain/1/ip-filters/www.example.com",
			body:      `{` + written + `}`,
			answer:    crudCreatedAnswer(ipFilterCrudAnswer(crudCreated)),
			want:      ipFilterCrudFilter(7, crudCreated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateIPFilterContext(ctx, ipFilterCrudFilter(0, ""), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateIPFilter(ipFilterCrudFilter(0, ""), 1, "www.example.com")
			},
			decodes: true, checked: true,
		},
		{
			name:      "UpdateIPFilterContext",
			operation: "updateIPFilter",
			route:     "PUT /domain/1/ip-filters/www.example.com/7",
			body:      `{"id": 7, "modified": "` + crudModified + `", ` + written + `}`,
			answer:    crudAnswer(ipFilterCrudAnswer(crudUpdated)),
			want:      ipFilterCrudFilter(7, crudUpdated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateIPFilterContext(ctx, ipFilterCrudFilter(7, crudModified), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateIPFilter(ipFilterCrudFilter(7, crudModified), 1, "www.example.com")
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteIPFilterContext",
			operation: "deleteIPFilter",
			route:     "DELETE /domain/1/ip-filters/www.example.com/7",
			answer:    crudDeleted,
			want:      ipFilterCrudFilter(7, crudModified),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteIPFilterContext(ctx, ipFilterCrudFilter(7, crudModified), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteIPFilter(ipFilterCrudFilter(7, crudModified), 1, "www.example.com")
			},
		},
	}
}

func TestIPFilterCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, ipFilterCrudCases())
}
