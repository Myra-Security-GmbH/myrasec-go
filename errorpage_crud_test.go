package myrasec

import (
	"context"
	"testing"
)

// errorPageCrudCases holds the delete of an error page. The route names the domain only:
// the API reads from the body which pages of which subdomains it has to delete.
func errorPageCrudCases() []crudCase {
	stored := func() *ErrorPage {
		return &ErrorPage{ID: 7, ErrorCode: 404, Content: "<h1>Not found</h1>", SubDomainName: "www.example.com"}
	}

	return []crudCase{
		{
			name:      "DeleteErrorPageContext",
			operation: "deleteErrorPage",
			route:     "DELETE /domain/1/errorpages",
			body:      `{"selection": {"www.example.com": {"404": true}}}`,
			answer:    crudDeleted,
			want:      stored(),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteErrorPageContext(ctx, stored(), 1)
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteErrorPage(stored(), 1)
			},
		},
	}
}

func TestErrorPageCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, errorPageCrudCases())
}
