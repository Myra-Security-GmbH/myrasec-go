package myrasec

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

const (
	customConfigurationHeaderJSON = `{"id": 3, "created": "2026-01-10T09:00:00+0100", "modified": "2026-03-04T08:15:00+0100", "type": "header", "name": "X-Frame-Options", "value": "SAMEORIGIN", "description": "Requested for the embedded shop.", "ticketNumber": "12345"}`

	customConfigurationCipherJSON = `{"id": 4, "created": "2026-02-01T12:30:00+0100", "modified": "2026-02-01T12:30:00+0100", "type": "ssl_cipher", "name": "Cipher list", "value": "ECDHE-RSA-AES256-GCM-SHA384"}`
)

func customConfigurationListAnswer(entries string, count string) string {
	return `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": ` + count + `, "pageSize": ` + count + `, "data": [` + entries + `]}`
}

// TestListCustomConfigurations checks the route and the decoding of the entries of a domain.
func TestListCustomConfigurations(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/custom-configurations": {
			Status: http.StatusOK,
			Body:   customConfigurationListAnswer(customConfigurationHeaderJSON+`, `+customConfigurationCipherJSON, "2"),
		},
	})

	configurations, err := api.ListCustomConfigurationsContext(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if request := requests.last(t); len(request.Body) != 0 || len(request.Query) != 0 {
		t.Errorf("Expected a request without body and parameters, got body %q and parameters %v", request.Body, request.Query)
	}

	if len(configurations) != 2 {
		t.Fatalf("Expected 2 custom configurations, got %d", len(configurations))
	}

	header := configurations[0]
	if header.ID != 3 || header.Type != CustomConfigurationTypeHeader || header.Name != "X-Frame-Options" || header.Value != "SAMEORIGIN" {
		t.Errorf("Unexpected custom configuration: %+v", header)
	}
	if header.Description != "Requested for the embedded shop." || header.TicketNumber != "12345" {
		t.Errorf("Expected the description and the ticket number, got %+v", header)
	}
	if header.Created == nil || header.Modified == nil {
		t.Errorf("Expected the timestamps of the custom configuration, got %+v", header)
	}

	cipher := configurations[1]
	if cipher.ID != 4 || cipher.Type != CustomConfigurationTypeSSLCipher || cipher.Description != "" || cipher.TicketNumber != "" {
		t.Errorf("Unexpected custom configuration: %+v", cipher)
	}
}

// TestListCustomConfigurationsOfSubdomain checks that the name of the subdomain is passed
// as parameter and covers a subdomain without entries.
func TestListCustomConfigurationsOfSubdomain(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/custom-configurations": {Status: http.StatusOK, Body: customConfigurationListAnswer("", "0")},
	})

	configurations, err := api.ListCustomConfigurationsContext(context.Background(), 1, map[string]string{"subDomainName": "www.example.com"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if request := requests.last(t); request.Query.Get("subDomainName") != "www.example.com" || len(request.Query) != 1 {
		t.Errorf("Expected the parameter subDomainName only, got %v", request.Query)
	}
	if len(configurations) != 0 {
		t.Errorf("Expected no custom configurations, got %+v", configurations)
	}
}

// TestListCustomConfigurationsUnknownSubdomain covers a subdomain the domain does not have:
// the API answers it with status 403 and a violation, both reach the caller as an APIError.
func TestListCustomConfigurationsUnknownSubdomain(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/custom-configurations": {Status: http.StatusForbidden, Body: `{"error": true, "violationList": [{"message": "The entity does not exist."}], "warningList": [], "data": []}`},
	})

	configurations, err := api.ListCustomConfigurationsContext(context.Background(), 1, map[string]string{"subDomainName": "missing.example.com"})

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
	if configurations != nil {
		t.Errorf("Expected no custom configurations, got %+v", configurations)
	}
}

// TestGetCustomConfiguration checks the route and the decoding of a single entry.
func TestGetCustomConfiguration(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/custom-configurations/3": {
			Status: http.StatusOK,
			Body:   `{"error": false, "violationList": [], "warningList": [], "data": [` + customConfigurationHeaderJSON + `]}`,
		},
	})

	configuration, err := api.GetCustomConfigurationContext(context.Background(), 1, 3)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if request := requests.last(t); len(request.Body) != 0 || len(request.Query) != 0 {
		t.Errorf("Expected a request without body and parameters, got body %q and parameters %v", request.Body, request.Query)
	}

	if configuration.ID != 3 || configuration.Type != CustomConfigurationTypeHeader || configuration.Name != "X-Frame-Options" || configuration.Value != "SAMEORIGIN" || configuration.TicketNumber != "12345" {
		t.Errorf("Unexpected custom configuration: %+v", configuration)
	}
}

// TestGetCustomConfigurationNotFound covers an entry of another domain: the API answers it
// with status 403 and a violation, both reach the caller as an APIError.
func TestGetCustomConfigurationNotFound(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/custom-configurations/3": {Status: http.StatusForbidden, Body: `{"error": true, "violationList": [{"message": "The entity does not exist."}], "warningList": [], "data": []}`},
	})

	configuration, err := api.GetCustomConfigurationContext(context.Background(), 1, 3)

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
	if request := requests.last(t); request.Method != http.MethodGet || request.Path != "/domain/1/custom-configurations/3" {
		t.Errorf("Expected GET /domain/1/custom-configurations/3, got %s %s", request.Method, request.Path)
	}
	if configuration != nil {
		t.Errorf("Expected no custom configuration, got %+v", configuration)
	}
}

// TestCustomConfigurationGuards covers the calls without their operation in the method table
// and with a decoder that returns another type.
func TestCustomConfigurationGuards(t *testing.T) {
	checkCallGuards(t, []testGuardedCall{
		{
			Operation: "listCustomConfigurations",
			Route:     "GET /domain/1/custom-configurations",
			Call: func(api *API) (any, error) {
				return api.ListCustomConfigurationsContext(context.Background(), 1, nil)
			},
		},
		{
			Operation: "getCustomConfiguration",
			Route:     "GET /domain/1/custom-configurations/3",
			Call: func(api *API) (any, error) {
				return api.GetCustomConfigurationContext(context.Background(), 1, 3)
			},
		},
	})
}
