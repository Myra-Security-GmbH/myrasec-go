package myrasec

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestListMaintenances(t *testing.T) {
	api, err := setupPreCachedAPI(
		preCacheRequest(
			"https://apiv2.myracloud.com/domain/1/www.example.com/maintenances",
			`{"error": false, "pageSize": 10, "page": 1, "count": 1, "data": [
				{"id": 1, "fqdn": "www.example.com", "start": "2022-06-10T00:00:00+0200", "end": "2022-06-10T06:00:00+0200", "content":"<!DOCTYPE html><html><head><title>Maintenance</title></head><body><h1>Maintenance</h1></body></html>"}
			]}`,
			"listMaintenances",
		),
	)
	if err != nil {
		t.Error("Unexpected error.")
	}

	maintenances, err := api.ListMaintenances(1, "www.example.com", nil)
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}

	if len(maintenances) != 1 {
		t.Errorf("Expected to get [%d] error pages but got [%d]", 1, len(maintenances))
	}

	for _, m := range maintenances {
		if m.ID != 1 {
			t.Errorf("Expected to get Maintenance with ID [%d] but got [%d]", 1, m.ID)
		}

		if m.Start.Format("2006-01-02 15:04:05") != "2022-06-10 00:00:00" {
			t.Errorf("Expected to have Start date [%s] but got [%s]", "2022-06-10 00:00:00", m.End.Format("2006-01-02 15:04:05"))
		}

		if m.End.Format("2006-01-02 15:04:05") != "2022-06-10 06:00:00" {
			t.Errorf("Expected to have End date [%s] but got [%s]", "2022-06-10 06:00:00", m.End.Format("2006-01-02 15:04:05"))
		}

		if !strings.Contains(m.Content, "<h1>Maintenance</h1>") {
			t.Errorf("Expected to have [\"%s\"] in the Maintenance content but did not find it.", "<h1>Maintenance</h1>")
		}
	}
}

const (
	maintenanceWWWJSON  = `{"id": 5, "created": "2026-01-10T09:00:00+0100", "modified": "2026-01-10T09:00:00+0100", "fqdn": "www.example.com", "start": "2026-06-10T00:00:00+0200", "end": "2026-06-10T06:00:00+0200", "active": false, "content": "<h1>Maintenance</h1>"}`
	maintenanceShopJSON = `{"id": 6, "created": "2026-02-01T12:30:00+0100", "modified": "2026-02-01T12:30:00+0100", "fqdn": "shop.example.com", "start": "2026-07-01T22:00:00+0200", "end": "2026-07-02T02:00:00+0200", "active": false, "content": "<h1>Back soon</h1>"}`
)

// TestListMaintenancesForDomain checks the route, the passed parameters and the decoding of
// the maintenance pages of several subdomains.
func TestListMaintenancesForDomain(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/maintenances": {
			Status: http.StatusOK,
			Body:   `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 2, "pageSize": 50, "data": [` + maintenanceWWWJSON + `, ` + maintenanceShopJSON + `]}`,
		},
	})

	maintenances, err := api.ListMaintenancesForDomainContext(context.Background(), 1, map[string]string{"presentAndFuture": "true"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if request := requests.last(t); request.Query.Get("presentAndFuture") != "true" || len(request.Query) != 1 {
		t.Errorf("Expected the parameter presentAndFuture only, got %v", request.Query)
	}

	if len(maintenances) != 2 {
		t.Fatalf("Expected 2 maintenances, got %d", len(maintenances))
	}
	if maintenances[0].ID != 5 || maintenances[0].FQDN != "www.example.com" || maintenances[0].Content != "<h1>Maintenance</h1>" {
		t.Errorf("Unexpected first maintenance: %+v", maintenances[0])
	}
	if maintenances[1].ID != 6 || maintenances[1].FQDN != "shop.example.com" {
		t.Errorf("Unexpected second maintenance: %+v", maintenances[1])
	}
	if maintenances[1].Start == nil || maintenances[1].Start.Format("2006-01-02 15:04:05") != "2026-07-01 22:00:00" {
		t.Errorf("Expected the start date of the second maintenance, got %v", maintenances[1].Start)
	}
}

// TestListMaintenancesForDomainEmpty covers a domain without maintenance pages.
func TestListMaintenancesForDomainEmpty(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/maintenances": {
			Status: http.StatusOK,
			Body:   `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 0, "pageSize": 50, "data": []}`,
		},
	})

	maintenances, err := api.ListMaintenancesForDomainContext(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(maintenances) != 0 {
		t.Errorf("Expected no maintenances, got %+v", maintenances)
	}
	if request := requests.last(t); len(request.Query) != 0 {
		t.Errorf("Expected a request without parameters, got %v", request.Query)
	}
}

// TestGetMaintenance checks the route and the decoding of a single maintenance page.
func TestGetMaintenance(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/maintenances/5": {
			Status: http.StatusOK,
			Body:   `{"error": false, "violationList": [], "warningList": [], "data": [` + maintenanceWWWJSON + `]}`,
		},
	})

	maintenance, err := api.GetMaintenanceContext(context.Background(), 1, 5)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if request := requests.last(t); len(request.Body) != 0 || len(request.Query) != 0 {
		t.Errorf("Expected a request without body and parameters, got body %q and parameters %v", request.Body, request.Query)
	}

	if maintenance.ID != 5 || maintenance.FQDN != "www.example.com" || maintenance.Content != "<h1>Maintenance</h1>" || maintenance.Active {
		t.Errorf("Unexpected maintenance: %+v", maintenance)
	}
	if maintenance.Created == nil || maintenance.Modified == nil || maintenance.Start == nil || maintenance.End == nil {
		t.Errorf("Expected the timestamps of the maintenance, got %+v", maintenance)
	}
}

// TestGetMaintenanceNotFound covers a maintenance page of another domain: the API answers
// it with status 403 and a violation, both reach the caller as an APIError.
func TestGetMaintenanceNotFound(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/maintenances/5": {Status: http.StatusForbidden, Body: `{"error": true, "violationList": [{"message": "The entity does not exist."}], "warningList": [], "data": []}`},
	})

	maintenance, err := api.GetMaintenanceContext(context.Background(), 1, 5)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("Expected status %d, got %d", http.StatusForbidden, apiErr.StatusCode)
	}
	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Message != "The entity does not exist." {
		t.Errorf("Expected the violation of the answer, got %+v", apiErr.Violations)
	}
	if request := requests.last(t); request.Method != http.MethodGet || request.Path != "/domain/1/maintenances/5" {
		t.Errorf("Expected GET /domain/1/maintenances/5, got %s %s", request.Method, request.Path)
	}
	if maintenance != nil {
		t.Errorf("Expected no maintenance, got %+v", maintenance)
	}
}

// TestListMaintenancesForDomainDenied covers a domain the user may not read.
func TestListMaintenancesForDomainDenied(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/maintenances": {Status: http.StatusForbidden, Body: ""},
	})

	maintenances, err := api.ListMaintenancesForDomainContext(context.Background(), 1, nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("Expected status %d, got %d", http.StatusForbidden, apiErr.StatusCode)
	}
	if maintenances != nil {
		t.Errorf("Expected no maintenances, got %+v", maintenances)
	}
}

// TestMaintenanceReadGuards covers the calls without their operation in the method table and
// with a decoder that returns another type.
func TestMaintenanceReadGuards(t *testing.T) {
	checkCallGuards(t, []testGuardedCall{
		{
			Operation: "listMaintenancesForDomain",
			Route:     "GET /domain/1/maintenances",
			Call: func(api *API) (any, error) {
				return api.ListMaintenancesForDomainContext(context.Background(), 1, nil)
			},
		},
		{
			Operation: "getMaintenance",
			Route:     "GET /domain/1/maintenances/5",
			Call: func(api *API) (any, error) {
				return api.GetMaintenanceContext(context.Background(), 1, 5)
			},
		},
	})
}
