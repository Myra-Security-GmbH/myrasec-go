package myrasec

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/Myra-Security-GmbH/signature"
)

// The answer of an import without a refused line: an envelope without an object.
const ipFilterImportDone = `{"error": false, "violationList": [], "warningList": [], "data": []}`

func TestExportIPFilters(t *testing.T) {
	csv := "IP,Expires on,Comments\n" +
		"192.0.2.0/24,2026-12-31T00:00:00+01:00,office, second floor\n" +
		"198.51.100.7/32,,\n"

	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/ip-filters/www.example.com/export": {Status: http.StatusOK, Body: csv},
	})

	got, err := api.ExportIPFiltersContext(context.Background(), 1, "www.example.com", "BLACKLIST")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if got != csv {
		t.Errorf("Expected the file unchanged:\n%q\ngot:\n%q", csv, got)
	}

	request := requests.last(t)
	if len(request.Query) != 1 || request.Query.Get("type") != "BLACKLIST" {
		t.Errorf("Expected the query type=BLACKLIST, got %v", request.Query)
	}
}

// TestExportIPFiltersOfAllTypes checks that an empty type is not sent: the API exports the
// filters of all types then.
func TestExportIPFiltersOfAllTypes(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/ip-filters/www.example.com/export": {Status: http.StatusOK, Body: "IP,Expires on,Comments\n"},
	})

	got, err := api.ExportIPFiltersContext(context.Background(), 1, "www.example.com", "")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if got != "IP,Expires on,Comments\n" {
		t.Errorf("Expected the line with the column names only, got %q", got)
	}
	if query := requests.last(t).Query; len(query) != 0 {
		t.Errorf("Expected no query, got %v", query)
	}
}

// TestExportIPFiltersDenied covers a user without the permission to read the IP filters of
// the subdomain: the API answers 403 without a body.
func TestExportIPFiltersDenied(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/ip-filters/www.example.com/export": {Status: http.StatusForbidden},
	})

	got, err := api.ExportIPFiltersContext(context.Background(), 1, "www.example.com", "BLACKLIST")

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("Expected status %d, got %d", http.StatusForbidden, apiErr.StatusCode)
	}
	if got != "" {
		t.Errorf("Expected no file, got %q", got)
	}
}

func TestImportIPFilters(t *testing.T) {
	csv := "192.0.2.0/24,2026-12-31 00:00:00,office, second floor\n" +
		"198.51.100.7\n"

	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/ip-filters/www.example.com/import": {Status: http.StatusCreated, Body: ipFilterImportDone},
	})

	if err := api.ImportIPFiltersContext(context.Background(), 1, "www.example.com", "BLACKLIST", csv); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	request := requests.last(t)
	if len(request.Query) != 1 || request.Query.Get("type") != "BLACKLIST" {
		t.Errorf("Expected the query type=BLACKLIST, got %v", request.Query)
	}
	if body := string(request.Body); body != csv {
		t.Errorf("Expected the CSV unchanged as request body:\n%q\ngot:\n%q", csv, body)
	}
}

// TestIPFilterImportExportUnknownType covers a type the API does not know. The API does not
// refuse it: the export returns the filters of all types and the import changes existing
// filters of any type. Both functions have to fail before they send a request. The API
// compares the type as it is, so another spelling of a known type is unknown as well.
func TestIPFilterImportExportUnknownType(t *testing.T) {
	for _, filterType := range []string{"blacklist", "Whitelist", "BLOCK", "BLACKLIST ", "BLACKLIST&page=2", "WHITELIST,BLACKLIST"} {
		t.Run(filterType, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				"GET /domain/1/ip-filters/www.example.com/export":  {Status: http.StatusOK, Body: "IP,Expires on,Comments\n"},
				"POST /domain/1/ip-filters/www.example.com/import": {Status: http.StatusCreated, Body: ipFilterImportDone},
			})

			if err := api.ImportIPFiltersContext(context.Background(), 1, "www.example.com", filterType, "192.0.2.1\n"); err == nil {
				t.Error("Expected an error for the import")
			}
			if csv, err := api.ExportIPFiltersContext(context.Background(), 1, "www.example.com", filterType); err == nil {
				t.Errorf("Expected an error for the export, got the file %q", csv)
			}
			if sent := requests.all(); len(sent) != 0 {
				t.Errorf("Expected no request, got %d", len(sent))
			}
		})
	}
}

// TestIPFilterImportExportTypes checks that every type the API knows is sent as it is, the
// other names of the three types included.
func TestIPFilterImportExportTypes(t *testing.T) {
	for _, filterType := range []string{"WHITELIST", "BLACKLIST", "WHITELIST_REQUEST_LIMITER", "ALLOWLIST", "BLOCKLIST", "ALLOWLIST_REQUEST_LIMITER"} {
		t.Run(filterType, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				"GET /domain/1/ip-filters/www.example.com/export":  {Status: http.StatusOK, Body: "IP,Expires on,Comments\n"},
				"POST /domain/1/ip-filters/www.example.com/import": {Status: http.StatusCreated, Body: ipFilterImportDone},
			})

			if err := api.ImportIPFiltersContext(context.Background(), 1, "www.example.com", filterType, "192.0.2.1\n"); err != nil {
				t.Fatalf("Expected no error for the import, got %v", err)
			}
			if _, err := api.ExportIPFiltersContext(context.Background(), 1, "www.example.com", filterType); err != nil {
				t.Fatalf("Expected no error for the export, got %v", err)
			}

			sent := requests.all()
			if len(sent) != 2 {
				t.Fatalf("Expected 2 requests, got %d", len(sent))
			}
			for _, request := range sent {
				if len(request.Query) != 1 || request.Query.Get("type") != filterType {
					t.Errorf("Expected the query type=%s for %s %s, got %v", filterType, request.Method, request.Path, request.Query)
				}
			}
		})
	}
}

func TestImportIPFiltersWithoutType(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/ip-filters/www.example.com/import": {Status: http.StatusCreated, Body: ipFilterImportDone},
	})

	err := api.ImportIPFiltersContext(context.Background(), 1, "www.example.com", "", "192.0.2.1\n")
	if err == nil {
		t.Fatal("Expected an error for an import without a type")
	}
	if sent := requests.all(); len(sent) != 0 {
		t.Errorf("Expected no request, got %d", len(sent))
	}
}

// TestImportIPFiltersRefusedLines covers the lines the API does not import. It answers 201
// in every case and has imported the other lines: a line without a valid address comes back
// as a violation without the error flag, an entry that fails the validation sets the flag.
// One refused entry can come back with more than one violation.
func TestImportIPFiltersRefusedLines(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []Violation
	}{
		{
			name: "no valid address",
			body: `{"error": false, "violationList": [{"message": "Please enter a valid IP-Range", "propertyPath": "value"}], "warningList": [], "data": []}`,
			want: []Violation{{Path: "value", Message: "Please enter a valid IP-Range"}},
		},
		{
			name: "entry overlaps another filter",
			body: `{"error": true, "violationList": [{"message": "The IP values are not consistent", "propertyPath": "value"}], "warningList": [], "data": []}`,
			want: []Violation{{Path: "value", Message: "The IP values are not consistent"}},
		},
		{
			name: "two violations for one entry",
			body: `{"error": true, "violationList": [{"message": "The IP is not unique", "propertyPath": "value"}, {"message": "The IP values are not consistent", "propertyPath": "value"}], "warningList": [], "data": []}`,
			want: []Violation{
				{Path: "value", Message: "The IP is not unique"},
				{Path: "value", Message: "The IP values are not consistent"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"POST /domain/1/ip-filters/www.example.com/import": {Status: http.StatusCreated, Body: tt.body},
			})

			err := api.ImportIPFiltersContext(context.Background(), 1, "www.example.com", "BLACKLIST", "IP,Expires on,Comments\n192.0.2.1\n")

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("Expected an *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != http.StatusCreated {
				t.Errorf("Expected status %d, got %d", http.StatusCreated, apiErr.StatusCode)
			}
			got := make([]Violation, 0, len(apiErr.Violations))
			for _, violation := range apiErr.Violations {
				got = append(got, *violation)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Expected the violations %v, got %v", tt.want, got)
			}
			for _, violation := range tt.want {
				if !strings.Contains(err.Error(), violation.Message) {
					t.Errorf("Expected the error text to name the reason %q, got %q", violation.Message, err.Error())
				}
			}
		})
	}
}

// TestImportIPFiltersDenied covers a user without the permission to create IP filters for
// the subdomain: the API answers 403 without a body.
func TestImportIPFiltersDenied(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/ip-filters/www.example.com/import": {Status: http.StatusForbidden},
	})

	err := api.ImportIPFiltersContext(context.Background(), 1, "www.example.com", "BLACKLIST", "192.0.2.1\n")

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Expected an *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden || len(apiErr.Violations) != 0 {
		t.Errorf("Expected status %d without violations, got %v", http.StatusForbidden, apiErr)
	}
}

// TestImportIPFiltersSignedRequest checks the import with an API key: the body is CSV, but
// the request has to keep the JSON content type, the only one the request signature is
// calculated with. The API refuses a request whose content type differs from the signed one.
// The signature has to cover the request as it arrives: the path with the type in the query
// and the CSV body.
func TestImportIPFiltersSignedRequest(t *testing.T) {
	csv := "192.0.2.0/24,,office\n"

	var contentTypes []string
	var authorization, expected, body, requestURI string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		contentTypes = r.Header.Values("Content-Type")
		authorization = r.Header.Get("Authorization")
		requestURI = r.URL.RequestURI()

		// The signature the API calculates for the request it received.
		received, err := http.NewRequestWithContext(r.Context(), r.Method, requestURI, bytes.NewReader(raw))
		if err == nil {
			var sig string
			if sig, err = signature.New("secret", "key", received).Signature(r.Header.Get("Date")); err == nil {
				expected = "MYRA key:" + sig
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(ipFilterImportDone))
	}))
	t.Cleanup(server.Close)

	api, err := New("key", "secret")
	if err != nil {
		t.Fatalf("Unexpected error creating the API client: %v", err)
	}
	api.BaseURL = server.URL + "/%s"

	if err := api.ImportIPFiltersContext(context.Background(), 1, "www.example.com", "BLACKLIST", csv); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if requestURI != "/domain/1/ip-filters/www.example.com/import?type=BLACKLIST" {
		t.Errorf("Expected the type in the query of the request, got %q", requestURI)
	}
	if expected == "" || authorization != expected {
		t.Errorf("Expected the signature of the received request %q, got the authorization %q", expected, authorization)
	}
	if len(contentTypes) == 0 {
		t.Fatal("Expected a content type")
	}
	for _, contentType := range contentTypes {
		if contentType != "application/json" {
			t.Errorf("Expected the content type application/json only, got %v", contentTypes)
		}
	}
	if body != csv {
		t.Errorf("Expected the CSV unchanged as request body, got %q", body)
	}
}
