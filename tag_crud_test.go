package myrasec

import (
	"context"
	"testing"
)

// tagCrudAnswer is the tag 21 the way the API answers a write.
const tagCrudAnswer = `{"id": 21, "created": "` + crudCreated + `", "modified": "` + crudModified + `", "name": "Shop cache", "type": "CACHE", "global": true,
	"comment": "static files of the shop", "sort": 4, "assignments": [
		{"id": 51, "created": "` + crudCreated + `", "modified": "` + crudCreated + `", "type": "SUBDOMAIN", "title": "www.example.com", "subDomainName": "www.example.com"}
	]}`

// tagCrudTag returns the tag of tagCrudAnswer. Without an ID it is the tag before its
// create.
func tagCrudTag(id int) *Tag {
	tag := &Tag{
		Name:        "Shop cache",
		Type:        "CACHE",
		Assignments: []TagAssignment{{Type: "SUBDOMAIN", Title: "www.example.com", SubDomainName: "www.example.com"}},
		Sort:        4,
		Global:      true,
		Comment:     "static files of the shop",
	}
	if id > 0 {
		tag.ID = id
		tag.Created = crudDate(crudCreated)
		tag.Modified = crudDate(crudModified)
		tag.Assignments[0].ID = 51
		tag.Assignments[0].Created = crudDate(crudCreated)
		tag.Assignments[0].Modified = crudDate(crudCreated)
	}

	return tag
}

// tagCrudCases holds the create, the delete and the clone of a tag. The clone names the
// tag to copy in the route. From the body the API takes the name, the sort value and the
// comment of the copy and the assignments to add to it. A copy that is marked as global
// moves to another organization, which the API allows a few users only, so a clone must
// not mark the copy unless its caller did.
func tagCrudCases() []crudCase {
	clone := func() *Tag {
		return &Tag{
			ID:          20,
			Name:        "Blog cache",
			Sort:        6,
			Comment:     "static files of the blog",
			Assignments: []TagAssignment{{Type: "SUBDOMAIN", Title: "blog.example.com", SubDomainName: "blog.example.com"}},
		}
	}

	return []crudCase{
		{
			name:      "CreateTagContext",
			operation: "createTag",
			route:     "POST /tags",
			body: `{"name": "Shop cache", "type": "CACHE", "global": true, "comment": "static files of the shop", "sort": 4,
				"assignments": [{"type": "SUBDOMAIN", "subDomainName": "www.example.com"}]}`,
			answer: crudCreatedAnswer(tagCrudAnswer),
			want:   tagCrudTag(21),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateTagContext(ctx, tagCrudTag(0))
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateTag(tagCrudTag(0))
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteTagContext",
			operation: "deleteTag",
			route:     "DELETE /tags/21",
			answer:    crudDeleted,
			want:      tagCrudTag(21),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteTagContext(ctx, tagCrudTag(21))
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteTag(tagCrudTag(21))
			},
		},
		{
			name:      "CloneTagContext",
			operation: "cloneTag",
			route:     "POST /tags/20",
			body: `{"name": "Blog cache", "sort": 6, "comment": "static files of the blog",
				"assignments": [{"type": "SUBDOMAIN", "subDomainName": "blog.example.com"}]}`,
			unset: []string{"global"},
			answer: crudCreatedAnswer(`{"id": 22, "created": "` + crudUpdated + `", "modified": "` + crudUpdated + `", "name": "Blog cache", "type": "CACHE",
				"global": false, "comment": "static files of the blog", "sort": 6, "assignments": [
					{"id": 52, "created": "` + crudUpdated + `", "modified": "` + crudUpdated + `", "type": "SUBDOMAIN", "title": "blog.example.com", "subDomainName": "blog.example.com"}
				]}`),
			want: &Tag{
				ID: 22, Created: crudDate(crudUpdated), Modified: crudDate(crudUpdated), Name: "Blog cache", Type: "CACHE", Sort: 6, Comment: "static files of the blog",
				Assignments: []TagAssignment{{
					ID: 52, Created: crudDate(crudUpdated), Modified: crudDate(crudUpdated), Type: "SUBDOMAIN", Title: "blog.example.com", SubDomainName: "blog.example.com",
				}},
			},
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CloneTagContext(ctx, clone())
			},
			deprecated: func(api *API) (any, error) {
				return api.CloneTag(clone())
			},
			decodes: true, checked: true,
		},
	}
}

func TestTagCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, tagCrudCases())
}
