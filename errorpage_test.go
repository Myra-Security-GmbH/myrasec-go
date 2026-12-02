package myrasec

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGetErrorPage(t *testing.T) {
	api, err := setupPreCachedAPI(
		preCacheRequest(
			"https://apiv2.myracloud.com/domain/1/errorpages/1",
			`{"error": false, "pageSize": 10, "page": 1, "count": 1, "data": [
				{"id": 1, "errorCode": 500, "content": "<!DOCTYPE html><html><head><title>Error 500</title></head><body><h1>HTTP 500 error</h1></body></html>", "subDomainName": "www.example.com"}
			]}`,
			"getErrorPage",
		),
	)
	if err != nil {
		t.Error("Unexpected error")
	}

	page, err := api.GetErrorPage(1, 1)
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}

	if page.ID != 1 {
		t.Errorf("Expected to get ErrorPage with ID [%d] but got [%d]", 1, page.ID)
	}

	if page.ErrorCode != 500 {
		t.Errorf("Expected to get ErrorPage for ErrorCode [%d] but got [%d]", 500, page.ErrorCode)
	}

	if !strings.Contains(page.Content, "<h1>HTTP 500 error</h1>") {
		t.Errorf("Expected to have [\"%s\"] in the ErrorPage content but did not find it.", "<h1>HTTP 500 error</h1>")
	}
}

func TestListErrorPages(t *testing.T) {
	api, err := setupPreCachedAPI(
		preCacheRequest(
			"https://apiv2.myracloud.com/domain/1/errorpages?includeContent=true",
			`{"error": false, "pageSize": 10, "page": 1, "count": 2, "data": [
				{"id": 1, "errorCode": 500, "content": "<!DOCTYPE html><html><head><title>Error 500</title></head><body><h1>HTTP 500 error</h1></body></html>", "subDomainName": "www.example.com"},
				{"id": 2, "errorCode": 404, "content": "<!DOCTYPE html><html><head><title>Error 404</title></head><body><h1>HTTP 404 error</h1></body></html>", "subDomainName": "test.example.com"}
			]}`,
			"listErrorPages",
		),
	)
	if err != nil {
		t.Error("Unexpected error")
	}

	pages, err := api.ListErrorPages(1, map[string]string{"includeContent": "true"})
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}

	if len(pages) != 2 {
		t.Errorf("Expected to get [%d] error pages but got [%d]", 2, len(pages))
	}

	// Lock in the decode contract: each listed entry must carry its own HTML
	// content, not an empty string.
	expectedContent := map[int]string{
		1: "<h1>HTTP 500 error</h1>",
		2: "<h1>HTTP 404 error</h1>",
	}
	for _, page := range pages {
		want, ok := expectedContent[page.ID]
		if !ok {
			t.Errorf("Unexpected ErrorPage with ID [%d] in the list", page.ID)
			continue
		}
		if !strings.Contains(page.Content, want) {
			t.Errorf("Expected ErrorPage [%d] content to contain [\"%s\"] but got [\"%s\"]", page.ID, want, page.Content)
		}
	}
}

// TestCreateErrorPage verifies that the create response body is read back so the
// returned page carries the server-assigned id, created and modified instead of the
// zero values.
func TestCreateErrorPage(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/errorpages": {Status: http.StatusOK, Body: `{"error": false, "data": [
				{"id": 7, "errorCode": 404, "content": "<h1>HTTP 404 error</h1>", "subDomainName": "www.example.com", "created": "2025-01-09T16:31:13+0100", "modified": "2025-04-02T10:15:49+0200"}
			]}`},
	})

	page, err := api.CreateErrorPageContext(context.Background(), &ErrorPage{
		ErrorCode:     404,
		Content:       "<h1>HTTP 404 error</h1>",
		SubDomainName: "www.example.com",
	}, 1)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	// The save endpoint takes the page content and a subdomain/errorCode selection.
	if body := string(requests.last(t).Body); !strings.Contains(body, `"selection":{"www.example.com":{"404":true}}`) {
		t.Errorf("Expected the selection to be sent as request body but got [%s]", body)
	}

	if page.ID != 7 {
		t.Errorf("Expected to get ErrorPage with ID [%d] but got [%d]", 7, page.ID)
	}

	if page.Created == nil {
		t.Errorf("Expected the server-assigned Created timestamp to be copied onto the returned page but got nil")
	}

	if page.Modified == nil {
		t.Errorf("Expected the server-assigned Modified timestamp to be copied onto the returned page but got nil")
	}

	if page.ErrorCode != 404 {
		t.Errorf("Expected to get ErrorPage for ErrorCode [%d] but got [%d]", 404, page.ErrorCode)
	}

	if page.SubDomainName != "www.example.com" {
		t.Errorf("Expected to get ErrorPage for SubDomainName [%s] but got [%s]", "www.example.com", page.SubDomainName)
	}
}

// TestCreateErrorPageStatusCode413 confirms the 413 "Request Entity Too Large" status
// code is forwarded and read back unchanged, matching the documented valid-code list.
func TestCreateErrorPageStatusCode413(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/errorpages": {Status: http.StatusOK, Body: `{"error": false, "data": [
				{"id": 13, "errorCode": 413, "content": "<h1>HTTP 413 error</h1>", "subDomainName": "www.example.com", "created": "2025-01-09T16:31:13+0100", "modified": "2025-04-02T10:15:49+0200"}
			]}`},
	})

	page, err := api.CreateErrorPageContext(context.Background(), &ErrorPage{
		ErrorCode:     413,
		Content:       "<h1>HTTP 413 error</h1>",
		SubDomainName: "www.example.com",
	}, 1)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if page.ErrorCode != 413 {
		t.Errorf("Expected to get ErrorPage for ErrorCode [%d] but got [%d]", 413, page.ErrorCode)
	}

	if page.ID != 13 {
		t.Errorf("Expected to get ErrorPage with ID [%d] but got [%d]", 13, page.ID)
	}
}

// TestUpdateErrorPage mirrors TestCreateErrorPage for the update endpoint.
func TestUpdateErrorPage(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"POST /domain/1/errorpages": {Status: http.StatusOK, Body: `{"error": false, "data": [
				{"id": 9, "errorCode": 500, "content": "<h1>HTTP 500 error</h1>", "subDomainName": "www.example.com", "created": "2025-01-09T16:31:13+0100", "modified": "2025-04-02T10:15:49+0200"}
			]}`},
	})

	page, err := api.UpdateErrorPageContext(context.Background(), &ErrorPage{
		ErrorCode:     500,
		Content:       "<h1>HTTP 500 error</h1>",
		SubDomainName: "www.example.com",
	}, 1)
	if err != nil {
		t.Fatalf("Expected not to get an error but got [%s]", err.Error())
	}

	if page.ID != 9 {
		t.Errorf("Expected to get ErrorPage with ID [%d] but got [%d]", 9, page.ID)
	}

	if page.Modified == nil {
		t.Errorf("Expected the server-assigned Modified timestamp to be copied onto the returned page but got nil")
	}
}

// TestDecodeErrorPageResponse exercises the decoder directly, including the
// backward-compatibility fallback for a server without the companion change, which
// answers with an empty data array.
func TestDecodeErrorPageResponse(t *testing.T) {
	definition := APIMethod{Result: ErrorPage{}}

	// Populated data envelope: the first element is decoded into an *ErrorPage.
	populated := http.Response{
		Body: io.NopCloser(bytes.NewBufferString(`{"error": false, "data": [{"id": 7, "errorCode": 404, "subDomainName": "www.example.com"}]}`)),
	}
	res, err := decodeErrorPageResponse(&populated, definition)
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}
	page, ok := res.(*ErrorPage)
	if !ok || page == nil {
		t.Fatalf("Expected a non-nil *ErrorPage but got [%T]", res)
	}
	if page.ID != 7 {
		t.Errorf("Expected decoded ErrorPage ID [%d] but got [%d]", 7, page.ID)
	}

	// Empty data array (server without the companion change): the decoder returns nil
	// so the caller falls back to the object it sent.
	empty := http.Response{
		Body: io.NopCloser(bytes.NewBufferString(`{"error": false, "data": []}`)),
	}
	res, err = decodeErrorPageResponse(&empty, definition)
	if err != nil {
		t.Errorf("Expected not to get an error but got [%s]", err.Error())
	}
	if res != nil {
		t.Errorf("Expected a nil result for an empty data envelope but got [%T]", res)
	}
}

// TestListErrorPagesGrouped checks the route, the passed parameters and the decoding of the
// error pages by subdomain. The API sends the entries of this list without their content.
func TestListErrorPagesGrouped(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/errorpages-grouped": {
			Status: http.StatusOK,
			Body: `{"error": false, "violationList": [], "warningList": [], "page": 2, "count": 12, "pageSize": 10, "data": {
				"shop.example.com": [
					{"id": 3, "created": "2026-01-10T09:00:00+0100", "modified": "2026-01-10T09:00:00+0100", "errorCode": 500, "content": "", "subDomainName": "shop.example.com"},
					{"id": 4, "created": "2026-01-10T09:05:00+0100", "modified": "2026-01-10T09:05:00+0100", "errorCode": 9999, "content": "", "subDomainName": "shop.example.com"}
				],
				"www.example.com": [
					{"id": 7, "created": "2026-02-01T12:30:00+0100", "modified": "2026-02-01T12:30:00+0100", "errorCode": 404, "content": "", "subDomainName": "www.example.com"}
				]
			}}`,
		},
	})

	params := map[string]string{"search": "example", "sort": "subDomainName:asc", "page": "2", "pageSize": "10"}

	pages, err := api.ListErrorPagesGroupedContext(context.Background(), 1, params)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	request := requests.last(t)
	for name, value := range params {
		if request.Query.Get(name) != value {
			t.Errorf("Expected the parameter %s with the value %q, got %q", name, value, request.Query.Get(name))
		}
	}

	if len(pages) != 2 {
		t.Fatalf("Expected the error pages of 2 subdomains, got %d: %+v", len(pages), pages)
	}

	shop := pages["shop.example.com"]
	if len(shop) != 2 || shop[0].ID != 3 || shop[0].ErrorCode != 500 || shop[1].ID != 4 || shop[1].ErrorCode != 9999 {
		t.Errorf("Unexpected error pages of shop.example.com: %+v", shop)
	}

	www := pages["www.example.com"]
	if len(www) != 1 || www[0].ID != 7 || www[0].ErrorCode != 404 || www[0].SubDomainName != "www.example.com" {
		t.Fatalf("Unexpected error pages of www.example.com: %+v", www)
	}
	if www[0].Content != "" || www[0].Created == nil || www[0].Modified == nil {
		t.Errorf("Expected an error page with timestamps and without content, got %+v", www[0])
	}
}

// TestListErrorPagesGroupedEmpty covers a domain without error pages: the API then sends an
// empty list where it sends an object otherwise. An answer that omits "data" is read the
// same way.
func TestListErrorPagesGroupedEmpty(t *testing.T) {
	for name, data := range map[string]string{
		"empty list":   `, "data": []`,
		"empty object": `, "data": {}`,
		"null":         `, "data": null`,
		"no data":      ``,
	} {
		t.Run(name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"GET /domain/1/errorpages-grouped": {
					Status: http.StatusOK,
					Body:   `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 0, "pageSize": 50` + data + `}`,
				},
			})

			pages, err := api.ListErrorPagesGroupedContext(context.Background(), 1, nil)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if pages == nil || len(pages) != 0 {
				t.Errorf("Expected an empty map, got %#v", pages)
			}
		})
	}
}

// TestListErrorPagesGroupedRejectsUngroupedList makes sure that a filled list is reported
// instead of being dropped: only an empty one stands for "no error pages".
func TestListErrorPagesGroupedRejectsUngroupedList(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/errorpages-grouped": {
			Status: http.StatusOK,
			Body:   `{"error": false, "violationList": [], "warningList": [], "data": [{"id": 3, "errorCode": 500, "subDomainName": "shop.example.com"}]}`,
		},
	})

	pages, err := api.ListErrorPagesGroupedContext(context.Background(), 1, nil)
	if err == nil {
		t.Fatalf("Expected an error, got %+v", pages)
	}
	if pages != nil {
		t.Errorf("Expected no error pages, got %+v", pages)
	}
}

// TestListErrorPagesGroupedErrors covers the two ways the API reports a failure: a status
// outside of the accepted ones and an answer that is flagged as error. Such an answer keeps
// its violations and its error message.
func TestListErrorPagesGroupedErrors(t *testing.T) {
	t.Run("denied", func(t *testing.T) {
		api, _ := newTestAPI(t, map[string]testResponse{
			"GET /domain/1/errorpages-grouped": {Status: http.StatusForbidden, Body: ""},
		})

		pages, err := api.ListErrorPagesGroupedContext(context.Background(), 1, nil)

		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("Expected an *APIError, got %T: %v", err, err)
		}
		if apiErr.StatusCode != http.StatusForbidden {
			t.Errorf("Expected status %d, got %d", http.StatusForbidden, apiErr.StatusCode)
		}
		if pages != nil {
			t.Errorf("Expected no error pages, got %+v", pages)
		}
	})

	t.Run("flagged as error", func(t *testing.T) {
		api, _ := newTestAPI(t, map[string]testResponse{
			"GET /domain/1/errorpages-grouped": {
				Status: http.StatusOK,
				Body:   `{"error": true, "violationList": [{"propertyPath": "sort", "message": "The value is not valid."}], "warningList": [], "data": []}`,
			},
		})

		pages, err := api.ListErrorPagesGroupedContext(context.Background(), 1, nil)

		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("Expected an *APIError, got %T: %v", err, err)
		}
		if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "sort" || apiErr.Violations[0].Message != "The value is not valid." {
			t.Errorf("Expected the violation of the answer, got %v", apiErr)
		}
		if pages != nil {
			t.Errorf("Expected no error pages, got %+v", pages)
		}
	})

	t.Run("flagged as error with a message", func(t *testing.T) {
		api, _ := newTestAPI(t, map[string]testResponse{
			"GET /domain/1/errorpages-grouped": {
				Status: http.StatusOK,
				Body:   `{"error": true, "errorMessage": "The error pages could not be read.", "violationList": [], "warningList": [], "data": []}`,
			},
		})

		pages, err := api.ListErrorPagesGroupedContext(context.Background(), 1, nil)

		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("Expected an *APIError, got %T: %v", err, err)
		}
		if apiErr.ErrorMessage != "The error pages could not be read." || len(apiErr.Violations) != 0 {
			t.Errorf("Expected the error message of the answer and no violation, got %q and %+v", apiErr.ErrorMessage, apiErr.Violations)
		}
		if pages != nil {
			t.Errorf("Expected no error pages, got %+v", pages)
		}
	})
}

// TestListErrorPagesGroupedMalformed covers answers the decoder cannot read: they are
// reported as an error instead of an empty result.
func TestListErrorPagesGroupedMalformed(t *testing.T) {
	for name, body := range map[string]string{
		"no JSON":              `<html>Bad Gateway</html>`,
		"cut answer":           `{"error": false, "data": {"www.example.com": [{"id": 3`,
		"object of no lists":   `{"error": false, "violationList": [], "warningList": [], "data": {"www.example.com": "none"}}`,
		"neither list nor map": `{"error": false, "violationList": [], "warningList": [], "data": "none"}`,
	} {
		t.Run(name, func(t *testing.T) {
			api, _ := newTestAPI(t, map[string]testResponse{
				"GET /domain/1/errorpages-grouped": {Status: http.StatusOK, Body: body},
			})

			pages, err := api.ListErrorPagesGroupedContext(context.Background(), 1, nil)
			if err == nil {
				t.Fatalf("Expected an error, got %+v", pages)
			}
			if pages != nil {
				t.Errorf("Expected no error pages, got %+v", pages)
			}
		})
	}
}

// TestListErrorPagesGroupedCached makes sure that a caller cannot change what the cache
// holds or what another caller got: every call returns a copy of its own, down to the lists
// and the timestamps of the error pages.
func TestListErrorPagesGroupedCached(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /domain/1/errorpages-grouped": {
			Status: http.StatusOK,
			Body:   `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 1, "pageSize": 50, "data": {"www.example.com": [{"id": 3, "created": "2026-01-10T09:00:00+0100", "modified": "2026-02-01T12:30:00+0100", "errorCode": 500, "content": "", "subDomainName": "www.example.com"}]}}`,
		},
	})
	api.EnableCaching()

	// The first call fills the cache, the second one is answered from it. Both results are
	// handed out before one of them is changed.
	first, err := api.ListErrorPagesGroupedContext(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	before, err := api.ListErrorPagesGroupedContext(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(first["www.example.com"]) != 1 || first["www.example.com"][0].Created == nil || first["www.example.com"][0].Modified == nil {
		t.Fatalf("Expected an error page with timestamps, got %+v", first)
	}

	// Change everything a caller can reach: an error page, its timestamps and the map.
	changed := &first["www.example.com"][0]
	changed.Content = "<h1>Changed</h1>"
	changed.Created.Time = changed.Created.AddDate(1, 0, 0)
	changed.Modified.Time = changed.Modified.AddDate(1, 0, 0)

	delete(first, "www.example.com")
	first["shop.example.com"] = []ErrorPage{{ID: 9}}

	after, err := api.ListErrorPagesGroupedContext(context.Background(), 1, nil)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(requests.all()) != 1 {
		t.Fatalf("Expected the second and the third call to be answered from the cache, got %d requests", len(requests.all()))
	}

	for name, pages := range map[string]map[string][]ErrorPage{"before": before, "after": after} {
		if len(pages) != 1 || len(pages["www.example.com"]) != 1 {
			t.Errorf("Expected the answer of the API in the result from %s the change, got %+v", name, pages)
			continue
		}

		page := pages["www.example.com"][0]
		if page.ID != 3 || page.Content != "" {
			t.Errorf("Expected the error page of the API in the result from %s the change, got %+v", name, page)
		}
		if page.Created == nil || page.Created.Format("2006-01-02 15:04:05") != "2026-01-10 09:00:00" {
			t.Errorf("Expected the creation date of the API in the result from %s the change, got %v", name, page.Created)
		}
		if page.Modified == nil || page.Modified.Format("2006-01-02 15:04:05") != "2026-02-01 12:30:00" {
			t.Errorf("Expected the modification date of the API in the result from %s the change, got %v", name, page.Modified)
		}
	}
}

// TestListErrorPagesGroupedGuards covers the call without its operation in the method table
// and with a decoder that returns another type.
func TestListErrorPagesGroupedGuards(t *testing.T) {
	checkCallGuards(t, []testGuardedCall{
		{
			Operation: "listErrorPagesGrouped",
			Route:     "GET /domain/1/errorpages-grouped",
			Call: func(api *API) (any, error) {
				return api.ListErrorPagesGroupedContext(context.Background(), 1, nil)
			},
		},
	})
}
