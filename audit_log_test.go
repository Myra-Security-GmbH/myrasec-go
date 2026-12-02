package myrasec

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

const auditLogEventsBody = `{
	"error": false,
	"violationList": [],
	"warningList": [],
	"data": [
		{
			"id": "4711-DnsRecord-23",
			"created": "2026-01-10T09:00:00+0100",
			"username": "jane.doe",
			"displayName": "J. Doe",
			"actorType": "user",
			"action": "modify",
			"tableName": "DnsRecord",
			"category": "domain_dns",
			"domainName": "example.com",
			"subDomainName": "www.example.com",
			"allSubDomains": false,
			"identPath": {"D": "example.com[ID=1]", "S": "A:www.example.com.[192.0.2.1][ID=23]"},
			"changes": [
				{"fieldName": "value", "valueFrom": "192.0.2.1", "valueTo": "192.0.2.2"},
				{"fieldName": "comment", "valueTo": "moved"}
			]
		},
		{
			"id": "4712-CacheSetting-5",
			"created": "2026-01-10T09:05:00+0100",
			"username": "Myra Support (admin mode)",
			"displayName": "Myra Support (admin mode)",
			"actorType": "agent",
			"action": "create",
			"tableName": "CacheSetting",
			"category": "cdn_security",
			"domainName": "example.com",
			"allSubDomains": true,
			"identPath": {"D": "example.com[ID=1]", "S": "ALL-1."},
			"changes": [
				{"fieldName": "path", "valueTo": "/assets"}
			]
		},
		{
			"id": "4713-User-7",
			"created": "2026-01-10T09:10:00+0100",
			"username": "jane.doe",
			"displayName": "J. Doe",
			"actorType": "user",
			"action": "login",
			"tableName": "User",
			"category": "users_access",
			"allSubDomains": false,
			"identPath": {},
			"changes": []
		}
	],
	"page": 2,
	"count": 53,
	"pageSize": 50
}`

func TestListAuditLogEvents(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs": {Status: http.StatusOK, Body: auditLogEventsBody},
	})

	events, err := api.ListAuditLogEventsContext(context.Background(), map[string]string{
		"dateFrom":   "2026-01-01",
		"dateTo":     "2026-01-10T12:00:00+01:00",
		"actions":    AuditLogActionCreate + "," + AuditLogActionModify + "," + AuditLogActionLogin,
		"categories": AuditLogCategoryDomainDNS,
		"sort":       "created:asc",
		"page":       "2",
	})
	if err != nil {
		t.Fatalf("ListAuditLogEventsContext: %v", err)
	}

	request := requests.last(t)
	for name, expected := range map[string]string{
		"dateFrom":   "2026-01-01",
		"dateTo":     "2026-01-10T12:00:00+01:00",
		"actions":    "create,modify,login",
		"categories": "domain_dns",
		"sort":       "created:asc",
		"page":       "2",
	} {
		if got := request.Query.Get(name); got != expected {
			t.Errorf("expected the query parameter %s to be %q, got %q", name, expected, got)
		}
	}

	if len(events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(events))
	}

	modified := events[0]
	if modified.ID != "4711-DnsRecord-23" || modified.Username != "jane.doe" || modified.DisplayName != "J. Doe" {
		t.Errorf("unexpected event: %+v", modified)
	}
	if modified.ActorType != AuditLogActorTypeUser || modified.Action != AuditLogActionModify || modified.Category != AuditLogCategoryDomainDNS {
		t.Errorf("unexpected actor type, action or category: %+v", modified)
	}
	if modified.TableName != "DnsRecord" || modified.DomainName != "example.com" || modified.SubDomainName != "www.example.com" || modified.AllSubDomains {
		t.Errorf("unexpected object of the event: %+v", modified)
	}
	if modified.Created == nil || modified.Created.Format("2006-01-02T15:04:05Z0700") != "2026-01-10T09:00:00+0100" {
		t.Errorf("unexpected created: %v", modified.Created)
	}
	if !reflect.DeepEqual(modified.IdentPath, map[string]string{"D": "example.com[ID=1]", "S": "A:www.example.com.[192.0.2.1][ID=23]"}) {
		t.Errorf("unexpected ident path: %v", modified.IdentPath)
	}
	expectedChanges := []AuditLogChange{
		{FieldName: "value", ValueFrom: "192.0.2.1", ValueTo: "192.0.2.2"},
		{FieldName: "comment", ValueTo: "moved"},
	}
	if !reflect.DeepEqual(modified.Changes, expectedChanges) {
		t.Errorf("unexpected changes: %+v", modified.Changes)
	}

	created := events[1]
	if created.ActorType != AuditLogActorTypeAgent || !created.AllSubDomains || created.SubDomainName != "" {
		t.Errorf("unexpected event for all subdomains: %+v", created)
	}

	login := events[2]
	if login.Action != AuditLogActionLogin || login.DomainName != "" || len(login.IdentPath) != 0 || len(login.Changes) != 0 {
		t.Errorf("unexpected login event: %+v", login)
	}
}

func TestListAuditLogEventsWithoutParams(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [], "page": 1, "count": 0, "pageSize": 50}`},
	})

	events, err := api.ListAuditLogEventsContext(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListAuditLogEventsContext: %v", err)
	}

	if len(events) != 0 {
		t.Errorf("expected no events, got %d", len(events))
	}

	if query := requests.last(t).Query; len(query) != 0 {
		t.Errorf("expected a request without query parameters, got %v", query)
	}
}

func TestListAuditLogEventsRefusedParams(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs": {Status: http.StatusBadRequest, Body: `{
			"error": true,
			"violationList": [{"propertypath": "dateFrom", "message": "The date range must not be longer than 31 days."}],
			"warningList": [],
			"data": []
		}`},
	})

	_, err := api.ListAuditLogEventsContext(context.Background(), map[string]string{"dateFrom": "2025-01-01", "dateTo": "2026-01-01"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected an APIError, got %v", err)
	}

	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("expected the status code %d, got %d", http.StatusBadRequest, apiErr.StatusCode)
	}

	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "dateFrom" {
		t.Errorf("expected one violation at dateFrom, got %+v", apiErr.Violations)
	}
}

// The violation for an unknown sort attribute or direction has no path.
func TestListAuditLogEventsRefusedSort(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs": {Status: http.StatusBadRequest, Body: `{
			"error": true,
			"violationList": [{"message": "The sort attribute is not supported."}],
			"warningList": []
		}`},
	})

	_, err := api.ListAuditLogEventsContext(context.Background(), map[string]string{"sort": "id"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected an APIError, got %v", err)
	}

	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("expected the status code %d, got %d", http.StatusBadRequest, apiErr.StatusCode)
	}

	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "" || apiErr.Violations[0].Message == "" {
		t.Errorf("expected one violation without a path, got %+v", apiErr.Violations)
	}
}

func TestListAuditLogEventsDenied(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs": {Status: http.StatusForbidden, Body: ""},
	})

	_, err := api.ListAuditLogEventsContext(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected an APIError, got %v", err)
	}

	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("expected the status code %d, got %d", http.StatusForbidden, apiErr.StatusCode)
	}
}

func TestWithAuditLogPerformers(t *testing.T) {
	params := map[string]string{
		"dateFrom":      "2026-01-01",
		"performers":    "user:old",
		"performers[3]": "user:older",
	}

	result := WithAuditLogPerformers(params, "user:jane.doe", "agent:Example, Inc. Support (admin mode)")

	expected := map[string]string{
		"dateFrom":      "2026-01-01",
		"performers[0]": "user:jane.doe",
		"performers[1]": "agent:Example, Inc. Support (admin mode)",
	}
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}

	if len(params) != 3 || params["performers"] != "user:old" {
		t.Errorf("the passed params were changed: %v", params)
	}

	if cleared := WithAuditLogPerformers(params); !reflect.DeepEqual(cleared, map[string]string{"dateFrom": "2026-01-01"}) {
		t.Errorf("expected the performers filter to be removed, got %v", cleared)
	}

	if fromNil := WithAuditLogPerformers(nil, "user:jane.doe"); !reflect.DeepEqual(fromNil, map[string]string{"performers[0]": "user:jane.doe"}) {
		t.Errorf("unexpected result for nil params: %v", fromNil)
	}
}

func TestListAuditLogEventsOfPerformers(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": []}`},
	})

	params := WithAuditLogPerformers(map[string]string{"dateFrom": "2026-01-01"}, "user:jane.doe", "agent:Example, Inc. Support (admin mode)")

	if _, err := api.ListAuditLogEventsContext(context.Background(), params); err != nil {
		t.Fatalf("ListAuditLogEventsContext: %v", err)
	}

	query := requests.last(t).Query
	if got := query.Get("performers[0]"); got != "user:jane.doe" {
		t.Errorf("unexpected first performer: %q", got)
	}
	if got := query.Get("performers[1]"); got != "agent:Example, Inc. Support (admin mode)" {
		t.Errorf("unexpected second performer: %q", got)
	}
	if len(query) != 3 {
		t.Errorf("expected three query parameters, got %v", query)
	}
}

func TestListAuditLogUsers(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs/users": {Status: http.StatusOK, Body: `{
			"error": false,
			"violationList": [],
			"warningList": [],
			"data": [
				{"username": "jane.doe", "displayName": "J. Doe", "actorType": "user", "filterValue": "user:jane.doe"},
				{"username": "Myra Support (admin mode)", "displayName": "Myra Support (admin mode)", "actorType": "agent", "filterValue": "agent:Myra Support (admin mode)"}
			],
			"page": 1,
			"count": 2,
			"pageSize": 50
		}`},
	})

	users, err := api.ListAuditLogUsersContext(context.Background(), map[string]string{"search": "doe", "pageSize": "100"})
	if err != nil {
		t.Fatalf("ListAuditLogUsersContext: %v", err)
	}

	request := requests.last(t)
	if request.Query.Get("search") != "doe" || request.Query.Get("pageSize") != "100" {
		t.Errorf("unexpected query: %v", request.Query)
	}

	expected := []AuditLogUser{
		{Username: "jane.doe", DisplayName: "J. Doe", ActorType: AuditLogActorTypeUser, FilterValue: "user:jane.doe"},
		{Username: "Myra Support (admin mode)", DisplayName: "Myra Support (admin mode)", ActorType: AuditLogActorTypeAgent, FilterValue: "agent:Myra Support (admin mode)"},
	}
	if !reflect.DeepEqual(users, expected) {
		t.Errorf("expected %+v, got %+v", expected, users)
	}
}

func TestListAuditLogUsersRefusedParams(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs/users": {Status: http.StatusBadRequest, Body: `{
			"error": true,
			"violationList": [{"propertypath": "pageSize", "message": "The page size must not be greater than 500."}],
			"warningList": [],
			"data": []
		}`},
	})

	users, err := api.ListAuditLogUsersContext(context.Background(), map[string]string{"pageSize": "501"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected an APIError, got %v", err)
	}

	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("expected the status code %d, got %d", http.StatusBadRequest, apiErr.StatusCode)
	}

	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "pageSize" || apiErr.Violations[0].Message != "The page size must not be greater than 500." {
		t.Errorf("expected one violation at pageSize, got %+v", apiErr.Violations)
	}

	if users != nil {
		t.Errorf("expected no performers, got %+v", users)
	}
}

func TestExportAuditLog(t *testing.T) {
	file := "\xef\xbb\xbf" + `"Event ID","Date & Time",User,Username,"Actor type",Action,Category,Table,Domain,Subdomain,"All subdomains",Field,"Old value","New value"` + "\r\n" +
		`4711-DnsRecord-23,2026-01-10T08:00:00+0000,"J. Doe",jane.doe,user,modify,domain_dns,DnsRecord,example.com,www.example.com,false,value,192.0.2.1,192.0.2.2` + "\r\n"

	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs/export": {Status: http.StatusOK, Body: file},
	})

	params := map[string]string{"dateFrom": "2026-01-01", "dateTo": "2026-01-10", "format": "txt"}

	result, err := api.ExportAuditLogContext(context.Background(), AuditLogExportFormatCSV, params)
	if err != nil {
		t.Fatalf("ExportAuditLogContext: %v", err)
	}

	if result != file {
		t.Errorf("expected the file as the API sent it, got %q", result)
	}

	request := requests.last(t)
	if got := request.Query.Get("format"); got != "csv" {
		t.Errorf("expected the format csv, got %q", got)
	}
	if request.Query.Get("dateFrom") != "2026-01-01" || request.Query.Get("dateTo") != "2026-01-10" {
		t.Errorf("unexpected query: %v", request.Query)
	}

	if params["format"] != "txt" || len(params) != 3 {
		t.Errorf("the passed params were changed: %v", params)
	}
}

func TestExportAuditLogJSON(t *testing.T) {
	file := "[\n" +
		`{"id":"4711-DnsRecord-23","created":"2026-01-10T09:00:00+0100","username":"jane.doe","displayName":"J. Doe","actorType":"user","action":"modify","tableName":"DnsRecord","category":"domain_dns","domainName":"example.com","subDomainName":"www.example.com","allSubDomains":false,"identPath":{"D":"example.com[ID=1]"},"changes":[{"fieldName":"value","valueFrom":"192.0.2.1","valueTo":"192.0.2.2"}]}` + ",\n" +
		`{"id":"4713-User-7","created":"2026-01-10T09:10:00+0100","username":"jane.doe","displayName":"J. Doe","actorType":"user","action":"login","tableName":"User","category":"users_access","allSubDomains":false,"identPath":{},"changes":[]}` +
		"\n]\n"

	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs/export": {Status: http.StatusOK, Body: file},
	})

	result, err := api.ExportAuditLogContext(context.Background(), AuditLogExportFormatJSON, nil)
	if err != nil {
		t.Fatalf("ExportAuditLogContext: %v", err)
	}

	if query := requests.last(t).Query; len(query) != 1 || query.Get("format") != "json" {
		t.Errorf("expected the format as the only query parameter, got %v", query)
	}

	var events []AuditLogEvent
	if err := json.Unmarshal([]byte(result), &events); err != nil {
		t.Fatalf("the exported file does not decode into events: %v", err)
	}

	if len(events) != 2 || events[0].Changes[0].ValueTo != "192.0.2.2" || events[1].Action != AuditLogActionLogin {
		t.Errorf("unexpected events: %+v", events)
	}
}

func TestExportAuditLogRefusedFormat(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs/export": {Status: http.StatusBadRequest, Body: `{
			"error": true,
			"violationList": [{"propertypath": "format", "message": "The format is not supported."}],
			"warningList": [],
			"data": []
		}`},
	})

	file, err := api.ExportAuditLogContext(context.Background(), "pdf", nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected an APIError, got %v", err)
	}

	if apiErr.StatusCode != http.StatusBadRequest || len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "format" {
		t.Errorf("unexpected error: %+v", apiErr)
	}

	if file != "" {
		t.Errorf("expected no file, got %q", file)
	}
}

// An export without events is an empty list in the "json" format.
func TestExportAuditLogJSONWithoutEvents(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs/export": {Status: http.StatusOK, Body: "[\n]\n"},
	})

	result, err := api.ExportAuditLogContext(context.Background(), AuditLogExportFormatJSON, nil)
	if err != nil {
		t.Fatalf("ExportAuditLogContext: %v", err)
	}

	var events []AuditLogEvent
	if err := json.Unmarshal([]byte(result), &events); err != nil {
		t.Fatalf("the exported file does not decode into events: %v", err)
	}

	if len(events) != 0 {
		t.Errorf("expected no events, got %+v", events)
	}
}

// The API sends the file while it reads the events. A file it stopped writing arrives without
// an error: in the "json" format the end of the list is missing, so the file does not decode.
func TestExportAuditLogCutFile(t *testing.T) {
	file := "[\n" + `{"id":"4711-DnsRecord-23","action":"modify","tableName":"DnsRecord","allSubDomains":false,"identPath":{},"changes":[]}`

	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs/export": {Status: http.StatusOK, Body: file},
	})

	result, err := api.ExportAuditLogContext(context.Background(), AuditLogExportFormatJSON, nil)
	if err != nil {
		t.Fatalf("ExportAuditLogContext: %v", err)
	}

	if result != file {
		t.Errorf("expected the file as it was sent, got %q", result)
	}

	var events []AuditLogEvent
	if err := json.Unmarshal([]byte(result), &events); err == nil {
		t.Error("expected the cut file to fail to decode")
	}
}

func TestExportAuditLogFailed(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusInternalServerError} {
		api, _ := newTestAPI(t, map[string]testResponse{
			"GET /organization/audit-logs/export": {Status: status, Body: ""},
		})

		file, err := api.ExportAuditLogContext(context.Background(), AuditLogExportFormatCSV, nil)

		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("status %d: expected an APIError, got %v", status, err)
		}

		if apiErr.StatusCode != status {
			t.Errorf("expected the status code %d, got %d", status, apiErr.StatusCode)
		}

		if file != "" {
			t.Errorf("status %d: expected no file, got %q", status, file)
		}
	}
}

// An export always reaches the API: with caching enabled it is not answered from the response
// cache and the file is not stored in it. Other GET requests are cached as before.
func TestExportAuditLogIsNotCached(t *testing.T) {
	file := "[\n]\n"

	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /organization/audit-logs/export": {Status: http.StatusOK, Body: file},
		"GET /organization/audit-logs":        {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": []}`},
	})
	api.EnableCaching()

	params := map[string]string{"dateFrom": "2026-01-01", "dateTo": "2026-01-10"}

	for range 2 {
		result, err := api.ExportAuditLogContext(context.Background(), AuditLogExportFormatJSON, params)
		if err != nil || result != file {
			t.Fatalf("expected the exported file, got %q and [%v]", result, err)
		}
	}

	exports := requests.all()
	if len(exports) != 2 {
		t.Fatalf("expected both exports to reach the API, got %d requests", len(exports))
	}

	for _, export := range exports {
		if export.Path != "/organization/audit-logs/export" || !reflect.DeepEqual(export.Query, exports[0].Query) {
			t.Errorf("expected two exports with the same parameters, got %+v", exports)
		}
	}

	if len(api.cache) != 0 {
		t.Errorf("expected the file to stay out of the cache, got %d entries", len(api.cache))
	}

	for range 2 {
		if _, err := api.ListAuditLogEventsContext(context.Background(), params); err != nil {
			t.Fatalf("ListAuditLogEventsContext: %v", err)
		}
	}

	if count := len(requests.all()) - len(exports); count != 1 {
		t.Errorf("expected one request for two reads of the list with caching, got %d", count)
	}
}

// auditLogCalls maps the operation of every audit log function to a call of that function. A
// call reports whether the function returned a result next to the error.
func auditLogCalls() map[string]func(api *API) (bool, error) {
	return map[string]func(api *API) (bool, error){
		"listAuditLogEvents": func(api *API) (bool, error) {
			events, err := api.ListAuditLogEventsContext(context.Background(), nil)

			return events != nil, err
		},
		"listAuditLogUsers": func(api *API) (bool, error) {
			users, err := api.ListAuditLogUsersContext(context.Background(), nil)

			return users != nil, err
		},
		"exportAuditLog": func(api *API) (bool, error) {
			file, err := api.ExportAuditLogContext(context.Background(), AuditLogExportFormatCSV, nil)

			return file != "", err
		},
	}
}

// A client whose method table lacks the operation refuses the call and sends no request.
func TestAuditLogMissingOperation(t *testing.T) {
	for operation, call := range auditLogCalls() {
		t.Run(operation, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{})
			delete(api.methods, operation)

			hasResult, err := call(api)

			expected := "passed action [" + operation + "] is not supported"
			if err == nil || err.Error() != expected {
				t.Errorf("expected the error %q, got %v", expected, err)
			}

			if hasResult {
				t.Error("expected no result")
			}

			if count := len(requests.all()); count != 0 {
				t.Errorf("expected no request, got %d", count)
			}
		})
	}
}

// A decoder that returns a value of another type than the function reads ends in an error.
func TestAuditLogUnexpectedResult(t *testing.T) {
	for operation, call := range auditLogCalls() {
		t.Run(operation, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				"GET /organization/audit-logs":        {Status: http.StatusOK, Body: `{}`},
				"GET /organization/audit-logs/users":  {Status: http.StatusOK, Body: `{}`},
				"GET /organization/audit-logs/export": {Status: http.StatusOK, Body: `{}`},
			})

			definition := api.methods[operation]
			definition.ResponseDecodeFunc = func(*http.Response, APIMethod) (any, error) {
				return 42, nil
			}
			api.methods[operation] = definition

			hasResult, err := call(api)

			if expected := "unexpected result type int"; err == nil || err.Error() != expected {
				t.Errorf("expected the error %q, got %v", expected, err)
			}

			if hasResult {
				t.Error("expected no result")
			}

			if count := len(requests.all()); count != 1 {
				t.Errorf("expected the decoder to run for one request, got %d", count)
			}
		})
	}
}
