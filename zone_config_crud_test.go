package myrasec

import (
	"context"
	"net/http"
	"testing"
)

// zoneConfigCrudZone is a zone the way the API renders it for BIND.
const zoneConfigCrudZone = "$ORIGIN example.com.\n$TTL 300\nwww 300 IN A 192.0.2.10\n"

// zoneConfigCrudObject is the answer of the API with a zone as an object.
const zoneConfigCrudObject = `{"error": false, "violationList": [], "warningList": [], "data": [{"objectType": "DomainBindVO", "name": "example.com.", "records": [
	{"name": "www", "ttl": 300, "type": "A", "value": "192.0.2.10"}
]}]}`

// zoneConfigCrudCases holds the two reads of the zone of a domain. The client returns the
// body of the answer as it is. Without a target in the parameters it asks for the zone that
// points to the platform.
func zoneConfigCrudCases() []crudCase {
	zone, object := zoneConfigCrudZone, zoneConfigCrudObject

	return []crudCase{
		{
			name:      "GetZoneConfigRawContext",
			operation: "getZoneConfigRaw",
			route:     "GET /domains/1/bind-raw/myra",
			answer:    testResponse{Status: http.StatusOK, Body: zoneConfigCrudZone},
			want:      &zone,
			call: func(ctx context.Context, api *API) (any, error) {
				return api.GetZoneConfigRawContext(ctx, 1, nil)
			},
			deprecated: func(api *API) (any, error) {
				return api.GetZoneConfigRaw(1, nil)
			},
		},
		{
			name:      "GetZoneConfigJsonContext",
			operation: "getZoneConfigJson",
			route:     "GET /domains/1/bind/myra",
			answer:    testResponse{Status: http.StatusOK, Body: zoneConfigCrudObject},
			want:      &object,
			call: func(ctx context.Context, api *API) (any, error) {
				return api.GetZoneConfigJsonContext(ctx, 1, nil)
			},
			deprecated: func(api *API) (any, error) {
				return api.GetZoneConfigJson(1, nil)
			},
		},
	}
}

func TestZoneConfigCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, zoneConfigCrudCases())
}

// TestZoneConfigTarget pins that the target of the parameters reaches the route: "origin"
// asks for the zone that points to the origin servers. The query is not asserted.
func TestZoneConfigTarget(t *testing.T) {
	t.Parallel()

	for name, call := range map[string]struct {
		route string
		read  func(api *API, params map[string]string) (*string, error)
	}{
		"GetZoneConfigRawContext": {route: "GET /domains/1/bind-raw/origin", read: func(api *API, params map[string]string) (*string, error) {
			return api.GetZoneConfigRawContext(context.Background(), 1, params)
		}},
		"GetZoneConfigJsonContext": {route: "GET /domains/1/bind/origin", read: func(api *API, params map[string]string) (*string, error) {
			return api.GetZoneConfigJsonContext(context.Background(), 1, params)
		}},
		"GetZoneConfigRaw": {route: "GET /domains/1/bind-raw/origin", read: func(api *API, params map[string]string) (*string, error) {
			return api.GetZoneConfigRaw(1, params)
		}},
		"GetZoneConfigJson": {route: "GET /domains/1/bind/origin", read: func(api *API, params map[string]string) (*string, error) {
			return api.GetZoneConfigJson(1, params)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, requests := newTestAPI(t, map[string]testResponse{call.route: {Status: http.StatusOK, Body: zoneConfigCrudZone}})

			zone, err := call.read(api, map[string]string{"ipTarget": "origin"})
			if err != nil {
				t.Fatalf("Expected not to get an error but got %v", err)
			}
			if zone == nil || *zone != zoneConfigCrudZone {
				t.Errorf("Expected the zone of the answer, got %v", zone)
			}
			if sent := requests.last(t); sent.Method+" "+sent.Path != call.route {
				t.Errorf("Expected the request %s, got %s %s", call.route, sent.Method, sent.Path)
			}
		})
	}
}
