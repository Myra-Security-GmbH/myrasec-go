package myrasec

import (
	"context"
	"testing"
)

// redirectCrudAnswer is the redirect 7 of www.example.com the way the API answers a write
// that left the passed modified date. An answer does not tell whether the redirect was
// written in expert mode.
func redirectCrudAnswer(modified string) string {
	return `{"id": 7, "created": "` + crudCreated + `", "modified": "` + modified + `", "destination": "/new", "source": "/old", "type": "permanent",
		"subDomainName": "www.example.com", "comment": "moved", "sort": 3, "enabled": true, "matchingType": "prefix"}`
}

// redirectCrudRedirect returns the redirect of redirectCrudAnswer with the passed expert
// mode.
func redirectCrudRedirect(modified string, expertMode bool) *Redirect {
	return &Redirect{
		ID:            7,
		Created:       crudDate(crudCreated),
		Modified:      crudDate(modified),
		Type:          "permanent",
		SubDomainName: "www.example.com",
		Source:        "/old",
		Destination:   "/new",
		MatchingType:  "prefix",
		Comment:       "moved",
		Sort:          3,
		Enabled:       true,
		ExpertMode:    expertMode,
	}
}

// redirectCrudCases holds the update and the delete of a redirect. The API takes the
// subdomain from the route. An update finds the redirect by the ID of the body, compares
// its modified date and answers with a new one.
func redirectCrudCases() []crudCase {
	return []crudCase{
		{
			name:      "UpdateRedirectContext",
			operation: "updateRedirect",
			route:     "PUT /domain/1/redirects/www.example.com/7",
			body: `{"id": 7, "modified": "` + crudModified + `", "type": "permanent", "source": "/old", "destination": "/new", "matchingType": "prefix",
				"comment": "moved", "sort": 3, "enabled": true, "expertMode": true}`,
			answer: crudAnswer(redirectCrudAnswer(crudUpdated)),
			want:   redirectCrudRedirect(crudUpdated, false),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateRedirectContext(ctx, redirectCrudRedirect(crudModified, true), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateRedirect(redirectCrudRedirect(crudModified, true), 1, "www.example.com")
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteRedirectContext",
			operation: "deleteRedirect",
			route:     "DELETE /domain/1/redirects/www.example.com/7",
			answer:    crudDeleted,
			want:      redirectCrudRedirect(crudModified, false),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteRedirectContext(ctx, redirectCrudRedirect(crudModified, false), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteRedirect(redirectCrudRedirect(crudModified, false), 1, "www.example.com")
			},
		},
	}
}

func TestRedirectCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, redirectCrudCases())
}
