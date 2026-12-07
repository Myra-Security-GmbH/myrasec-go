package myrasec

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

// crudCase is an entry point of the client together with the request it has to send and
// the answer of the API to that request.
type crudCase struct {
	// name is the entry point that takes a context
	name string
	// operation is its key in the method table
	operation string
	// route is the request it has to send ("METHOD /path")
	route string
	// query holds the query parameters of the request, nil for none
	query url.Values
	// body holds the fields of the request body the API reads, as a JSON object. The
	// client may send more fields, they are not compared. It is empty when the API reads
	// no body.
	body string
	// unset lists fields the API reads that the body has to leave alone: the key is
	// missing or holds null, false, 0 or an empty string
	unset []string
	// answer is the answer of the API and want what the entry point returns for it
	answer testResponse
	want   any
	// lookups are the requests the entry point sends before its own, with their answers
	lookups map[string]testResponse
	// call runs the entry point and deprecated its sibling without a context
	call       func(ctx context.Context, api *API) (any, error)
	deprecated func(api *API) (any, error)
	// decodes is set for an entry point that decodes the answer. A delete does not, the
	// API answers it without a body. The two reads of a zone do not either, they return
	// the body as it is. checked is set when the entry point also checks the type of the
	// decoded answer.
	decodes, checked bool
	// emptyData is set when an answer without an object is no error: for the read of a
	// list and for the settings of a tag, which the client returns as the answer is
	emptyData bool
}

// The dates of the fixtures in the form of the API: an object is created, then changed and
// an update of the tests changes it once more.
const (
	crudCreated  = "2026-10-01T10:00:00+0200"
	crudModified = "2026-10-02T11:30:00+0200"
	crudUpdated  = "2026-10-03T09:15:00+0200"
)

// crudDates holds the dates of the fixtures. They are parsed once when the test binary
// starts: the helpers of the cases run inside parallel subtests, where a date that cannot
// be parsed must not fail the test of the parent.
var crudDates = func() map[string]types.DateTime {
	dates := map[string]types.DateTime{}
	for _, value := range []string{
		crudCreated, crudModified, crudUpdated,
		"2026-10-02T22:00:00+0200", "2026-10-03T08:00:00+0200", "2026-12-24T22:00:00+0100", "2026-12-25T02:00:00+0100", "2027-01-01T00:00:00+0100",
	} {
		parsed, err := time.Parse("2006-01-02T15:04:05Z0700", value)
		if err != nil {
			panic(fmt.Sprintf("the date %q of a fixture cannot be parsed: %v", value, err))
		}
		dates[value] = types.DateTime{Time: parsed}
	}

	return dates
}()

// crudDate returns a copy of a date of crudDates. It returns nil for a date that is not
// listed there, which fails the comparison of the test that uses it.
func crudDate(value string) *types.DateTime {
	date, ok := crudDates[value]
	if !ok {
		return nil
	}

	return &date
}

// crudRefused is the answer of the API to a request with a value it does not accept.
const crudRefused = `{"error": true, "violationList": [{"propertyPath": "name", "message": "This value should not be blank."}], "warningList": [], "data": []}`

// crudDeleted is the answer of the API to a delete.
var crudDeleted = testResponse{Status: http.StatusNoContent}

// crudAnswer wraps an object the way the API answers an update or the read of one object.
func crudAnswer(object string) testResponse {
	return testResponse{Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": [` + object + `]}`}
}

// crudCreatedAnswer wraps an object the way the API answers a create.
func crudCreatedAnswer(object string) testResponse {
	return testResponse{Status: http.StatusCreated, Body: crudAnswer(object).Body}
}

// crudIsNil reports whether a result holds nothing. checkCallGuards has the same check as a
// closure of its own, which the other checks of the runner cannot call.
func crudIsNil(result any) bool {
	return result == nil || reflect.ValueOf(result).IsNil()
}

// crudHolds reports whether a decoded JSON value holds the wanted one. An object holds
// every wanted key with a value that holds the wanted value, a list has the wanted length
// with elements that hold the wanted ones and every other value is equal.
func crudHolds(sent, want any) bool {
	switch wanted := want.(type) {
	case map[string]any:
		object, ok := sent.(map[string]any)
		if !ok {
			return false
		}
		for key, value := range wanted {
			entry, found := object[key]
			if !found || !crudHolds(entry, value) {
				return false
			}
		}
		return true
	case []any:
		list, ok := sent.([]any)
		if !ok || len(list) != len(wanted) {
			return false
		}
		for i := range wanted {
			if !crudHolds(list[i], wanted[i]) {
				return false
			}
		}
		return true
	}

	return reflect.DeepEqual(sent, want)
}

// routes returns the routes of the test server for the case with the passed answer to its
// own request.
func (c crudCase) routes(answer testResponse) map[string]testResponse {
	routes := map[string]testResponse{c.route: answer}
	for route, response := range c.lookups {
		routes[route] = response
	}

	return routes
}

// checkRequest compares the requests the test server received with the case.
func (c crudCase) checkRequest(t *testing.T, requests *testRequests) {
	t.Helper()

	sent := requests.all()
	if len(sent) != len(c.lookups)+1 {
		t.Fatalf("Expected %d requests, got %+v", len(c.lookups)+1, sent)
	}

	request := sent[len(sent)-1]
	if route := request.Method + " " + request.Path; route != c.route {
		t.Errorf("Expected the request %s, got %s", c.route, route)
	}
	if request.Query.Encode() != c.query.Encode() {
		t.Errorf("Expected the query %q, got %q", c.query.Encode(), request.Query.Encode())
	}

	if c.body == "" {
		return
	}

	var body map[string]any
	var want any
	if err := json.Unmarshal([]byte(c.body), &want); err != nil {
		t.Fatalf("Unexpected error decoding the expected body: %v", err)
	}
	if err := json.Unmarshal(request.Body, &body); err != nil {
		t.Fatalf("Expected a JSON object as body, got %q: %v", request.Body, err)
	}
	if !crudHolds(body, want) {
		t.Errorf("Expected the body to hold %s, got %s", c.body, request.Body)
	}
	for _, key := range c.unset {
		switch body[key] {
		case nil, false, float64(0), "":
		default:
			t.Errorf("Expected the body to leave %s unset, got %s", key, request.Body)
		}
	}
}

// checkCrudCases runs every case against a test server: the request and the result, the
// errors of the API and of the transport, an answer that cannot be decoded, a cancelled
// context and the guards around the method table.
func checkCrudCases(t *testing.T, cases []crudCase) {
	t.Helper()

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			t.Run("request and result", func(t *testing.T) {
				t.Parallel()
				api, requests := newTestAPI(t, c.routes(c.answer))

				result, err := c.call(context.Background(), api)
				if err != nil {
					t.Fatalf("Expected not to get an error but got %v", err)
				}

				c.checkRequest(t, requests)
				if !reflect.DeepEqual(result, c.want) {
					t.Errorf("Expected the result %+v, got %+v", c.want, result)
				}
			})

			t.Run("refused by the API", func(t *testing.T) {
				t.Parallel()
				api, requests := newTestAPI(t, c.routes(testResponse{Status: http.StatusBadRequest, Body: crudRefused}))

				result, err := c.call(context.Background(), api)

				var apiErr *APIError
				if !errors.As(err, &apiErr) {
					t.Fatalf("Expected an *APIError, got %T: %v", err, err)
				}
				if apiErr.StatusCode != http.StatusBadRequest {
					t.Errorf("Expected the status %d, got %d", http.StatusBadRequest, apiErr.StatusCode)
				}
				if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "name" || apiErr.Violations[0].Message != "This value should not be blank." {
					t.Errorf("Expected the violation of the answer, got %+v", apiErr.Violations)
				}
				if !crudIsNil(result) {
					t.Errorf("Expected a nil result, got %+v", result)
				}
				c.checkRequest(t, requests)
			})

			t.Run("access denied", func(t *testing.T) {
				t.Parallel()
				api, _ := newTestAPI(t, c.routes(testResponse{Status: http.StatusForbidden}))

				result, err := c.call(context.Background(), api)

				var apiErr *APIError
				if !errors.As(err, &apiErr) {
					t.Fatalf("Expected an *APIError, got %T: %v", err, err)
				}
				if apiErr.StatusCode != http.StatusForbidden || len(apiErr.Violations) != 0 {
					t.Errorf("Expected the status %d without violations, got %d with %+v", http.StatusForbidden, apiErr.StatusCode, apiErr.Violations)
				}
				if !crudIsNil(result) {
					t.Errorf("Expected a nil result, got %+v", result)
				}
			})

			t.Run("connection lost", func(t *testing.T) {
				t.Parallel()
				api := newTestAPIWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
					lookup, ok := c.lookups[r.Method+" "+r.URL.Path]
					if !ok {
						panic(http.ErrAbortHandler)
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(lookup.Status)
					_, _ = w.Write([]byte(lookup.Body))
				})

				result, err := c.call(context.Background(), api)

				var apiErr *APIError
				if err == nil || errors.As(err, &apiErr) {
					t.Fatalf("Expected the error of the transport, got %T: %v", err, err)
				}
				if !crudIsNil(result) {
					t.Errorf("Expected a nil result, got %+v", result)
				}
			})

			t.Run("cancelled context", func(t *testing.T) {
				t.Parallel()
				api, requests := newTestAPI(t, c.routes(c.answer))
				ctx, cancel := context.WithCancel(context.Background())
				cancel()

				result, err := c.call(ctx, api)
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("Expected context.Canceled but got %v", err)
				}
				if !crudIsNil(result) {
					t.Errorf("Expected a nil result, got %+v", result)
				}
				if sent := requests.all(); len(sent) != 0 {
					t.Errorf("Expected no request, got %+v", sent)
				}
			})

			t.Run("guards", func(t *testing.T) {
				t.Parallel()
				c.checkGuards(t)
			})

			if !c.decodes {
				return
			}

			answers := map[string]string{"no JSON": "<html>"}
			if !c.emptyData {
				answers["no object"] = `{"error": false, "violationList": [], "warningList": [], "data": []}`
			}
			for name, body := range answers {
				t.Run("answer that cannot be decoded/"+name, func(t *testing.T) {
					t.Parallel()
					api, _ := newTestAPI(t, c.routes(testResponse{Status: http.StatusOK, Body: body}))

					result, err := c.call(context.Background(), api)
					if err == nil {
						t.Errorf("Expected an error for the answer %q", body)
					}
					if !crudIsNil(result) {
						t.Errorf("Expected a nil result, got %+v", result)
					}
				})
			}
		})
	}
}

// checkGuards runs the case into the guards around the method table. checkCallGuards owns
// the two guards of an entry point that checks the type of its answer and sends one
// request. It cannot serve the other cases: an entry point with a lookup sends two
// requests. One that does not check the type of its answer has the first guard only.
// Those get the smallest check of their own here.
func (c crudCase) checkGuards(t *testing.T) {
	t.Helper()

	if c.checked && len(c.lookups) == 0 {
		checkCallGuards(t, []testGuardedCall{{
			Operation: c.operation,
			Route:     c.route,
			Call: func(api *API) (any, error) {
				return c.call(context.Background(), api)
			},
		}})

		return
	}

	t.Run("missing operation", func(t *testing.T) {
		api, requests := newTestAPI(t, c.routes(c.answer))
		delete(api.methods, c.operation)

		result, err := c.call(context.Background(), api)

		expected := "passed action [" + c.operation + "] is not supported"
		if err == nil || err.Error() != expected {
			t.Errorf("Expected the error %q, got %v", expected, err)
		}
		if !crudIsNil(result) {
			t.Errorf("Expected a nil result, got %+v", result)
		}
		if sent := requests.all(); len(sent) != 0 {
			t.Errorf("Expected no request, got %+v", sent)
		}
	})

	if !c.checked {
		return
	}

	t.Run("unexpected result", func(t *testing.T) {
		api, requests := newTestAPI(t, c.routes(c.answer))

		definition := api.methods[c.operation]
		definition.ResponseDecodeFunc = func(*http.Response, APIMethod) (any, error) {
			unexpected := "unexpected"
			return &unexpected, nil
		}
		api.methods[c.operation] = definition

		result, err := c.call(context.Background(), api)

		expected := "unexpected result type *string"
		if err == nil || err.Error() != expected {
			t.Errorf("Expected the error %q, got %v", expected, err)
		}
		if !crudIsNil(result) {
			t.Errorf("Expected a nil result, got %+v", result)
		}
		if sent := requests.all(); len(sent) != len(c.lookups)+1 {
			t.Errorf("Expected the decoder to be reached after %d requests, got %+v", len(c.lookups)+1, sent)
		}
	})
}
