package myrasec

import (
	"context"
	"net/http"
	"net/url"
	"testing"
)

// tagInformationCrudAnswer is the information 8 of a tag the way the API lists it and
// answers a write that left the passed modified date.
func tagInformationCrudAnswer(modified string) string {
	return `{"id": 8, "created": "` + crudCreated + `", "modified": "` + modified + `", "key": "contact", "value": "operations@example.com", "comment": "on call"}`
}

// tagInformationCrudInformation returns the information of tagInformationCrudAnswer.
// Without an ID it is the information before its create.
func tagInformationCrudInformation(id int, modified string) *TagInformation {
	information := &TagInformation{Key: "contact", Value: "operations@example.com", Comment: "on call"}
	if id > 0 {
		information.ID = id
		information.Created = crudDate(crudCreated)
		information.Modified = crudDate(modified)
	}

	return information
}

// tagInformationCrudCases holds the list of the information of a subdomain and the create,
// the update and the delete of an information of a tag. An update finds the information by
// the ID of the body, compares its modified date and answers with a new one.
func tagInformationCrudCases() []crudCase {
	written := `"key": "contact", "value": "operations@example.com", "comment": "on call"`

	return []crudCase{
		{
			name:      "ListTagInformationBySubDomainNameContext",
			operation: "listTagInformationBySubDomainName",
			route:     "GET /tags/www.example.com/information",
			query:     url.Values{"page": {"2"}, "pageSize": {"50"}},
			answer: testResponse{Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 2, "count": 52, "pageSize": 50, "data": [
				` + tagInformationCrudAnswer(crudModified) + `,
				{"id": 9, "created": "2026-10-03T08:00:00+0200", "modified": "2026-10-03T08:00:00+0200", "key": "owner", "value": "shop team"}
			]}`},
			want: []TagInformation{
				*tagInformationCrudInformation(8, crudModified),
				{ID: 9, Created: crudDate("2026-10-03T08:00:00+0200"), Modified: crudDate("2026-10-03T08:00:00+0200"), Key: "owner", Value: "shop team"},
			},
			call: func(ctx context.Context, api *API) (any, error) {
				return api.ListTagInformationBySubDomainNameContext(ctx, "www.example.com", map[string]string{"page": "2", "pageSize": "50"})
			},
			deprecated: func(api *API) (any, error) {
				return api.ListTagInformationBySubDomainName("www.example.com", map[string]string{"page": "2", "pageSize": "50"})
			},
			decodes: true, checked: true, emptyData: true,
		},
		{
			name:      "CreateTagInformationContext",
			operation: "createTagInformation",
			route:     "POST /tags/21/information",
			body:      `{` + written + `}`,
			answer:    crudCreatedAnswer(tagInformationCrudAnswer(crudCreated)),
			want:      tagInformationCrudInformation(8, crudCreated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateTagInformationContext(ctx, tagInformationCrudInformation(0, ""), 21)
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateTagInformation(tagInformationCrudInformation(0, ""), 21)
			},
			decodes: true, checked: true,
		},
		{
			name:      "UpdateTagInformationContext",
			operation: "updateTagInformation",
			route:     "PUT /tags/21/information/8",
			body:      `{"id": 8, "modified": "` + crudModified + `", ` + written + `}`,
			answer:    crudAnswer(tagInformationCrudAnswer(crudUpdated)),
			want:      tagInformationCrudInformation(8, crudUpdated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateTagInformationContext(ctx, tagInformationCrudInformation(8, crudModified), 21)
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateTagInformation(tagInformationCrudInformation(8, crudModified), 21)
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteTagInformationContext",
			operation: "deleteTagInformation",
			route:     "DELETE /tags/21/information/8",
			answer:    crudDeleted,
			want:      tagInformationCrudInformation(8, crudModified),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteTagInformationContext(ctx, tagInformationCrudInformation(8, crudModified), 21)
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteTagInformation(tagInformationCrudInformation(8, crudModified), 21)
			},
		},
	}
}

func TestTagInformationCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, tagInformationCrudCases())
}
