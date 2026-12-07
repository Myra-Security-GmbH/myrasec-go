package myrasec

import (
	"context"
	"testing"
)

// cacheSettingCrudCases holds the delete of a cache setting of a subdomain.
func cacheSettingCrudCases() []crudCase {
	stored := func() *CacheSetting {
		return &CacheSetting{ID: 5, Modified: crudDate(crudModified), Type: "prefix", Path: "/assets", TTL: 300, NotFoundTTL: 60}
	}

	return []crudCase{
		{
			name:      "DeleteCacheSettingContext",
			operation: "deleteCacheSetting",
			route:     "DELETE /domain/1/www.example.com/cache-settings/5",
			answer:    crudDeleted,
			want:      stored(),
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteCacheSettingContext(ctx, stored(), 1, "www.example.com")
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteCacheSetting(stored(), 1, "www.example.com")
			},
		},
	}
}

func TestCacheSettingCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, cacheSettingCrudCases())
}
