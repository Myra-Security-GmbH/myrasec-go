package myrasec

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

// TestListTagsBySubDomainName checks the route, the parameters and the decoding of the tags of
// one subdomain.
func TestListTagsBySubDomainName(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /tags/www.example.com": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 2, "pageSize": 100, "data": [
			{"id": 3, "created": "2026-01-10T09:00:00+0100", "modified": "2026-01-10T09:00:00+0100", "name": "shop rules", "type": "WAF", "global": false, "organization": 7, "sort": 2},
			{"id": 5, "created": "2026-02-01T12:30:00+0100", "modified": "2026-03-04T08:15:00+0100", "name": "api rules", "type": "WAF", "global": false, "organization": 7, "sort": 4}
		]}`},
	})

	tags, err := api.ListTagsBySubDomainNameContext(context.Background(), "www.example.com", map[string]string{"type": "WAF", "pageSize": "100"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	request := requests.last(t)
	if request.Path != "/tags/www.example.com" {
		t.Errorf("Expected the request path [/tags/www.example.com], got [%s]", request.Path)
	}
	if len(request.Query) != 2 || request.Query.Get("type") != "WAF" || request.Query.Get("pageSize") != "100" {
		t.Errorf("Expected the parameters type=WAF and pageSize=100, got %v", request.Query)
	}

	if len(tags) != 2 {
		t.Fatalf("Expected 2 tags, got %d", len(tags))
	}
	if tags[0].ID != 3 || tags[0].Name != "shop rules" || tags[0].Type != "WAF" || tags[0].Sort != 2 || tags[0].Global {
		t.Errorf("Unexpected first tag: %+v", tags[0])
	}
	if tags[0].Modified == nil || tags[0].Created == nil {
		t.Errorf("Expected the timestamps of the first tag, got %+v", tags[0])
	}
	if tags[1].ID != 5 || tags[1].Name != "api rules" || tags[1].Sort != 4 {
		t.Errorf("Unexpected second tag: %+v", tags[1])
	}
}

// TestListTagsBySubDomainNameWithoutParameters checks a call without parameters and a
// subdomain without tags.
func TestListTagsBySubDomainNameWithoutParameters(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /tags/www.example.com": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 0, "pageSize": 50, "data": []}`},
	})

	tags, err := api.ListTagsBySubDomainNameContext(context.Background(), "www.example.com", nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(tags) != 0 {
		t.Errorf("Expected no tags, got %v", tags)
	}
	if query := requests.last(t).Query; len(query) != 0 {
		t.Errorf("Expected a request without parameters, got %v", query)
	}
}

// TestListTagsForDomain covers the tags that are assigned to a whole domain: the name of
// the subdomain is ALL-<domainId> then.
func TestListTagsForDomain(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /tags/ALL-1": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 1, "pageSize": 50, "data": [
			{"id": 9, "name": "cache defaults", "type": "CACHE", "global": false, "organization": 7, "sort": 0}
		]}`},
	})

	tags, err := api.ListTagsBySubDomainNameContext(context.Background(), "ALL-1", nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if path := requests.last(t).Path; path != "/tags/ALL-1" {
		t.Errorf("Expected the request path [/tags/ALL-1], got [%s]", path)
	}
	if len(tags) != 1 || tags[0].ID != 9 || tags[0].Type != "CACHE" {
		t.Errorf("Expected the tag 9 of the type CACHE, got %+v", tags)
	}
}

// TestListTagsBySubDomainNameGlobal checks that the parameter for the predefined global tags
// is sent as it is.
func TestListTagsBySubDomainNameGlobal(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /tags/www.example.com": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 1, "pageSize": 50, "data": [
			{"id": 2, "name": "bot protection", "type": "WAF", "global": true, "organization": 1, "sort": 1}
		]}`},
	})

	tags, err := api.ListTagsBySubDomainNameContext(context.Background(), "www.example.com", map[string]string{"global": "true"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if query := requests.last(t).Query; len(query) != 1 || query.Get("global") != "true" {
		t.Errorf("Expected the parameter global=true, got %v", query)
	}
	if len(tags) != 1 || !tags[0].Global {
		t.Errorf("Expected one global tag, got %+v", tags)
	}
}

// TestListTagsBySubDomainNameInvalidName covers the names the function refuses before it sends
// a request. The API reads a name of digits as the ID of a tag and answers with that single
// tag instead of a list.
func TestListTagsBySubDomainNameInvalidName(t *testing.T) {
	for _, name := range []string{"", "0", "42", "0042"} {
		t.Run("name "+name, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				"GET /tags/" + name: {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [{"id": 42, "name": "shop rules", "type": "WAF"}]}`},
			})

			tags, err := api.ListTagsBySubDomainNameContext(context.Background(), name, nil)
			if err == nil {
				t.Errorf("Expected an error, got the tags %v", tags)
			}
			if sent := requests.all(); len(sent) != 0 {
				t.Errorf("Expected no request, got %d", len(sent))
			}
		})
	}
}

// TestListTagsBySubDomainNameDenied covers a refused request: the status 403 without a body
// is returned as an APIError. A missing permission to read tags is not such a case, the API
// answers it with an empty list.
func TestListTagsBySubDomainNameDenied(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /tags/www.example.com": {Status: http.StatusForbidden},
	})

	tags, err := api.ListTagsBySubDomainNameContext(context.Background(), "www.example.com", nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("Expected status %d, got %d", http.StatusForbidden, apiErr.StatusCode)
	}
	if tags != nil {
		t.Errorf("Expected no tags, got %v", tags)
	}
}
