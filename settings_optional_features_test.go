package myrasec

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

// TestListSettingsOptionalFeatures covers the settings the API only returns when the
// matching feature is enabled: they are decoded when present and stay unset when the API
// leaves them out.
func TestListSettingsOptionalFeatures(t *testing.T) {
	psk := "!my-placeholder-123!"

	tests := []struct {
		name string
		body string
		want Settings
	}{
		{
			name: "features enabled",
			body: `{
				"authorization_caching": true,
				"cache_enabled": true,
				"csp_nonce": true,
				"csp_nonce_psk": "!my-placeholder-123!",
				"ignore_jsessionid_cookie": false,
				"keep_image_metadata": ["exif", "icc"]
			}`,
			want: Settings{
				AuthorizationCaching:   BoolPtr(true),
				CacheEnabled:           BoolPtr(true),
				CSPNonce:               BoolPtr(true),
				CSPNoncePSK:            &psk,
				IgnoreJSessionIDCookie: BoolPtr(false),
				KeepImageMetadata:      []string{"exif", "icc"},
			},
		},
		{
			name: "defaults",
			body: `{
				"authorization_caching": false,
				"cache_enabled": true,
				"csp_nonce": false,
				"csp_nonce_psk": null,
				"ignore_jsessionid_cookie": false,
				"keep_image_metadata": []
			}`,
			want: Settings{
				AuthorizationCaching:   BoolPtr(false),
				CacheEnabled:           BoolPtr(true),
				CSPNonce:               BoolPtr(false),
				IgnoreJSessionIDCookie: BoolPtr(false),
				KeepImageMetadata:      []string{},
			},
		},
		{
			name: "features not enabled",
			body: `{"cache_enabled": true}`,
			want: Settings{CacheEnabled: BoolPtr(true)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"GET /domain/1/www.example.com/settings": {Status: http.StatusOK, Body: tt.body},
			})

			got, err := api.ListSettingsContext(context.Background(), 1, "www.example.com", nil)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("Expected %+v, got %+v", tt.want, *got)
			}
		})
	}
}

// TestUpdateSettingsOptionalFeatures checks the request body of the typed update for the
// settings of the optional features, on subdomain, domain and tag level.
func TestUpdateSettingsOptionalFeatures(t *testing.T) {
	updates := []struct {
		name  string
		route string
		call  func(api *API, settings *Settings) (*Settings, error)
	}{
		{
			name:  "subdomain settings",
			route: "POST /domain/1/www.example.com/settings",
			call: func(api *API, settings *Settings) (*Settings, error) {
				return api.UpdateSettingsContext(context.Background(), settings, 1, "www.example.com")
			},
		},
		{
			name:  "domain settings",
			route: "POST /domain/1/ALL-1./settings",
			call: func(api *API, settings *Settings) (*Settings, error) {
				return api.UpdateSettingsContext(context.Background(), settings, 1, "ALL-1.")
			},
		},
		{
			name:  "tag settings",
			route: "PUT /tag/7/settings",
			call: func(api *API, settings *Settings) (*Settings, error) {
				return api.UpdateTagSettingsContext(context.Background(), settings, 7)
			},
		},
	}

	psk := "!my-placeholder-123!"
	empty := ""

	tests := []struct {
		name     string
		settings *Settings
		sent     string
	}{
		{
			name: "all set",
			settings: &Settings{
				AuthorizationCaching:   BoolPtr(true),
				CSPNonce:               BoolPtr(true),
				CSPNoncePSK:            &psk,
				IgnoreJSessionIDCookie: BoolPtr(true),
				KeepImageMetadata:      []string{"exif", "xmp"},
			},
			sent: `{"authorization_caching":true,"csp_nonce":true,"csp_nonce_psk":"!my-placeholder-123!","ignore_jsessionid_cookie":true,"keep_image_metadata":["exif","xmp"]}`,
		},
		{
			name: "switched off",
			settings: &Settings{
				AuthorizationCaching:   BoolPtr(false),
				CSPNonce:               BoolPtr(false),
				IgnoreJSessionIDCookie: BoolPtr(false),
			},
			sent: `{"authorization_caching":false,"csp_nonce":false,"ignore_jsessionid_cookie":false}`,
		},
		{
			name:     "placeholder removed",
			settings: &Settings{CSPNoncePSK: &empty},
			sent:     `{"csp_nonce_psk":""}`,
		},
		{
			// The typed update cannot send an empty list, it leaves the attribute out.
			name:     "empty metadata list is omitted",
			settings: &Settings{CacheEnabled: BoolPtr(true), KeepImageMetadata: []string{}},
			sent:     `{"cache_enabled":true}`,
		},
		{
			name:     "not set",
			settings: &Settings{CacheEnabled: BoolPtr(true)},
			sent:     `{"cache_enabled":true}`,
		},
	}

	for _, update := range updates {
		for _, tt := range tests {
			t.Run(update.name+"/"+tt.name, func(t *testing.T) {
				api, requests := newTestAPI(t, map[string]testResponse{
					update.route: {Status: http.StatusOK, Body: `{"error":false,"violationList":[],"warningList":[],"data":[` + tt.sent + `]}`},
				})

				got, err := update.call(api, tt.settings)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}
				if body := string(requests.last(t).Body); body != tt.sent {
					t.Errorf("Expected request body %s, got %s", tt.sent, body)
				}

				// The API echoes the submitted attributes, so the answer has to decode into
				// the same values that were sent.
				echoed, err := json.Marshal(got)
				if err != nil {
					t.Fatalf("Unexpected error encoding the answer: %v", err)
				}
				if string(echoed) != tt.sent {
					t.Errorf("Expected the answer to decode to %s, got %s", tt.sent, string(echoed))
				}
			})
		}
	}
}

// TestUpdateSettingsPartialOptionalFeatures covers what only the partial update can send:
// an empty metadata list, which keeps no metadata even when a parent level keeps some, and
// null, which removes a setting on this level.
func TestUpdateSettingsPartialOptionalFeatures(t *testing.T) {
	tests := []struct {
		name     string
		settings map[string]any
		sent     string
		body     string
		want     map[string]any
	}{
		{
			name:     "empty metadata list",
			settings: map[string]any{"keep_image_metadata": []string{}},
			sent:     `{"keep_image_metadata":[]}`,
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[{"keep_image_metadata":[]}]}`,
			want:     map[string]any{"keep_image_metadata": []any{}},
		},
		{
			name:     "settings removed",
			settings: map[string]any{"csp_nonce_psk": nil},
			sent:     `{"csp_nonce_psk":null}`,
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[[]]}`,
			want:     map[string]any{},
		},
	}

	for _, update := range partialSettingsUpdates {
		for _, tt := range tests {
			t.Run(update.name+"/"+tt.name, func(t *testing.T) {
				api, requests := newTestAPI(t, map[string]testResponse{
					update.route: {Status: http.StatusOK, Body: tt.body},
				})

				result, err := update.call(api, tt.settings)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}

				got, ok := result.(*map[string]any)
				if !ok {
					t.Fatalf("Expected a *map[string]any, got %T", result)
				}
				if !reflect.DeepEqual(*got, tt.want) {
					t.Errorf("Expected %v, got %v", tt.want, *got)
				}
				if body := string(requests.last(t).Body); body != tt.sent {
					t.Errorf("Expected request body %s, got %s", tt.sent, body)
				}
			})
		}
	}
}

// TestUpdateSettingsOptionalFeatureNotEnabled covers a write of a setting whose feature is
// not enabled: the API refuses it as an unknown attribute and the caller gets the violation.
func TestUpdateSettingsOptionalFeatureNotEnabled(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/www.example.com/settings": {
			Status: http.StatusOK,
			Body:   `{"error":true,"violationList":[{"propertyPath":"authorization_caching","message":"Unknown attribute"}],"warningList":[],"data":[[]]}`,
		},
	})

	_, err := api.UpdateSettingsContext(context.Background(), &Settings{AuthorizationCaching: BoolPtr(true)}, 1, "www.example.com")

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "authorization_caching" || apiErr.Violations[0].Message != "Unknown attribute" {
		t.Errorf("Expected the violation of the refused attribute, got %v", apiErr)
	}
}
