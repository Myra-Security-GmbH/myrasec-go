package myrasec

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

// TestListWAFConditionMatchingTypes checks the route and that the object in "data" is
// decoded: one entry per condition, each matching type with its label.
func TestListWAFConditionMatchingTypes(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /waf/conditions/matching-types": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 4, "pageSize": 50, "data": {
			"default": {"REGEX": "REGEX", "IREGEX": "IREGEX", "NOT REGEX": "NOT REGEX", "NOT IREGEX": "NOT IREGEX", "EXACT": "EXACT", "PREFIX": "PREFIX", "SUFFIX": "SUFFIX", "NOT EXACT": "NOT EXACT", "NOT PREFIX": "NOT PREFIX", "NOT SUFFIX": "NOT SUFFIX"},
			"score": {"GREATER_THAN": "Greater", "LESS_THAN": "Smaller", "EQUALS": "Equals"},
			"country": {"EQUALS": "Equals", "NOT_EQUALS": "Not equals"},
			"continent": {"EQUALS": "Equals", "NOT_EQUALS": "Not equals"}
		}}`},
	})

	matchingTypes, err := api.ListWAFConditionMatchingTypesContext(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	request := requests.last(t)
	if request.Method != http.MethodGet || request.Path != "/waf/conditions/matching-types" {
		t.Errorf("Expected GET /waf/conditions/matching-types, got %s %s", request.Method, request.Path)
	}
	if len(request.Query) != 0 {
		t.Errorf("Expected no parameters, got %v", request.Query)
	}

	if len(matchingTypes) != 4 {
		t.Fatalf("Expected the matching types of 4 conditions, got %v", matchingTypes)
	}
	if got := len(matchingTypes[WAFConditionMatchingTypesDefault]); got != 10 {
		t.Errorf("Expected 10 default matching types, got %d", got)
	}
	if got := matchingTypes[WAFConditionMatchingTypesDefault]["NOT IREGEX"]; got != "NOT IREGEX" {
		t.Errorf("Expected the default matching type NOT IREGEX, got %q", got)
	}
	if got := matchingTypes["score"]["GREATER_THAN"]; got != "Greater" {
		t.Errorf("Expected the label Greater for the score type GREATER_THAN, got %q", got)
	}
	if got := matchingTypes["country"]["NOT_EQUALS"]; got != "Not equals" {
		t.Errorf("Expected the label Not equals for the country type NOT_EQUALS, got %q", got)
	}
	if _, ok := matchingTypes["continent"]["GREATER_THAN"]; ok {
		t.Errorf("Expected no matching type GREATER_THAN for the continent, got %v", matchingTypes["continent"])
	}
}

// TestListWAFConditionMatchingTypesUnexpectedData covers an answer whose "data" is a list:
// it is reported as an error and not returned as an empty result.
func TestListWAFConditionMatchingTypesUnexpectedData(t *testing.T) {
	api, _ := newTestAPI(t, map[string]testResponse{
		"GET /waf/conditions/matching-types": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": []}`},
	})

	matchingTypes, err := api.ListWAFConditionMatchingTypesContext(context.Background())
	if err == nil {
		t.Errorf("Expected an error, got the result %v", matchingTypes)
	}
}

// TestListWAFActionValues checks the route and the decoding of both parts of the answer:
// the custom keys of an action and whether a custom key needs a value.
func TestListWAFActionValues(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /waf/actions/values": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 2, "pageSize": 50, "data": {
			"customKey": {
				"score": {"+": "+", "-": "-", "*": "*"},
				"set_http_status": {"301": "301", "302": "302", "404": "404"},
				"origin_rate_limit": {"1": "1s", "60": "60s", "86400": "86400s"}
			},
			"requiresValue": {
				"set_http_status": {"301": true, "302": true, "404": false}
			}
		}}`},
	})

	values, err := api.ListWAFActionValuesContext(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	request := requests.last(t)
	if request.Method != http.MethodGet || request.Path != "/waf/actions/values" {
		t.Errorf("Expected GET /waf/actions/values, got %s %s", request.Method, request.Path)
	}
	if len(request.Query) != 0 {
		t.Errorf("Expected no parameters, got %v", request.Query)
	}

	if len(values.CustomKey) != 3 {
		t.Fatalf("Expected the custom keys of 3 actions, got %v", values.CustomKey)
	}
	if got := len(values.CustomKey["score"]); got != 3 {
		t.Errorf("Expected 3 custom keys for the action score, got %d", got)
	}
	if got := values.CustomKey["set_http_status"]["302"]; got != "302" {
		t.Errorf("Expected the custom key 302 for the action set_http_status, got %q", got)
	}
	if got := values.CustomKey["origin_rate_limit"]["60"]; got != "60s" {
		t.Errorf("Expected the label 60s for the custom key 60 of the action origin_rate_limit, got %q", got)
	}

	requiresValue := values.RequiresValue["set_http_status"]
	if len(requiresValue) != 3 {
		t.Fatalf("Expected 3 custom keys of the action set_http_status, got %v", requiresValue)
	}
	if !requiresValue["301"] || !requiresValue["302"] {
		t.Errorf("Expected the custom keys 301 and 302 to need a value, got %v", requiresValue)
	}
	if needed, ok := requiresValue["404"]; !ok || needed {
		t.Errorf("Expected the custom key 404 to need no value, got %v", requiresValue)
	}
}

// TestListWAFCountries checks the route and the decoding of the country list.
func TestListWAFCountries(t *testing.T) {
	api, requests := newTestAPI(t, map[string]testResponse{
		"GET /waf/countries": {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "page": 1, "count": 2, "pageSize": 50, "data": [
			{"id": 1, "countryCode": "AD", "country": "Andorra", "continentCode": "EU", "continent": "Europe"},
			{"id": 31, "countryCode": "BR", "country": "Brazil", "continentCode": "SA", "continent": "South America"}
		]}`},
	})

	countries, err := api.ListWAFCountriesContext(context.Background())
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	request := requests.last(t)
	if request.Method != http.MethodGet || request.Path != "/waf/countries" {
		t.Errorf("Expected GET /waf/countries, got %s %s", request.Method, request.Path)
	}
	if len(request.Query) != 0 {
		t.Errorf("Expected no parameters, got %v", request.Query)
	}

	if len(countries) != 2 {
		t.Fatalf("Expected 2 countries, got %v", countries)
	}
	want := WAFCountry{ID: 31, CountryCode: "BR", Country: "Brazil", ContinentCode: "SA", Continent: "South America"}
	if countries[1] != want {
		t.Errorf("Expected the country %+v, got %+v", want, countries[1])
	}
}

// TestListWAFLookupsDenied covers a caller without the permission: the 403 of each of the
// three lists, which the API sends without a body, reaches the caller as an APIError.
func TestListWAFLookupsDenied(t *testing.T) {
	denied := testResponse{Status: http.StatusForbidden, Body: ""}

	cases := map[string]func(api *API) error{
		"/waf/conditions/matching-types": func(api *API) error {
			_, err := api.ListWAFConditionMatchingTypesContext(context.Background())
			return err
		},
		"/waf/actions/values": func(api *API) error {
			_, err := api.ListWAFActionValuesContext(context.Background())
			return err
		},
		"/waf/countries": func(api *API) error {
			_, err := api.ListWAFCountriesContext(context.Background())
			return err
		},
	}

	for path, call := range cases {
		t.Run(path, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{"GET " + path: denied})

			err := call(api)

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("Expected an *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != http.StatusForbidden {
				t.Errorf("Expected status %d, got %d", http.StatusForbidden, apiErr.StatusCode)
			}
			if got := requests.last(t).Path; got != path {
				t.Errorf("Expected a request to %s, got %s", path, got)
			}
		})
	}
}

// wafLookupCalls maps the operation of every WAF lookup to its route and to a call of the
// function. A call reports whether the function returned a result next to the error.
func wafLookupCalls() map[string]struct {
	route string
	call  func(api *API) (bool, error)
} {
	return map[string]struct {
		route string
		call  func(api *API) (bool, error)
	}{
		"listWAFConditionMatchingTypes": {
			route: "GET /waf/conditions/matching-types",
			call: func(api *API) (bool, error) {
				matchingTypes, err := api.ListWAFConditionMatchingTypesContext(context.Background())

				return matchingTypes != nil, err
			},
		},
		"listWAFActionValues": {
			route: "GET /waf/actions/values",
			call: func(api *API) (bool, error) {
				values, err := api.ListWAFActionValuesContext(context.Background())

				return values != nil, err
			},
		},
		"listWAFCountries": {
			route: "GET /waf/countries",
			call: func(api *API) (bool, error) {
				countries, err := api.ListWAFCountriesContext(context.Background())

				return countries != nil, err
			},
		},
	}
}

// TestListWAFLookupsMissingOperation covers a client whose method table lacks the operation:
// the lookup names the operation in its error and sends no request.
func TestListWAFLookupsMissingOperation(t *testing.T) {
	for operation, lookup := range wafLookupCalls() {
		t.Run(operation, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{})
			delete(api.methods, operation)

			hasResult, err := lookup.call(api)

			want := "passed action [" + operation + "] is not supported"
			if err == nil || err.Error() != want {
				t.Errorf("Expected the error %q, got %v", want, err)
			}
			if hasResult {
				t.Error("Expected no result")
			}
			if count := len(requests.all()); count != 0 {
				t.Errorf("Expected no request, got %d", count)
			}
		})
	}
}

// TestListWAFLookupsUnexpectedResult covers a decoder that hands back a value of another
// type than the lookup returns: it is reported as an error and not passed on.
func TestListWAFLookupsUnexpectedResult(t *testing.T) {
	for operation, lookup := range wafLookupCalls() {
		t.Run(operation, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				lookup.route: {Status: http.StatusOK, Body: `{}`},
			})

			definition := api.methods[operation]
			definition.ResponseDecodeFunc = func(*http.Response, APIMethod) (any, error) {
				return 42, nil
			}
			api.methods[operation] = definition

			hasResult, err := lookup.call(api)

			if want := "unexpected result type int"; err == nil || err.Error() != want {
				t.Errorf("Expected the error %q, got %v", want, err)
			}
			if hasResult {
				t.Error("Expected no result")
			}
			if count := len(requests.all()); count != 1 {
				t.Errorf("Expected the decoder to run for one request, got %d", count)
			}
		})
	}
}
