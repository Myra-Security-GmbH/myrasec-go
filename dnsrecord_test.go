package myrasec

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestGetDNSRecord(t *testing.T) {
	api, err := setupPreCachedAPI(
		preCacheRequest(
			"https://apiv2.myracloud.com/domain/1/dns-records/1",
			`{"error": false, "pageSize": 10, "page": 1, "count": 1, "data": [
				{"id": 1, "name": "www.example.com.", "value": "127.0.0.1", "ttl": 300, "recordType": "A", "alternativeCname": "www-example-com.ax4z.com.", "alternativeCnameDnsSec": "www-example-com.ax4z-s.com.", "upstreamOptions": {"id": 1, "backup": false, "down": false, "failTimeout": "1", "maxFails": 100, "weight": 1}}
			]}`,
			"getDNSRecord",
		),
	)
	if err != nil {
		t.Error("Unexpected error.")
	}

	rec, err := api.GetDNSRecord(1, 1)
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}

	if rec.ID != 1 {
		t.Errorf("Expected to get DNS record with ID [%d] but got [%d]", 1, rec.ID)
	}

	if rec.Name != "www.example.com." {
		t.Errorf("Expected to get DNS record with Name [%s] but got [%s]", "www.example.com.", rec.Name)
	}

	if rec.Value != "127.0.0.1" {
		t.Errorf("Expected to get DNS record with Value [%s] but got [%s]", "127.0.0.1", rec.Value)
	}

	if rec.RecordType != "A" {
		t.Errorf("Expected to get DNS record with RecordType [%s] but got [%s]", "A", rec.RecordType)
	}

	if rec.TTL != 300 {
		t.Errorf("Expected to get DNS record with TTL [%d] but got [%d]", 300, rec.TTL)
	}

	if rec.AlternativeCNAME != "www-example-com.ax4z.com." {
		t.Errorf("Expected to get DNS record with AlternativeCNAME [%s] but got [%s]", "www-example-com.ax4z.com.", rec.AlternativeCNAME)
	}

	if rec.AlternativeCNAMEDNSSEC != "www-example-com.ax4z-s.com." {
		t.Errorf("Expected to get DNS record with AlternativeCNAMEDNSSEC [%s] but got [%s]", "www-example-com.ax4z-s.com.", rec.AlternativeCNAMEDNSSEC)
	}

	if rec.UpstreamOptions.ID != 1 {
		t.Errorf("Expected to get DNS record with Upstream-Options ID [%d] but got [%d]", 1, rec.UpstreamOptions.ID)
	}

	if rec.UpstreamOptions.Backup != false {
		t.Errorf("Expected to get DNS record with Upstream-Options Backup [%t] but got [%t]", false, rec.UpstreamOptions.Backup)
	}

	if rec.UpstreamOptions.Down != false {
		t.Errorf("Expected to get DNS record with Upstream-Options Down [%t] but got [%t]", false, rec.UpstreamOptions.Down)
	}

	if rec.UpstreamOptions.FailTimeout != "1" {
		t.Errorf("Expected to get DNS record with Upstream-Options FailTimeout [%s] but got [%s]", "1", rec.UpstreamOptions.FailTimeout)
	}

	if rec.UpstreamOptions.MaxFails != 100 {
		t.Errorf("Expected to get DNS record with Upstream-Options MaxFails [%d] but got [%d]", 100, rec.UpstreamOptions.MaxFails)
	}

	if rec.UpstreamOptions.Weight != 1 {
		t.Errorf("Expected to get DNS record with Upstream-Options Weight [%d] but got [%d]", 1, rec.UpstreamOptions.Weight)
	}
}

func TestDNSRecordAlternativeCNAMEDNSSECNull(t *testing.T) {
	var rec DNSRecord
	if err := json.Unmarshal([]byte(`{"name": "1.0.0.127.in-addr.arpa.", "alternativeCname": "1-0-0-127-in--addr-arpa.ax4z.com.", "alternativeCnameDnsSec": null}`), &rec); err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if rec.AlternativeCNAMEDNSSEC != "" {
		t.Errorf("Expected an empty AlternativeCNAMEDNSSEC but got [%s]", rec.AlternativeCNAMEDNSSEC)
	}

	out, err := json.Marshal(rec)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if strings.Contains(string(out), "alternativeCnameDnsSec") {
		t.Errorf("Expected an empty AlternativeCNAMEDNSSEC to be omitted but got [%s]", string(out))
	}
}

func TestListDNSRecords(t *testing.T) {
	api, err := setupPreCachedAPI(
		preCacheRequest(
			"https://apiv2.myracloud.com/domain/1/dns-records",
			`{"error": false, "pageSize": 10, "page": 1, "count": 2, "data": [
				{"id": 1, "name": "www.example.com.", "value": "127.0.0.1", "ttl": 300, "recordType": "A", "upstreamOptions": {"id": 1, "backup": false, "down": false, "failTimeout": "1", "maxFails": 100, "weight": 1}}, 
				{"id": 2, "name": "example.com.", "value": "127.0.0.1", "ttl": 300, "recordType": "A", "upstreamOptions": {"id": 2, "backup": false, "down": false, "failTimeout": "1", "maxFails": 100, "weight": 1}}
			]}`,
			"listDNSRecords",
		),
	)
	if err != nil {
		t.Error("Unexpected error.")
	}

	records, err := api.ListDNSRecords(1, nil)
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}

	if len(records) != 2 {
		t.Errorf("Expected to get [%d] DNS records but got [%d]", 2, len(records))
	}
}

// TestCreateDNSRecordWithEmptyEndpoints covers SB-2970: the API answers a create request
// with "endpoints": [] (an empty JSON array) instead of an empty JSON object, which made
// every CreateDNSRecord call fail while decoding the response.
func TestCreateDNSRecordWithEmptyEndpoints(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/dns-records": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 1, "name": "www.example.com.", "value": "127.0.0.1", "ttl": 300, "recordType": "A", "endpoints": []}
		]}`},
	})

	rec, err := api.CreateDNSRecordContext(context.Background(), &DNSRecord{Name: "www.example.com.", Value: "127.0.0.1", TTL: 300, RecordType: "A"}, 1)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if body := string(requests.last(t).Body); !strings.Contains(body, `"recordType":"A"`) {
		t.Errorf("Expected the record to be sent as request body but got [%s]", body)
	}

	if rec.ID != 1 {
		t.Errorf("Expected to get DNS record with ID [%d] but got [%d]", 1, rec.ID)
	}

	if len(rec.Endpoints) != 0 {
		t.Errorf("Expected to get DNS record with [%d] endpoints but got [%d]", 0, len(rec.Endpoints))
	}
}

// TestListDNSRecordsWithEndpoints covers SB-2970: a list response mixes records that carry
// endpoints as a JSON object with records that carry them as an empty JSON array.
func TestListDNSRecordsWithEndpoints(t *testing.T) {
	api, err := setupPreCachedAPI(preCacheRequest(
		"https://apiv2.myracloud.com/domain/1/dns-records",
		`{"error": false, "pageSize": 10, "page": 1, "count": 2, "data": [
			{"id": 1, "name": "www.example.com.", "value": "127.0.0.1", "ttl": 300, "recordType": "A", "endpoints": {"ipv4": ["127.0.0.1", "127.0.0.2"], "ipv6": ["::1"]}},
			{"id": 2, "name": "example.com.", "value": "some text", "ttl": 300, "recordType": "TXT", "endpoints": []}
		]}`,
		"listDNSRecords",
	))
	if err != nil {
		t.Error("Unexpected error.")
	}

	records, err := api.ListDNSRecords(1, nil)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if len(records) != 2 {
		t.Fatalf("Expected to get [%d] DNS records but got [%d]", 2, len(records))
	}

	if len(records[0].Endpoints["ipv4"]) != 2 {
		t.Errorf("Expected to get [%d] ipv4 endpoints but got [%d]", 2, len(records[0].Endpoints["ipv4"]))
	}

	if records[0].Endpoints["ipv4"][0] != "127.0.0.1" {
		t.Errorf("Expected first ipv4 endpoint to be [%s] but got [%s]", "127.0.0.1", records[0].Endpoints["ipv4"][0])
	}

	if len(records[0].Endpoints["ipv6"]) != 1 || records[0].Endpoints["ipv6"][0] != "::1" {
		t.Errorf("Expected to get ipv6 endpoint [%s] but got %v", "::1", records[0].Endpoints["ipv6"])
	}

	if records[1].Endpoints != nil {
		t.Errorf("Expected TXT record endpoints to be nil but got %v", records[1].Endpoints)
	}
}

func TestDNSRecordEndpointsUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		json      string
		expectErr bool
		expected  DNSRecordEndpoints
	}{
		{
			name:     "object",
			json:     `{"endpoints": {"ipv4": ["127.0.0.1"], "ipv6": ["::1"]}}`,
			expected: DNSRecordEndpoints{"ipv4": {"127.0.0.1"}, "ipv6": {"::1"}},
		},
		{
			name:     "empty object",
			json:     `{"endpoints": {}}`,
			expected: nil,
		},
		{
			name:     "empty array",
			json:     `{"endpoints": []}`,
			expected: nil,
		},
		{
			name:     "empty array with inner whitespace",
			json:     `{"endpoints": [ ]}`,
			expected: nil,
		},
		{
			name:     "null",
			json:     `{"endpoints": null}`,
			expected: nil,
		},
		{
			name:     "attribute missing",
			json:     `{"id": 1}`,
			expected: nil,
		},
		{
			name:      "non-empty array",
			json:      `{"endpoints": ["127.0.0.1"]}`,
			expectErr: true,
		},
		{
			name:      "wrong value type",
			json:      `{"endpoints": {"ipv4": "127.0.0.1"}}`,
			expectErr: true,
		},
		{
			name:      "scalar",
			json:      `{"endpoints": 1}`,
			expectErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var rec DNSRecord
			err := json.Unmarshal([]byte(test.json), &rec)

			if test.expectErr {
				if err == nil {
					t.Fatalf("Expected to get an error for [%s] but got none", test.json)
				}
				return
			}

			if err != nil {
				t.Fatalf("Expected not to get an error but got [%s]", err.Error())
			}

			if !reflect.DeepEqual(rec.Endpoints, test.expected) {
				t.Errorf("Expected to get endpoints %#v but got %#v", test.expected, rec.Endpoints)
			}
		})
	}
}

// TestDNSRecordEndpointsMarshalJSON makes sure the read-only endpoints attribute is not
// sent back to the API when it is empty.
func TestDNSRecordEndpointsMarshalJSON(t *testing.T) {
	payload, err := json.Marshal(&DNSRecord{Name: "www.example.com.", Value: "127.0.0.1", RecordType: "A"})
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if strings.Contains(string(payload), "endpoints") {
		t.Errorf("Expected payload not to contain the endpoints attribute but got [%s]", string(payload))
	}

	payload, err = json.Marshal(&DNSRecord{Name: "www.example.com.", Value: "127.0.0.1", RecordType: "A", Endpoints: DNSRecordEndpoints{"ipv4": {"127.0.0.1"}}})
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if !strings.Contains(string(payload), `"endpoints":{"ipv4":["127.0.0.1"]}`) {
		t.Errorf("Expected payload to contain the endpoints attribute but got [%s]", string(payload))
	}
}

// TestDNSRecordPausedSurvivesAnUpdate reads a paused record and writes it back. The API sets
// a record to not paused when a write leaves the attribute out, so the value that was read
// has to be part of the update.
func TestDNSRecordPausedSurvivesAnUpdate(t *testing.T) {
	record := `{"id": 5, "modified": "2026-01-02T03:04:05+0100", "name": "www.example.com.", "value": "192.0.2.10", "ttl": 300, "recordType": "A", "active": true, "enabled": true, "paused": true, "vhostId": 12, "serviceType": 1}`
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/dns-records/5": {Status: http.StatusOK, Body: `{"error": false, "pageSize": 10, "page": 1, "count": 1, "data": [` + record + `]}`},
		"PUT /domain/1/dns-records/5": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [` + record + `]}`},
	})

	rec, err := api.GetDNSRecordContext(context.Background(), 1, 5)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}
	if !rec.Paused {
		t.Errorf("Expected to get DNS record with Paused [%t] but got [%t]", true, rec.Paused)
	}
	if rec.VHostID != 12 {
		t.Errorf("Expected to get DNS record with VHostID [%d] but got [%d]", 12, rec.VHostID)
	}
	if rec.ServiceType != 1 {
		t.Errorf("Expected to get DNS record with ServiceType [%d] but got [%d]", 1, rec.ServiceType)
	}
	if rec.SSLCertTemplate != "" {
		t.Errorf("Expected an empty SSLCertTemplate but got [%s]", rec.SSLCertTemplate)
	}

	rec.Comment = "changed"
	updated, err := api.UpdateDNSRecordContext(context.Background(), rec, 1)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}
	if !updated.Paused {
		t.Errorf("Expected the updated DNS record with Paused [%t] but got [%t]", true, updated.Paused)
	}

	var sent map[string]any
	if err := json.Unmarshal(requests.last(t).Body, &sent); err != nil {
		t.Fatalf("Unexpected request body: %v", err)
	}
	if paused, ok := sent["paused"].(bool); !ok || !paused {
		t.Errorf("Expected the update to send paused [%t] but got [%v]", true, sent["paused"])
	}
	if _, ok := sent["sslCertTemplate"]; ok {
		t.Errorf("Expected an empty SSLCertTemplate to be omitted but got [%v]", sent["sslCertTemplate"])
	}
}

// TestDNSRecordNewAttributesOmittedWhenUnset makes sure that a record that does not use the
// attributes is sent exactly as before.
func TestDNSRecordNewAttributesOmittedWhenUnset(t *testing.T) {
	out, err := json.Marshal(DNSRecord{Name: "www.example.com.", Value: "192.0.2.10", TTL: 300, RecordType: "A", Active: true, Enabled: true})
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	for _, attribute := range []string{"paused", "vhostId", "serviceType", "sslCertTemplate"} {
		if strings.Contains(string(out), `"`+attribute+`"`) {
			t.Errorf("Expected an unset [%s] to be omitted but got [%s]", attribute, string(out))
		}
	}
}

// TestCreateDNSRecordWithSSLCertTemplate checks that the certificate template is sent on
// create. The API uses it to assign a certificate and does not return it.
func TestCreateDNSRecordWithSSLCertTemplate(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/dns-records": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 6, "name": "shop.example.com.", "value": "192.0.2.10", "ttl": 300, "recordType": "A", "active": true, "enabled": true, "paused": false, "vhostId": 13, "serviceType": 1}
		]}`},
	})

	rec, err := api.CreateDNSRecordContext(context.Background(), &DNSRecord{
		Name:            "shop.example.com.",
		Value:           "192.0.2.10",
		TTL:             300,
		RecordType:      "A",
		Active:          true,
		Enabled:         true,
		SSLCertTemplate: "www.example.com",
	}, 1)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	var sent map[string]any
	if err := json.Unmarshal(requests.last(t).Body, &sent); err != nil {
		t.Fatalf("Unexpected request body: %v", err)
	}
	if sent["sslCertTemplate"] != "www.example.com" {
		t.Errorf("Expected the create to send sslCertTemplate [%s] but got [%v]", "www.example.com", sent["sslCertTemplate"])
	}
	if _, ok := sent["paused"]; ok {
		t.Errorf("Expected an unset paused to be omitted but got [%v]", sent["paused"])
	}

	if rec.SSLCertTemplate != "" {
		t.Errorf("Expected an empty SSLCertTemplate in the answer but got [%s]", rec.SSLCertTemplate)
	}
	if rec.Paused {
		t.Errorf("Expected to get DNS record with Paused [%t] but got [%t]", false, rec.Paused)
	}
	if rec.VHostID != 13 {
		t.Errorf("Expected to get DNS record with VHostID [%d] but got [%d]", 13, rec.VHostID)
	}
}
