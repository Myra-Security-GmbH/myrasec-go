package myrasec

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

// The answers below follow the API: a zone with a TSIG key carries the key name and the
// algorithm, never the secret.
const (
	replicationZoneJSON = `{"id": 7, "created": "2026-01-10T09:00:00+0100", "modified": "2026-03-04T08:15:00+0100", "label": "example.com", "zoneName": "example.com", "replicationMethod": "AXFR", "masters": ["192.0.2.1", "2001:db8::1"], "tsigKeyName": "transfer-key", "tsigKeyAlgorithm": "hmac-sha256"}`

	replicationZoneWithoutTSIGJSON = `{"id": 9, "created": "2026-02-01T12:30:00+0100", "modified": "2026-02-01T12:30:00+0100", "label": "example.org", "zoneName": "example.org", "replicationMethod": "IXFR", "masters": ["198.51.100.7"]}`
)

func replicationZoneAnswer(zones string) string {
	return `{"error": false, "violationList": [], "warningList": [], "data": [` + zones + `]}`
}

// TestGetReplicationDNSZone checks the route and the decoding of a single zone.
func TestGetReplicationDNSZone(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /replication-dns/zones/7": {Status: http.StatusOK, Body: replicationZoneAnswer(replicationZoneJSON)},
	})

	zone, err := api.GetReplicationDNSZoneContext(context.Background(), 7)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if request := requests.last(t); len(request.Body) != 0 || len(request.Query) != 0 {
		t.Errorf("Expected a request without body and parameters, got body %q and parameters %v", request.Body, request.Query)
	}

	if zone.ID != 7 || zone.Label != "example.com" || zone.ZoneName != "example.com" || zone.ReplicationMethod != ReplicationMethodAXFR {
		t.Errorf("Unexpected zone: %+v", zone)
	}
	if zone.Created == nil || zone.Modified == nil {
		t.Errorf("Expected the timestamps of the zone, got %+v", zone)
	}
	if want := []string{"192.0.2.1", "2001:db8::1"}; !reflect.DeepEqual(zone.Masters, want) {
		t.Errorf("Expected the masters %v, got %v", want, zone.Masters)
	}
	if zone.TSIGKeyName != "transfer-key" || zone.TSIGKeyAlgorithm != TSIGKeyAlgorithmHMACSHA256 || zone.TSIGKey != "" {
		t.Errorf("Expected the TSIG key name and algorithm without the secret, got %+v", zone)
	}
	if zone.OverrideSOARefresh != nil {
		t.Errorf("Expected no SOA refresh override, got %d", *zone.OverrideSOARefresh)
	}
}

// TestGetReplicationDNSZoneNotFound covers an unknown zone: the 404 reaches the caller as
// an APIError.
func TestGetReplicationDNSZoneNotFound(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /replication-dns/zones/7": {Status: http.StatusNotFound, Body: `{"error": true, "violationList": [], "warningList": [], "data": []}`},
	})

	zone, err := api.GetReplicationDNSZoneContext(context.Background(), 7)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, apiErr.StatusCode)
	}
	if request := requests.last(t); request.Method != http.MethodGet || request.Path != "/replication-dns/zones/7" {
		t.Errorf("Expected GET /replication-dns/zones/7, got %s %s", request.Method, request.Path)
	}
	if zone != nil {
		t.Errorf("Expected no zone, got %+v", zone)
	}
}

// TestListReplicationDNSZones checks the route, the parameters and the decoding of the list.
func TestListReplicationDNSZones(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /replication-dns/zones": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 2, "pageSize": 100, "data": [` + replicationZoneJSON + `, ` + replicationZoneWithoutTSIGJSON + `]}`},
	})

	params := map[string]string{"search": "example", "replicationMethod": ReplicationMethodAXFR, "sort": "zoneName:desc", "pageSize": "100"}

	zones, err := api.ListReplicationDNSZonesContext(context.Background(), params)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	request := requests.last(t)
	if len(request.Query) != len(params) {
		t.Errorf("Expected %d parameters, got %v", len(params), request.Query)
	}
	for name, value := range params {
		if got := request.Query.Get(name); got != value {
			t.Errorf("Expected the parameter %s=%s, got %q", name, value, got)
		}
	}

	if len(zones) != 2 {
		t.Fatalf("Expected 2 zones, got %d", len(zones))
	}
	if zones[0].ID != 7 || zones[0].ZoneName != "example.com" || zones[0].TSIGKeyName != "transfer-key" {
		t.Errorf("Unexpected first zone: %+v", zones[0])
	}
	if zones[1].ID != 9 || zones[1].ZoneName != "example.org" || zones[1].ReplicationMethod != ReplicationMethodIXFR || zones[1].TSIGKeyName != "" || zones[1].TSIGKeyAlgorithm != "" {
		t.Errorf("Unexpected second zone: %+v", zones[1])
	}
	if want := []string{"198.51.100.7"}; !reflect.DeepEqual(zones[1].Masters, want) {
		t.Errorf("Expected the masters %v, got %v", want, zones[1].Masters)
	}
}

// TestListReplicationDNSZonesEmpty checks a call without parameters and an empty list.
func TestListReplicationDNSZonesEmpty(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /replication-dns/zones": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 0, "pageSize": 50, "data": []}`},
	})

	zones, err := api.ListReplicationDNSZonesContext(context.Background(), nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(zones) != 0 {
		t.Errorf("Expected no zones, got %v", zones)
	}
	if request := requests.last(t); len(request.Query) != 0 {
		t.Errorf("Expected no parameters, got %v", request.Query)
	}
}

// TestCreateReplicationDNSZone checks the request body of a create and that the answer is
// returned as stored: with the ID and without the TSIG secret.
func TestCreateReplicationDNSZone(t *testing.T) {
	tests := []struct {
		name   string
		zone   *ReplicationDNSZone
		sent   string
		answer string
		check  func(t *testing.T, zone *ReplicationDNSZone)
	}{
		{
			name: "with a TSIG key",
			zone: &ReplicationDNSZone{
				ZoneName:          "example.com",
				ReplicationMethod: ReplicationMethodAXFR,
				Masters:           []string{"192.0.2.1", "2001:db8::1"},
				TSIGKeyName:       "transfer-key",
				TSIGKeyAlgorithm:  TSIGKeyAlgorithmHMACSHA256,
				TSIGKey:           "cGxhY2Vob2xkZXI=",
			},
			sent:   `{"zoneName":"example.com","replicationMethod":"AXFR","masters":["192.0.2.1","2001:db8::1"],"tsigKeyName":"transfer-key","tsigKeyAlgorithm":"hmac-sha256","tsigKey":"cGxhY2Vob2xkZXI="}`,
			answer: replicationZoneJSON,
			check: func(t *testing.T, zone *ReplicationDNSZone) {
				if zone.ID != 7 || zone.TSIGKeyName != "transfer-key" || zone.TSIGKey != "" {
					t.Errorf("Expected the stored zone 7 without the TSIG secret, got %+v", zone)
				}
			},
		},
		{
			// Without a method the API stores IXFR.
			name:   "only the required attributes",
			zone:   &ReplicationDNSZone{ZoneName: "example.org", Masters: []string{"198.51.100.7"}},
			sent:   `{"zoneName":"example.org","masters":["198.51.100.7"]}`,
			answer: replicationZoneWithoutTSIGJSON,
			check: func(t *testing.T, zone *ReplicationDNSZone) {
				if zone.ID != 9 || zone.ReplicationMethod != ReplicationMethodIXFR || zone.TSIGKeyName != "" {
					t.Errorf("Expected the stored zone 9 with the method IXFR, got %+v", zone)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				"POST /replication-dns/zones": {Status: http.StatusCreated, Body: replicationZoneAnswer(tt.answer)},
			})

			zone, err := api.CreateReplicationDNSZoneContext(context.Background(), tt.zone)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if body := string(requests.last(t).Body); body != tt.sent {
				t.Errorf("Expected the request body %s, got %s", tt.sent, body)
			}
			tt.check(t, zone)
		})
	}
}

// TestCreateReplicationDNSZoneRefused covers a zone the API refuses: the violation reaches
// the caller in the APIError.
func TestCreateReplicationDNSZoneRefused(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /replication-dns/zones": {
			Status: http.StatusBadRequest,
			Body:   `{"error": true, "violationList": [{"propertyPath": "zoneName", "message": "The zone name is already in use."}], "warningList": [], "data": []}`,
		},
	})

	zone, err := api.CreateReplicationDNSZoneContext(context.Background(), &ReplicationDNSZone{ZoneName: "example.com", Masters: []string{"192.0.2.1"}})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, apiErr.StatusCode)
	}
	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "zoneName" || apiErr.Violations[0].Message != "The zone name is already in use." {
		t.Errorf("Expected the violation of the zone name, got %v", apiErr)
	}
	if zone != nil {
		t.Errorf("Expected no zone, got %+v", zone)
	}
}

// TestUpdateReplicationDNSZoneRoundTrip reads a zone, changes it and sends it back. The
// update has to carry everything the read returned, the API replaces the settings with the
// body: the ID, the method, the TSIG key name and algorithm and the SOA refresh override.
// The secret is not part of a read, so it is left out and the API keeps the stored one.
func TestUpdateReplicationDNSZoneRoundTrip(t *testing.T) {
	stored := `{"id": 7, "created": "2026-01-10T09:00:00+0100", "modified": "2026-03-04T08:15:00+0100", "label": "example.com", "zoneName": "example.com", "replicationMethod": "AXFR", "masters": ["192.0.2.1"], "tsigKeyName": "transfer-key", "tsigKeyAlgorithm": "hmac-sha256", "overrideSoaRefresh": 3600}`
	updated := `{"id": 7, "created": "2026-01-10T09:00:00+0100", "modified": "2026-03-05T10:00:00+0100", "label": "example.com", "zoneName": "example.com", "replicationMethod": "AXFR", "masters": ["192.0.2.1", "192.0.2.2"], "tsigKeyName": "transfer-key", "tsigKeyAlgorithm": "hmac-sha256", "overrideSoaRefresh": 3600}`

	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /replication-dns/zones/7": {Status: http.StatusOK, Body: replicationZoneAnswer(stored)},
		"PUT /replication-dns/zones/7": {Status: http.StatusOK, Body: replicationZoneAnswer(updated)},
	})

	zone, err := api.GetReplicationDNSZoneContext(context.Background(), 7)
	if err != nil {
		t.Fatalf("Expected no error reading the zone, got %v", err)
	}
	if zone.OverrideSOARefresh == nil || *zone.OverrideSOARefresh != 3600 {
		t.Fatalf("Expected the SOA refresh override 3600, got %v", zone.OverrideSOARefresh)
	}

	zone.Masters = append(zone.Masters, "192.0.2.2")

	result, err := api.UpdateReplicationDNSZoneContext(context.Background(), zone)
	if err != nil {
		t.Fatalf("Expected no error updating the zone, got %v", err)
	}

	request := requests.last(t)
	if request.Method != http.MethodPut || request.Path != "/replication-dns/zones/7" {
		t.Errorf("Expected PUT /replication-dns/zones/7, got %s %s", request.Method, request.Path)
	}
	sent := `{"id":7,"created":"2026-01-10T09:00:00+0100","modified":"2026-03-04T08:15:00+0100","label":"example.com","zoneName":"example.com","replicationMethod":"AXFR","masters":["192.0.2.1","192.0.2.2"],"tsigKeyName":"transfer-key","tsigKeyAlgorithm":"hmac-sha256","overrideSoaRefresh":3600}`
	if body := string(request.Body); body != sent {
		t.Errorf("Expected the request body %s, got %s", sent, body)
	}

	if want := []string{"192.0.2.1", "192.0.2.2"}; !reflect.DeepEqual(result.Masters, want) {
		t.Errorf("Expected the masters %v, got %v", want, result.Masters)
	}
	if result.OverrideSOARefresh == nil || *result.OverrideSOARefresh != 3600 {
		t.Errorf("Expected the SOA refresh override 3600, got %v", result.OverrideSOARefresh)
	}
}

// TestUpdateReplicationDNSZoneBody checks what an update sends for the TSIG settings: a new
// secret is sent. A zone without a key name sends no TSIG attribute at all, which the API
// reads as the removal of the key.
func TestUpdateReplicationDNSZoneBody(t *testing.T) {
	tests := []struct {
		name string
		zone *ReplicationDNSZone
		sent string
	}{
		{
			name: "new TSIG secret",
			zone: &ReplicationDNSZone{
				ID:                7,
				ZoneName:          "example.com",
				ReplicationMethod: ReplicationMethodIXFRUDP,
				Masters:           []string{"192.0.2.1"},
				TSIGKeyName:       "transfer-key",
				TSIGKeyAlgorithm:  TSIGKeyAlgorithmHMACSHA512,
				TSIGKey:           "bmV3LXBsYWNlaG9sZGVy",
			},
			sent: `{"id":7,"zoneName":"example.com","replicationMethod":"IXFR_UDP","masters":["192.0.2.1"],"tsigKeyName":"transfer-key","tsigKeyAlgorithm":"hmac-sha512","tsigKey":"bmV3LXBsYWNlaG9sZGVy"}`,
		},
		{
			name: "TSIG key removed",
			zone: &ReplicationDNSZone{
				ID:                7,
				ZoneName:          "example.com",
				ReplicationMethod: ReplicationMethodAXFR,
				Masters:           []string{"192.0.2.1"},
			},
			sent: `{"id":7,"zoneName":"example.com","replicationMethod":"AXFR","masters":["192.0.2.1"]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				"PUT /replication-dns/zones/7": {Status: http.StatusOK, Body: replicationZoneAnswer(replicationZoneJSON)},
			})

			if _, err := api.UpdateReplicationDNSZoneContext(context.Background(), tt.zone); err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if body := string(requests.last(t).Body); body != tt.sent {
				t.Errorf("Expected the request body %s, got %s", tt.sent, body)
			}
		})
	}
}

// TestUpdateReplicationDNSZoneWithoutMasters covers a zone without masters: the attribute is
// left out of the body and the refusal of the API reaches the caller with its violation.
func TestUpdateReplicationDNSZoneWithoutMasters(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"PUT /replication-dns/zones/7": {
			Status: http.StatusBadRequest,
			Body:   `{"error": true, "violationList": [{"propertyPath": "masters", "message": "At least one master is required."}], "warningList": [], "data": []}`,
		},
	})

	zone, err := api.UpdateReplicationDNSZoneContext(context.Background(), &ReplicationDNSZone{ID: 7, ZoneName: "example.com", ReplicationMethod: ReplicationMethodAXFR})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "masters" {
		t.Errorf("Expected the violation of the masters, got %v", apiErr)
	}
	if zone != nil {
		t.Errorf("Expected no zone, got %+v", zone)
	}

	sent := `{"id":7,"zoneName":"example.com","replicationMethod":"AXFR"}`
	if body := string(requests.last(t).Body); body != sent {
		t.Errorf("Expected the request body %s, got %s", sent, body)
	}
}

// TestDeleteReplicationDNSZone checks that the delete addresses the zone by its ID, sends
// no body (a TSIG secret in the passed zone stays local) and accepts the empty 204 answer.
func TestDeleteReplicationDNSZone(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"DELETE /replication-dns/zones/7": {Status: http.StatusNoContent},
	})

	zone := &ReplicationDNSZone{ID: 7, ZoneName: "example.com", TSIGKeyName: "transfer-key", TSIGKey: "cGxhY2Vob2xkZXI="}

	deleted, err := api.DeleteReplicationDNSZoneContext(context.Background(), zone)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if deleted != zone {
		t.Errorf("Expected the passed zone back, got %+v", deleted)
	}

	request := requests.last(t)
	if request.Method != http.MethodDelete || request.Path != "/replication-dns/zones/7" {
		t.Errorf("Expected DELETE /replication-dns/zones/7, got %s %s", request.Method, request.Path)
	}
	if len(request.Body) != 0 {
		t.Errorf("Expected a request without body, got %q", request.Body)
	}
}

// TestDeleteReplicationDNSZoneDenied covers a refused delete: the 403 reaches the caller as
// an APIError and no zone is returned.
func TestDeleteReplicationDNSZoneDenied(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"DELETE /replication-dns/zones/7": {Status: http.StatusForbidden},
	})

	deleted, err := api.DeleteReplicationDNSZoneContext(context.Background(), &ReplicationDNSZone{ID: 7})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("Expected status %d, got %d", http.StatusForbidden, apiErr.StatusCode)
	}
	if deleted != nil {
		t.Errorf("Expected no zone, got %+v", deleted)
	}
}

// TestReplicationDNSZoneMissing covers the calls without a zone: they fail without a request.
func TestReplicationDNSZoneMissing(t *testing.T) {
	calls := map[string]func(api *API) (*ReplicationDNSZone, error){
		"create": func(api *API) (*ReplicationDNSZone, error) {
			return api.CreateReplicationDNSZoneContext(context.Background(), nil)
		},
		"update": func(api *API) (*ReplicationDNSZone, error) {
			return api.UpdateReplicationDNSZoneContext(context.Background(), nil)
		},
		"delete": func(api *API) (*ReplicationDNSZone, error) {
			return api.DeleteReplicationDNSZoneContext(context.Background(), nil)
		},
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{})

			zone, err := call(api)
			if err == nil {
				t.Errorf("Expected an error, got the zone %+v", zone)
			}
			if sent := requests.all(); len(sent) != 0 {
				t.Errorf("Expected no request, got %d", len(sent))
			}
		})
	}
}
