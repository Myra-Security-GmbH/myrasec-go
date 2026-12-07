package myrasec

import (
	"context"
	"net/http"
	"testing"
)

// tagSettingsCrudCases holds the read of the settings of a tag as a map. The API answers
// with the settings of the tag and with the default of every setting. The client returns
// the answer as it is.
func tagSettingsCrudCases() []crudCase {
	return []crudCase{
		{
			name:      "ListTagSettingsMapContext",
			operation: "listTagSettingsMap",
			route:     "GET /tag/21/settings",
			answer: testResponse{Status: http.StatusOK, Body: `{
				"settings": {"access_log": true, "client_max_body_size": 10, "limit_tls_version": ["TLSv1.2", "TLSv1.3"]},
				"default_values": {"access_log": false, "cdn": false, "client_max_body_size": 1, "limit_tls_version": []}
			}`},
			want: &map[string]any{
				"settings":       map[string]any{"access_log": true, "client_max_body_size": float64(10), "limit_tls_version": []any{"TLSv1.2", "TLSv1.3"}},
				"default_values": map[string]any{"access_log": false, "cdn": false, "client_max_body_size": float64(1), "limit_tls_version": []any{}},
			},
			call: func(ctx context.Context, api *API) (any, error) {
				return api.ListTagSettingsMapContext(ctx, 21)
			},
			deprecated: func(api *API) (any, error) {
				return api.ListTagSettingsMap(21)
			},
			decodes: true, emptyData: true,
		},
	}
}

func TestTagSettingsCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, tagSettingsCrudCases())
}
