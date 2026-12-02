package myrasec

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// TestListDNSRecordsForSubdomain checks the route, the parameters and the decoding of the
// DNS records of one subdomain. The API sends an options object for every record: one
// without ID stands for a record that has no stored load balancing options.
func TestListDNSRecordsForSubdomain(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/vhost/13/dns-records": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 2, "pageSize": 50, "data": [
			{"id": 6, "name": "shop.example.com.", "value": "192.0.2.10", "ttl": 300, "recordType": "A", "active": true, "enabled": true,
				"upstreamOptions": {"id": 4, "backup": false, "down": false, "failTimeout": "1", "maxFails": 100, "weight": 1}},
			{"id": 7, "name": "shop.example.com.", "value": "2001:db8::10", "ttl": 300, "recordType": "AAAA", "active": true, "enabled": true,
				"upstreamOptions": {"backup": false, "down": false}}
		]}`},
	})

	records, err := api.ListDNSRecordsForSubdomainContext(context.Background(), 1, 13, map[string]string{"recordTypes": "A,AAAA", "activeOnly": "true"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	request := requests.last(t)
	if request.Path != "/domain/1/vhost/13/dns-records" {
		t.Errorf("Expected the request path [/domain/1/vhost/13/dns-records], got [%s]", request.Path)
	}
	if got := request.Query.Get("recordTypes"); got != "A,AAAA" {
		t.Errorf("Expected the parameter recordTypes [A,AAAA], got [%s]", got)
	}
	if got := request.Query.Get("activeOnly"); got != "true" {
		t.Errorf("Expected the parameter activeOnly [true], got [%s]", got)
	}

	if len(records) != 2 {
		t.Fatalf("Expected 2 DNS records, got %d", len(records))
	}
	if records[0].ID != 6 || records[0].RecordType != "A" || records[0].Value != "192.0.2.10" {
		t.Errorf("Unexpected first record: %+v", records[0])
	}
	if records[0].UpstreamOptions == nil || records[0].UpstreamOptions.ID != 4 {
		t.Errorf("Expected the first record to carry the load balancing options [4], got %+v", records[0].UpstreamOptions)
	}
	if records[1].ID != 7 || records[1].RecordType != "AAAA" {
		t.Errorf("Unexpected second record: %+v", records[1])
	}
	if records[1].UpstreamOptions == nil || records[1].UpstreamOptions.ID != 0 {
		t.Errorf("Expected the second record to carry options without ID, got %+v", records[1].UpstreamOptions)
	}
}

// TestListDNSRecordsForSubdomainDenied checks that a refusal of the API reaches the caller,
// for example when the subdomain does not belong to the domain.
func TestListDNSRecordsForSubdomainDenied(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/vhost/99/dns-records": {Status: http.StatusForbidden},
	})

	_, err := api.ListDNSRecordsForSubdomainContext(context.Background(), 1, 99, nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("Expected the status code [%d], got [%d]", http.StatusForbidden, apiErr.StatusCode)
	}
}

// TestListLoadBalancing checks the route, the parameters and the decoding of the load
// balancing options of the returned DNS records.
func TestListLoadBalancing(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/load-balancing": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 3, "pageSize": 50, "data": [
			{"id": 6, "name": "shop.example.com.", "value": "192.0.2.10", "ttl": 300, "recordType": "A", "active": true, "enabled": true,
				"upstreamOptions": {"id": 4, "created": "2026-01-02T10:00:00+0100", "modified": "2026-01-03T11:30:00+0100", "backup": false, "down": false, "failTimeout": "60", "maxFails": 3, "weight": 5}},
			{"id": 8, "name": "shop.example.com.", "value": "192.0.2.11", "ttl": 300, "recordType": "A", "active": true, "enabled": true,
				"upstreamOptions": {"id": 5, "created": "2026-01-02T10:00:00+0100", "modified": "2026-01-02T10:00:00+0100", "backup": true, "down": false, "failTimeout": "1", "maxFails": 100, "weight": 1}},
			{"id": 9, "name": "example.com.", "value": "v=spf1 -all", "ttl": 300, "recordType": "TXT", "active": true, "enabled": true,
				"upstreamOptions": {"backup": false, "down": false}}
		]}`},
	})

	records, err := api.ListLoadBalancingContext(context.Background(), 1, map[string]string{"recordTypes": "A,AAAA,CNAME", "search": "shop"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	request := requests.last(t)
	if request.Path != "/domain/1/load-balancing" {
		t.Errorf("Expected the request path [/domain/1/load-balancing], got [%s]", request.Path)
	}
	if got := request.Query.Get("recordTypes"); got != "A,AAAA,CNAME" {
		t.Errorf("Expected the parameter recordTypes [A,AAAA,CNAME], got [%s]", got)
	}
	if got := request.Query.Get("search"); got != "shop" {
		t.Errorf("Expected the parameter search [shop], got [%s]", got)
	}

	if len(records) != 3 {
		t.Fatalf("Expected 3 DNS records, got %d", len(records))
	}

	first := records[0].UpstreamOptions
	if first == nil {
		t.Fatalf("Expected the first record to carry load balancing options")
	}
	if first.ID != 4 || first.Backup || first.Down || first.FailTimeout != "60" || first.MaxFails != 3 || first.Weight != 5 {
		t.Errorf("Unexpected load balancing options of the first record: %+v", first)
	}
	wantModified := time.Date(2026, 1, 3, 10, 30, 0, 0, time.UTC)
	if first.Modified == nil || !first.Modified.Equal(wantModified) {
		t.Errorf("Expected the options to be modified at [%s], got [%v]", wantModified, first.Modified)
	}

	second := records[1].UpstreamOptions
	if second == nil || second.ID != 5 || !second.Backup || second.Weight != 1 {
		t.Errorf("Unexpected load balancing options of the second record: %+v", second)
	}

	// A record type without load balancing still comes with an options object. It has no
	// ID and no values.
	third := records[2].UpstreamOptions
	if third == nil || third.ID != 0 || third.Modified != nil || third.Weight != 0 || third.FailTimeout != "" {
		t.Errorf("Expected the TXT record to carry empty options without ID, got %+v", third)
	}
}

// TestUpdateDNSRecordLoadBalancing checks that the update sends only the options in the
// upstreamOptions attribute and returns the record of the answer.
func TestUpdateDNSRecordLoadBalancing(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"PUT /domain/1/dns-records/6/load-balancing": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"id": 6, "name": "shop.example.com.", "value": "192.0.2.10", "ttl": 300, "recordType": "A", "active": true, "enabled": true,
				"upstreamOptions": {"id": 4, "created": "2026-01-02T10:00:00+0100", "modified": "2026-01-04T09:00:00+0100", "backup": true, "down": false, "failTimeout": "60", "maxFails": 3, "weight": 5}}
		]}`},
	})

	modified := time.Date(2026, 1, 3, 11, 30, 0, 0, time.FixedZone("", 3600))
	record, err := api.UpdateDNSRecordLoadBalancingContext(context.Background(), &UpstreamOptions{
		ID:          4,
		Modified:    &types.DateTime{Time: modified},
		Backup:      true,
		FailTimeout: "60",
		MaxFails:    3,
		Weight:      5,
	}, 1, 6)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	want := `{"upstreamOptions":{"id":4,"modified":"2026-01-03T11:30:00+0100","backup":true,"down":false,"failTimeout":"60","maxFails":3,"weight":5}}`
	if body := string(requests.last(t).Body); body != want {
		t.Errorf("Expected request body %s, got %s", want, body)
	}

	if record == nil || record.ID != 6 {
		t.Fatalf("Expected the DNS record [6], got %+v", record)
	}
	wantOptions := UpstreamOptions{ID: 4, Backup: true, FailTimeout: "60", MaxFails: 3, Weight: 5}
	got := *record.UpstreamOptions
	got.Created, got.Modified = nil, nil
	if !reflect.DeepEqual(got, wantOptions) {
		t.Errorf("Expected the options %+v, got %+v", wantOptions, got)
	}
	wantModified := time.Date(2026, 1, 4, 8, 0, 0, 0, time.UTC)
	if record.UpstreamOptions.Modified == nil || !record.UpstreamOptions.Modified.Equal(wantModified) {
		t.Errorf("Expected the options to be modified at [%s], got [%v]", wantModified, record.UpstreamOptions.Modified)
	}
}

// TestUpdateDNSRecordLoadBalancingWithoutOptions checks that a call without options fails
// before a request is sent.
func TestUpdateDNSRecordLoadBalancingWithoutOptions(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{})

	_, err := api.UpdateDNSRecordLoadBalancingContext(context.Background(), nil, 1, 6)
	if err == nil {
		t.Fatalf("Expected an error for missing options")
	}
	if sent := requests.all(); len(sent) != 0 {
		t.Errorf("Expected no request to be sent, got %d", len(sent))
	}
}

// TestUpdateDNSRecordLoadBalancingRefused covers the refusals of the API: outdated options,
// an invalid value and a record that does not allow load balancing.
func TestUpdateDNSRecordLoadBalancingRefused(t *testing.T) {
	tests := []struct {
		name          string
		status        int
		body          string
		wantViolation *Violation
	}{
		{
			name:          "options were modified in the meantime",
			status:        http.StatusBadRequest,
			body:          `{"error": true, "violationList": [{"message": "The record has been edited in the meantime.", "propertyPath": ""}], "warningList": [], "data": []}`,
			wantViolation: &Violation{Message: "The record has been edited in the meantime."},
		},
		{
			name:          "weight too low",
			status:        http.StatusBadRequest,
			body:          `{"error": true, "violationList": [{"propertyPath": "upstreamOptions.weight", "message": "The given value is too low."}], "warningList": [], "data": []}`,
			wantViolation: &Violation{Path: "upstreamOptions.weight", Message: "The given value is too low."},
		},
		{
			// An access denial has no body: the record type does not allow load balancing,
			// the domain is locked or the permission is missing.
			name:   "access denied",
			status: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"PUT /domain/1/dns-records/6/load-balancing": {Status: tt.status, Body: tt.body},
			})

			record, err := api.UpdateDNSRecordLoadBalancingContext(context.Background(), &UpstreamOptions{ID: 4, FailTimeout: "60", MaxFails: 3}, 1, 6)

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("Expected an *APIError, got %T: %v", err, err)
			}
			if record != nil {
				t.Errorf("Expected no record, got %+v", record)
			}
			if apiErr.StatusCode != tt.status {
				t.Errorf("Expected the status code [%d], got [%d]", tt.status, apiErr.StatusCode)
			}

			if tt.wantViolation == nil {
				if len(apiErr.Violations) != 0 {
					t.Errorf("Expected no violations, got %v", apiErr.Violations)
				}

				return
			}
			if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != tt.wantViolation.Path || apiErr.Violations[0].Message != tt.wantViolation.Message {
				t.Errorf("Expected the violation [%s] at [%s], got %v", tt.wantViolation.Message, tt.wantViolation.Path, apiErr)
			}
		})
	}
}
