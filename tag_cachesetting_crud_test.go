package myrasec

import (
	"context"
	"testing"
)

// tagCacheSettingCrudAnswer is the cache setting 5 of a tag the way the API answers a write
// that left the passed modified date.
func tagCacheSettingCrudAnswer(modified string) string {
	return `{"id": 5, "created": "` + crudCreated + `", "modified": "` + modified + `", "path": "/assets", "type": "prefix", "ttl": 300, "notFoundTtl": 60,
		"enforce": true, "sort": 2, "enabled": true, "comment": "static files"}`
}

// tagCacheSettingCrudSetting returns the setting of tagCacheSettingCrudAnswer. Without an
// ID it is the setting before its create.
func tagCacheSettingCrudSetting(id int, modified string) *CacheSetting {
	enabled := true
	setting := &CacheSetting{Type: "prefix", Path: "/assets", TTL: 300, NotFoundTTL: 60, Sort: 2, Enabled: &enabled, Enforce: true, Comment: "static files"}
	if id > 0 {
		setting.ID = id
		setting.Created = crudDate(crudCreated)
		setting.Modified = crudDate(modified)
	}

	return setting
}

// tagCacheSettingCrudCases holds the create, the update and the delete of a cache setting
// of a tag. An update finds the setting by the ID of the body, compares its modified date
// and answers with a new one.
func tagCacheSettingCrudCases() []crudCase {
	written := `"path": "/assets", "type": "prefix", "ttl": 300, "notFoundTtl": 60, "enforce": true, "sort": 2, "enabled": true, "comment": "static files"`

	return []crudCase{
		{
			name:      "CreateTagCacheSettingContext",
			operation: "createTagCacheSetting",
			route:     "POST /tag/21/cache-settings",
			body:      `{` + written + `}`,
			answer:    crudCreatedAnswer(tagCacheSettingCrudAnswer(crudCreated)),
			want:      tagCacheSettingCrudSetting(5, crudCreated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateTagCacheSettingContext(ctx, tagCacheSettingCrudSetting(0, ""), 21)
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateTagCacheSetting(tagCacheSettingCrudSetting(0, ""), 21)
			},
			decodes: true, checked: true,
		},
		{
			name:      "UpdateTagCacheSettingContext",
			operation: "updateTagCacheSetting",
			route:     "PUT /tag/21/cache-settings/5",
			body:      `{"id": 5, "modified": "` + crudModified + `", ` + written + `}`,
			answer:    crudAnswer(tagCacheSettingCrudAnswer(crudUpdated)),
			want:      tagCacheSettingCrudSetting(5, crudUpdated),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.UpdateTagCacheSettingContext(ctx, tagCacheSettingCrudSetting(5, crudModified), 21)
			},
			deprecated: func(api *API) (any, error) {
				return api.UpdateTagCacheSetting(tagCacheSettingCrudSetting(5, crudModified), 21)
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteTagCacheSettingContext",
			operation: "deleteTagCacheSetting",
			route:     "DELETE /tag/21/cache-settings/5",
			answer:    crudDeleted,
			want:      tagCacheSettingCrudSetting(5, crudModified),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteTagCacheSettingContext(ctx, tagCacheSettingCrudSetting(5, crudModified), 21)
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteTagCacheSetting(tagCacheSettingCrudSetting(5, crudModified), 21)
			},
		},
	}
}

func TestTagCacheSettingCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, tagCacheSettingCrudCases())
}
