package myrasec

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

type testCSPNoncePSK string

type testUppercasingCSPNoncePSK string

func (p testUppercasingCSPNoncePSK) MarshalJSON() ([]byte, error) {
	return json.Marshal(strings.ToUpper(string(p)))
}

type testFailingCSPNoncePSK string

func (p testFailingCSPNoncePSK) MarshalJSON() ([]byte, error) {
	return nil, fmt.Errorf("cannot encode %s", string(p))
}

type testChangingCSPNoncePSK struct {
	calls *int
}

func (p testChangingCSPNoncePSK) MarshalJSON() ([]byte, error) {
	*p.calls++
	if *p.calls == 1 {
		return json.Marshal("!first-encoding-01!")
	}
	return json.Marshal("!Second-Encoding!")
}

type testLowercasingCSPNoncePSK string

func (p testLowercasingCSPNoncePSK) MarshalText() ([]byte, error) {
	return []byte(strings.ToLower(string(p))), nil
}

type cspNoncePSKVector struct {
	Value  string `json:"value"`
	Reason string `json:"reason"`
}

type cspNoncePSKVectors struct {
	Contract string              `json:"contract"`
	Version  int                 `json:"version"`
	Pattern  string              `json:"pattern"`
	Valid    []cspNoncePSKVector `json:"valid"`
	Invalid  []cspNoncePSKVector `json:"invalid"`
}

func loadCSPNoncePSKVectors(t *testing.T) cspNoncePSKVectors {
	t.Helper()

	data, err := os.ReadFile("testdata/csp-nonce-psk-vectors.json")
	if err != nil {
		t.Fatalf("Unexpected error reading the vectors file: %v", err)
	}

	var vectors cspNoncePSKVectors
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatalf("Unexpected error decoding the vectors file: %v", err)
	}
	if len(vectors.Valid) == 0 || len(vectors.Invalid) == 0 {
		t.Fatal("Expected valid and invalid vectors")
	}

	return vectors
}

func TestCSPNoncePSKVectorsMatchTheContract(t *testing.T) {
	vectors := loadCSPNoncePSKVectors(t)

	if vectors.Contract != "csp-nonce-psk" || vectors.Version != 1 {
		t.Fatalf("Expected contract csp-nonce-psk version 1, got %s version %d", vectors.Contract, vectors.Version)
	}
	if vectors.Pattern != CSPNoncePSKPattern {
		t.Errorf("Expected the vectors pattern %q to equal CSPNoncePSKPattern %q", vectors.Pattern, CSPNoncePSKPattern)
	}
}

func TestValidateCSPNoncePSK(t *testing.T) {
	vectors := loadCSPNoncePSKVectors(t)

	for _, v := range vectors.Valid {
		t.Run("valid/"+v.Reason, func(t *testing.T) {
			if err := ValidateCSPNoncePSK(v.Value); err != nil {
				t.Errorf("Expected %q to be accepted, got %v", v.Value, err)
			}
		})
	}

	for _, v := range vectors.Invalid {
		t.Run("invalid/"+v.Reason, func(t *testing.T) {
			err := ValidateCSPNoncePSK(v.Value)
			if !errors.Is(err, ErrInvalidCSPNoncePSK) {
				t.Fatalf("Expected %q to be refused with ErrInvalidCSPNoncePSK, got %v", v.Value, err)
			}
			if v.Value != "" && strings.Contains(err.Error(), v.Value) {
				t.Errorf("Expected the error not to contain the PSK, got %q", err.Error())
			}
		})
	}
}

func TestUpdateSettingsCSPNonce(t *testing.T) {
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

	tests := []struct {
		name     string
		settings *Settings
		sent     string
		echoed   string
		wantOn   *bool
		wantPSK  *string
	}{
		{
			name:     "enabled with a PSK",
			settings: &Settings{CSPNonce: BoolPtr(true), CSPNoncePSK: StringPtr("!my-placeholder-123!")},
			sent:     `{"csp_nonce":true,"csp_nonce_psk":"!my-placeholder-123!"}`,
			echoed:   `[{"csp_nonce":true,"csp_nonce_psk":"!my-placeholder-123!"}]`,
			wantOn:   BoolPtr(true),
			wantPSK:  StringPtr("!my-placeholder-123!"),
		},
		{
			name:     "PSK rotated",
			settings: &Settings{CSPNoncePSK: StringPtr("!rotation-example-02!")},
			sent:     `{"csp_nonce_psk":"!rotation-example-02!"}`,
			echoed:   `[{"csp_nonce_psk":"!rotation-example-02!"}]`,
			wantPSK:  StringPtr("!rotation-example-02!"),
		},
		{
			name:     "disabled",
			settings: &Settings{CSPNonce: BoolPtr(false)},
			sent:     `{"csp_nonce":false}`,
			echoed:   `[{"csp_nonce":false}]`,
			wantOn:   BoolPtr(false),
		},
		{
			name:     "PSK removed with an empty string",
			settings: &Settings{CSPNoncePSK: StringPtr("")},
			sent:     `{"csp_nonce_psk":""}`,
			echoed:   `[{"csp_nonce_psk":""}]`,
			wantPSK:  StringPtr(""),
		},
		{
			name:     "not set",
			settings: &Settings{WAFEnable: BoolPtr(true)},
			sent:     `{"waf_enable":true}`,
			echoed:   `[{"waf_enable":true}]`,
		},
	}

	for _, update := range updates {
		for _, tt := range tests {
			t.Run(update.name+"/"+tt.name, func(t *testing.T) {
				api, requests := newTestAPI(t, map[string]testResponse{
					update.route: {Status: http.StatusOK, Body: `{"error":false,"violationList":[],"warningList":[],"data":` + tt.echoed + `}`},
				})

				got, err := update.call(api, tt.settings)
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}
				if !reflect.DeepEqual(got.CSPNonce, tt.wantOn) {
					t.Errorf("Expected CSPNonce [%s], got [%s]", boolPtrStr(tt.wantOn), boolPtrStr(got.CSPNonce))
				}
				if !reflect.DeepEqual(got.CSPNoncePSK, tt.wantPSK) {
					t.Errorf("Expected CSPNoncePSK %s, got %s", stringPtrStr(tt.wantPSK), stringPtrStr(got.CSPNoncePSK))
				}
				if body := string(requests.last(t).Body); body != tt.sent {
					t.Errorf("Expected request body %s, got %s", tt.sent, body)
				}
			})
		}

		t.Run(update.name+"/invalid PSK uppercase and too short", func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{})

			_, err := update.call(api, &Settings{CSPNonce: BoolPtr(true), CSPNoncePSK: StringPtr("!SECRET!")})
			if !errors.Is(err, ErrInvalidCSPNoncePSK) {
				t.Fatalf("Expected ErrInvalidCSPNoncePSK, got %v", err)
			}
			if n := len(requests.all()); n != 0 {
				t.Errorf("Expected no request, got %d", n)
			}
		})
	}
}

func TestUpdateSettingsPartialCSPNonce(t *testing.T) {
	tests := []struct {
		name     string
		settings map[string]any
		sent     map[string]any
		body     string
		want     map[string]any
	}{
		{
			name:     "enabled with a PSK",
			settings: map[string]any{"csp_nonce": true, "csp_nonce_psk": "!my-placeholder-123!"},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[{"csp_nonce":true,"csp_nonce_psk":"!my-placeholder-123!"}]}`,
			want:     map[string]any{"csp_nonce": true, "csp_nonce_psk": "!my-placeholder-123!"},
		},
		{
			name:     "PSK rotated as a *string",
			settings: map[string]any{"csp_nonce_psk": StringPtr("!rotation-example-02!")},
			sent:     map[string]any{"csp_nonce_psk": "!rotation-example-02!"},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[{"csp_nonce_psk":"!rotation-example-02!"}]}`,
			want:     map[string]any{"csp_nonce_psk": "!rotation-example-02!"},
		},
		{
			name:     "disabled",
			settings: map[string]any{"csp_nonce": false},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[{"csp_nonce":false}]}`,
			want:     map[string]any{"csp_nonce": false},
		},
		{
			name:     "back to inherit",
			settings: map[string]any{"csp_nonce": nil, "csp_nonce_psk": nil},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[[]]}`,
			want:     map[string]any{},
		},
		{
			name:     "PSK removed with an empty string",
			settings: map[string]any{"csp_nonce_psk": ""},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[{"csp_nonce_psk":""}]}`,
			want:     map[string]any{"csp_nonce_psk": ""},
		},
		{
			name:     "PSK as a named string type",
			settings: map[string]any{"csp_nonce_psk": testCSPNoncePSK("!named-type-psk-01!")},
			sent:     map[string]any{"csp_nonce_psk": "!named-type-psk-01!"},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[{"csp_nonce_psk":"!named-type-psk-01!"}]}`,
			want:     map[string]any{"csp_nonce_psk": "!named-type-psk-01!"},
		},
		{
			name:     "PSK removed with a nil *string",
			settings: map[string]any{"csp_nonce_psk": (*string)(nil)},
			sent:     map[string]any{"csp_nonce_psk": nil},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[[]]}`,
			want:     map[string]any{},
		},
		{
			name:     "PSK as a **string",
			settings: map[string]any{"csp_nonce_psk": new(StringPtr("!double-pointer-01!"))},
			sent:     map[string]any{"csp_nonce_psk": "!double-pointer-01!"},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[{"csp_nonce_psk":"!double-pointer-01!"}]}`,
			want:     map[string]any{"csp_nonce_psk": "!double-pointer-01!"},
		},
		{
			name:     "PSK as a json.RawMessage",
			settings: map[string]any{"csp_nonce_psk": json.RawMessage(`"!raw-message-psk-01!"`)},
			sent:     map[string]any{"csp_nonce_psk": "!raw-message-psk-01!"},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[{"csp_nonce_psk":"!raw-message-psk-01!"}]}`,
			want:     map[string]any{"csp_nonce_psk": "!raw-message-psk-01!"},
		},
		{
			name:     "PSK back to inherit as a json.RawMessage null",
			settings: map[string]any{"csp_nonce_psk": json.RawMessage(`null`)},
			sent:     map[string]any{"csp_nonce_psk": nil},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[[]]}`,
			want:     map[string]any{},
		},
		{
			name:     "PSK removed as a json.RawMessage empty string",
			settings: map[string]any{"csp_nonce_psk": json.RawMessage(`""`)},
			sent:     map[string]any{"csp_nonce_psk": ""},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[{"csp_nonce_psk":""}]}`,
			want:     map[string]any{"csp_nonce_psk": ""},
		},
		{
			name:     "PSK back to inherit as a nil slice",
			settings: map[string]any{"csp_nonce_psk": []string(nil)},
			sent:     map[string]any{"csp_nonce_psk": nil},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[[]]}`,
			want:     map[string]any{},
		},
		{
			name:     "PSK back to inherit as a nil map",
			settings: map[string]any{"csp_nonce_psk": map[string]string(nil)},
			sent:     map[string]any{"csp_nonce_psk": nil},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[[]]}`,
			want:     map[string]any{},
		},
		{
			name:     "PSK whose MarshalText sends a valid value",
			settings: map[string]any{"csp_nonce_psk": testLowercasingCSPNoncePSK("!Text-Marshaller-01!")},
			sent:     map[string]any{"csp_nonce_psk": "!text-marshaller-01!"},
			body:     `{"error":false,"violationList":[],"warningList":[],"data":[{"csp_nonce_psk":"!text-marshaller-01!"}]}`,
			want:     map[string]any{"csp_nonce_psk": "!text-marshaller-01!"},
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

				want := tt.sent
				if want == nil {
					want = tt.settings
				}
				var sent map[string]any
				if err := json.Unmarshal(requests.last(t).Body, &sent); err != nil {
					t.Fatalf("Unexpected request body: %v", err)
				}
				if !reflect.DeepEqual(sent, want) {
					t.Errorf("Expected request body %v, got %v", want, sent)
				}
			})
		}

		named := testCSPNoncePSK("!Named-Type!")
		invalid := []struct {
			name string
			psk  any
		}{
			{name: "uppercase and too short string", psk: "!SECRET!"},
			{name: "*string with a leading space", psk: StringPtr(" !my-psk-1234!")},
			{name: "named string type with uppercase", psk: named},
			{name: "pointer to a named string type with uppercase", psk: &named},
			{name: "json.RawMessage with uppercase", psk: json.RawMessage(`"!RAW-MESSAGE-01!"`)},
			{name: "MarshalJSON that sends an invalid value", psk: testUppercasingCSPNoncePSK("!json-marshaller-01!")},
			{name: "[]byte sent as base64", psk: []byte("!my-placeholder-123!")},
			{name: "time.Time sent as a timestamp", psk: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)},
		}
		for _, tt := range invalid {
			t.Run(update.name+"/invalid PSK "+tt.name, func(t *testing.T) {
				api, requests := newTestAPI(t, map[string]testResponse{})

				_, err := update.call(api, map[string]any{"csp_nonce": true, "csp_nonce_psk": tt.psk})
				if !errors.Is(err, ErrInvalidCSPNoncePSK) {
					t.Fatalf("Expected ErrInvalidCSPNoncePSK, got %v", err)
				}
				if n := len(requests.all()); n != 0 {
					t.Errorf("Expected no request, got %d", n)
				}
			})
		}

		wrongTypes := []struct {
			name string
			psk  any
		}{
			{name: "number", psk: float64(12345678)},
			{name: "bool", psk: true},
			{name: "list", psk: []string{"!my-placeholder-123!"}},
			{name: "marshaller error with the value", psk: testFailingCSPNoncePSK("!my-placeholder-123!")},
			{name: "json.Number holding the value", psk: json.Number("!my-placeholder-123!")},
			{name: "json.RawMessage with an unterminated string", psk: json.RawMessage(`"!my-placeholder-123!`)},
		}
		for _, tt := range wrongTypes {
			t.Run(update.name+"/wrong PSK type "+tt.name, func(t *testing.T) {
				api, requests := newTestAPI(t, map[string]testResponse{})

				_, err := update.call(api, map[string]any{"csp_nonce": true, "csp_nonce_psk": tt.psk})
				if !errors.Is(err, ErrInvalidCSPNoncePSKType) {
					t.Fatalf("Expected ErrInvalidCSPNoncePSKType, got %v", err)
				}
				if errors.Is(err, ErrInvalidCSPNoncePSK) {
					t.Errorf("Expected a type error without the grammar error, got %v", err)
				}
				if typeName := fmt.Sprintf("%T", tt.psk); !strings.Contains(err.Error(), typeName) {
					t.Errorf("Expected the error to name the type %s, got %v", typeName, err)
				}
				if strings.Contains(err.Error(), "my-placeholder-123") {
					t.Errorf("Expected the error not to contain the value, got %v", err)
				}
				if n := len(requests.all()); n != 0 {
					t.Errorf("Expected no request, got %d", n)
				}
			})
		}
	}
}

func TestValidateCSPNoncePSKOfNilSettings(t *testing.T) {
	var settings *Settings
	if err := settings.validateCSPNoncePSK(); err != nil {
		t.Errorf("Expected no error for nil settings, got %v", err)
	}
}

func TestListSettingsCSPNonceEffectiveOffAndNotSet(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/www.example.com/settings": {Status: http.StatusOK, Body: `{"csp_nonce":false,"waf_enable":true}`},
		"GET /domain/1/ALL-1./settings":          {Status: http.StatusOK, Body: `{"waf_enable":true}`},
	})

	subdomain, err := api.ListSettingsContext(context.Background(), 1, "www.example.com", nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if subdomain.CSPNonce == nil || *subdomain.CSPNonce {
		t.Errorf("Expected CSPNonce [false], got [%s]", boolPtrStr(subdomain.CSPNonce))
	}
	if subdomain.CSPNoncePSK != nil {
		t.Errorf("Expected CSPNoncePSK nil, got %q", *subdomain.CSPNoncePSK)
	}

	domain, err := api.ListSettingsContext(context.Background(), 1, "ALL-1.", nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if domain.CSPNonce != nil {
		t.Errorf("Expected CSPNonce nil, got [%s]", boolPtrStr(domain.CSPNonce))
	}
}

func TestListSettingsFullCSPNonceConfiguredAndInherited(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/www.example.com/settings": {Status: http.StatusOK, Body: `{
			"error": false,
			"violationList": [],
			"targetObject": [{}, {}, {"csp_nonce": true, "csp_nonce_psk": "!domain-placeholder-1!"}, {}, {"csp_nonce": false}],
			"domain": {"csp_nonce": false},
			"parent": {"csp_nonce": true, "csp_nonce_psk": "!domain-placeholder-1!"}
		}`},
	})

	result, err := api.ListSettingsFullContext(context.Background(), 1, "www.example.com", nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	full, ok := result.(*map[string]any)
	if !ok {
		t.Fatalf("Expected a *map[string]any, got %T", result)
	}

	configured, _ := (*full)["domain"].(map[string]any)
	if !reflect.DeepEqual(configured, map[string]any{"csp_nonce": false}) {
		t.Errorf("Expected the configured layer to hold only csp_nonce false, got %v", configured)
	}
	inherited, _ := (*full)["parent"].(map[string]any)
	if !reflect.DeepEqual(inherited, map[string]any{"csp_nonce": true, "csp_nonce_psk": "!domain-placeholder-1!"}) {
		t.Errorf("Expected the inherited values, got %v", inherited)
	}
}

func TestUpdateSettingsPartialCSPNonceSendsTheCheckedEncoding(t *testing.T) {
	for _, update := range partialSettingsUpdates {
		t.Run(update.name, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				update.route: {Status: http.StatusOK, Body: `{"error":false,"violationList":[],"warningList":[],"data":[{"csp_nonce_psk":"!first-encoding-01!"}]}`},
			})

			calls := 0
			_, err := update.call(api, map[string]any{"csp_nonce_psk": testChangingCSPNoncePSK{calls: &calls}})
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if calls != 1 {
				t.Errorf("Expected the PSK to be encoded once, got %d", calls)
			}
			if body := string(requests.last(t).Body); body != `{"csp_nonce_psk":"!first-encoding-01!"}` {
				t.Errorf("Expected the checked encoding to be sent, got %s", body)
			}
		})
	}
}
