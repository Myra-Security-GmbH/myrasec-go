package myrasec

import (
	"context"
	"testing"
)

// domainCrudCases holds the delete of a domain.
func domainCrudCases() []crudCase {
	stored := func() *Domain {
		return &Domain{ID: 1, Modified: crudDate(crudModified), Name: "example.com", AutoUpdate: true}
	}

	return []crudCase{
		{
			name:      "DeleteDomainContext",
			operation: "deleteDomain",
			route:     "DELETE /domains/1",
			answer:    crudDeleted,
			want:      stored(),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteDomainContext(ctx, stored())
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteDomain(stored())
			},
		},
	}
}

func TestDomainCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, domainCrudCases())
}
