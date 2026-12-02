package myrasec

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestClearCacheBulk(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"PUT /domain/1/cache-clear": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"fqdn": "www.example.com", "resource": "/assets/*.js", "recursive": true, "bulk": ["/index.html", "/assets/*.css", "/assets/*.js"]}
		]}`},
	})

	paths := []string{"/index.html", "/assets/*.css", "/assets/*.js"}

	result, err := api.ClearCacheContext(context.Background(), &CacheClear{
		FQDN:      "www.example.com",
		Bulk:      paths,
		Recursive: true,
	}, 1)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	fields := requestBodyFields(t, requests.last(t))

	sent, ok := fields["bulk"].([]any)
	if !ok || len(sent) != len(paths) {
		t.Fatalf("Expected the request to send [%d] bulk entries but got [%v]", len(paths), fields["bulk"])
	}

	for i, path := range paths {
		if sent[i] != path {
			t.Errorf("Expected bulk entry [%d] to be [%s] but got [%v]", i, path, sent[i])
		}
	}

	if fields["fqdn"] != "www.example.com" {
		t.Errorf("Expected the request to send fqdn [%s] but got [%v]", "www.example.com", fields["fqdn"])
	}

	if fields["recursive"] != true {
		t.Errorf("Expected the request to send recursive [%t] but got [%v]", true, fields["recursive"])
	}

	if result == nil || len(*result) != 1 {
		t.Fatalf("Expected [%d] object in the answer but got [%v]", 1, result)
	}

	// The API names the last path only.
	answer := (*result)[0]
	if answer.Resource != "/assets/*.js" {
		t.Errorf("Expected Resource to be [%s] but got [%s]", "/assets/*.js", answer.Resource)
	}

	if len(answer.Bulk) != len(paths) {
		t.Errorf("Expected Bulk to hold [%d] entries but got [%d]", len(paths), len(answer.Bulk))
	}
}

func TestClearCacheWithoutBulk(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"PUT /domain/1/cache-clear": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [
			{"fqdn": "www.example.com", "resource": "/index.html", "recursive": false, "bulk": []}
		]}`},
	})

	result, err := api.ClearCacheContext(context.Background(), &CacheClear{
		FQDN:     "www.example.com",
		Resource: "/index.html",
	}, 1)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	fields := requestBodyFields(t, requests.last(t))
	if _, ok := fields["bulk"]; ok {
		t.Errorf("Expected the request not to send bulk but got [%v]", fields["bulk"])
	}

	if fields["resource"] != "/index.html" {
		t.Errorf("Expected the request to send resource [%s] but got [%v]", "/index.html", fields["resource"])
	}

	if result == nil || len(*result) != 1 {
		t.Fatalf("Expected [%d] object in the answer but got [%v]", 1, result)
	}

	if answer := (*result)[0]; answer.Resource != "/index.html" || len(answer.Bulk) != 0 {
		t.Errorf("Expected the answer to name [%s] without bulk entries but got [%s] [%v]", "/index.html", answer.Resource, answer.Bulk)
	}
}

func TestClearCacheBulkRefused(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"PUT /domain/1/cache-clear": {Status: http.StatusBadRequest, Body: `{"error": true, "violationList": [
			{"propertyPath": "bulk", "message": "Bulk size limit of 50 reached."}
		], "warningList": []}`},
	})

	paths := make([]string, 51)
	for i := range paths {
		paths[i] = "/index.html"
	}

	_, err := api.ClearCacheContext(context.Background(), &CacheClear{FQDN: "www.example.com", Bulk: paths}, 1)
	if err == nil {
		t.Fatal("Expected an error for a refused request")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError but got %T", err)
	}

	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code [%d] but got [%d]", http.StatusBadRequest, apiErr.StatusCode)
	}

	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "bulk" {
		t.Fatalf("Expected one violation at [%s] but got [%v]", "bulk", apiErr.Violations)
	}
}
