package myrasec

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync"
	"testing"
)

// testRequest records one request the test server received.
type testRequest struct {
	Method string
	Path   string
	Query  url.Values
	Body   []byte
}

// testResponse is a canned answer of the test server.
type testResponse struct {
	Status int
	Body   string
}

// testRequests collects the requests the test server received.
type testRequests struct {
	mu       sync.Mutex
	requests []testRequest
}

// all returns a copy of the recorded requests.
func (r *testRequests) all() []testRequest {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]testRequest(nil), r.requests...)
}

// last returns the most recent recorded request and fails the test when there is none.
func (r *testRequests) last(t *testing.T) testRequest {
	t.Helper()

	requests := r.all()
	if len(requests) == 0 {
		t.Fatal("Expected the test server to have received a request")
	}

	return requests[len(requests)-1]
}

// newTestAPI starts an HTTP test server answering the passed routes ("METHOD /path") and
// returns an API client pointed at it together with the recorded requests. Unknown routes
// answer 404 with an empty body.
func newTestAPI(t *testing.T, routes map[string]testResponse) (*API, *testRequests) {
	t.Helper()

	recorded := &testRequests{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		recorded.mu.Lock()
		recorded.requests = append(recorded.requests, testRequest{
			Method: r.Method,
			Path:   r.URL.Path,
			Query:  r.URL.Query(),
			Body:   body,
		})
		recorded.mu.Unlock()

		route, ok := routes[r.Method+" "+r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(route.Status)
		_, _ = w.Write([]byte(route.Body))
	}))
	t.Cleanup(server.Close)

	api, err := NewWithToken("token")
	if err != nil {
		t.Fatalf("Unexpected error creating the API client: %v", err)
	}
	api.BaseURL = server.URL + "/%s"

	return api, recorded
}

// newTestAPIWithHandler starts an HTTP test server with the passed handler and returns an
// API client pointed at it. Use it when a test needs stateful or side-effecting responses.
func newTestAPIWithHandler(t *testing.T, handler http.HandlerFunc) *API {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	api, err := NewWithToken("token")
	if err != nil {
		t.Fatalf("Unexpected error creating the API client: %v", err)
	}
	api.BaseURL = server.URL + "/%s"

	return api
}

// testGuardedCall is an entry point of the client together with the operation it looks up
// in the method table and the route ("METHOD /path") its request goes to.
type testGuardedCall struct {
	Operation string
	Route     string
	Call      func(api *API) (any, error)
}

// checkCallGuards runs the passed entry points into the two guards they have in common.
// Without its operation in the method table an entry point fails before it sends a request.
// With a decoder that returns another type than the entry point expects it fails after the
// request. Both times it returns the error of the guard and a nil result.
func checkCallGuards(t *testing.T, calls []testGuardedCall) {
	t.Helper()

	isNil := func(result any) bool {
		return result == nil || reflect.ValueOf(result).IsNil()
	}

	for _, call := range calls {
		t.Run(call.Operation+" missing operation", func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				call.Route: {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": []}`},
			})
			delete(api.methods, call.Operation)

			result, err := call.Call(api)

			expected := "passed action [" + call.Operation + "] is not supported"
			if err == nil || err.Error() != expected {
				t.Errorf("Expected the error %q, got %v", expected, err)
			}
			if !isNil(result) {
				t.Errorf("Expected a nil result, got %+v", result)
			}
			if sent := requests.all(); len(sent) != 0 {
				t.Errorf("Expected no request, got %+v", sent)
			}
		})

		t.Run(call.Operation+" unexpected result", func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				call.Route: {Status: http.StatusOK, Body: `{"error": false, "violationList": [], "warningList": [], "data": []}`},
			})

			definition := api.methods[call.Operation]
			definition.ResponseDecodeFunc = func(*http.Response, APIMethod) (any, error) {
				unexpected := "unexpected"
				return &unexpected, nil
			}
			api.methods[call.Operation] = definition

			result, err := call.Call(api)

			expected := "unexpected result type *string"
			if err == nil || err.Error() != expected {
				t.Errorf("Expected the error %q, got %v", expected, err)
			}
			if !isNil(result) {
				t.Errorf("Expected a nil result, got %+v", result)
			}
			if sent := requests.all(); len(sent) != 1 {
				t.Errorf("Expected the decoder to be reached with one request, got %+v", sent)
			}
		})
	}
}
