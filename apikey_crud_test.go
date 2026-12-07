package myrasec

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
)

// apiKeyCrudUser is the answer to the question who the client is: an API key belongs to a
// user and the routes of the keys carry the ID of that user.
var apiKeyCrudUser = map[string]testResponse{
	"GET /user/me": crudAnswer(`{"objectType": "UserExtendedVO", "id": 12, "login": "user@example.com"}`),
}

// apiKeyCrudCases holds the create and the delete of an API key. The API reads the name of
// a new key and answers with the key and its secret.
func apiKeyCrudCases() []crudCase {
	stored := func() *APIKey {
		return &APIKey{
			ID:       31,
			Created:  crudDate(crudCreated),
			Modified: crudDate(crudCreated),
			Name:     "deployment",
			Key:      "placeholder-key",
			Secret:   "placeholder-secret",
		}
	}

	return []crudCase{
		{
			name:      "CreateApiKeyContext",
			operation: "createApiKey",
			route:     "POST /user/12/api-keys",
			body:      `{"name": "deployment"}`,
			answer: crudCreatedAnswer(`{"id": 31, "created": "` + crudCreated + `", "modified": "` + crudCreated + `", "name": "deployment",
				"key": "placeholder-key", "secret": "placeholder-secret"}`),
			want:    stored(),
			lookups: apiKeyCrudUser,
			call: func(ctx context.Context, api *API) (any, error) {
				return api.CreateApiKeyContext(ctx, &APIKey{Name: "deployment"})
			},
			deprecated: func(api *API) (any, error) {
				return api.CreateApiKey(&APIKey{Name: "deployment"})
			},
			decodes: true, checked: true,
		},
		{
			name:      "DeleteApiKeyContext",
			operation: "deleteApiKey",
			route:     "DELETE /user/12/api-keys/31",
			answer:    crudDeleted,
			want:      stored(),
			lookups:   apiKeyCrudUser,
			call: func(ctx context.Context, api *API) (any, error) {
				return api.DeleteApiKeyContext(ctx, stored())
			},
			deprecated: func(api *API) (any, error) {
				return api.DeleteApiKey(stored())
			},
		},
	}
}

func TestApiKeyCrud(t *testing.T) {
	t.Parallel()
	checkCrudCases(t, apiKeyCrudCases())
}

// TestApiKeyCrudUserLookupFails pins that the create and the delete of an API key end with
// the error of the user lookup and send nothing after it.
func TestApiKeyCrudUserLookupFails(t *testing.T) {
	t.Parallel()

	for _, c := range apiKeyCrudCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			api, requests := newTestAPI(t, map[string]testResponse{
				"GET /user/me": {Status: http.StatusForbidden},
				c.route:        c.answer,
			})

			result, err := c.call(context.Background(), api)

			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
				t.Fatalf("Expected the error of the user lookup, got %T: %v", err, err)
			}
			if !crudIsNil(result) {
				t.Errorf("Expected a nil result, got %+v", result)
			}
			if sent := requests.all(); len(sent) != 1 || sent[0].Path != "/user/me" {
				t.Errorf("Expected the user lookup and nothing else, got %+v", sent)
			}
		})
	}
}

// apiKeyCrudCancelAfterLookup is a transport that cancels a context once the answer to the
// user lookup is read.
type apiKeyCrudCancelAfterLookup struct {
	cancel context.CancelFunc
}

func (c apiKeyCrudCancelAfterLookup) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil || request.URL.Path != "/user/me" {
		return response, err
	}

	body, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil {
		return nil, err
	}
	response.Body = io.NopCloser(bytes.NewReader(body))
	c.cancel()

	return response, nil
}

// TestApiKeyCrudContextCancelledAfterUserLookup pins that the write of an API key runs under
// the context of the caller as well: a context that is cancelled after the user lookup ends
// the call before the write is sent.
func TestApiKeyCrudContextCancelledAfterUserLookup(t *testing.T) {
	t.Parallel()

	for _, c := range apiKeyCrudCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			api, requests := newTestAPI(t, c.routes(c.answer))
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			api.client.Transport = apiKeyCrudCancelAfterLookup{cancel: cancel}

			result, err := c.call(ctx, api)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("Expected context.Canceled but got %v", err)
			}
			if !crudIsNil(result) {
				t.Errorf("Expected a nil result, got %+v", result)
			}
			if sent := requests.all(); len(sent) != 1 || sent[0].Path != "/user/me" {
				t.Errorf("Expected the user lookup and nothing else, got %+v", sent)
			}
		})
	}
}
