package myrasec

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Myra-Security-GmbH/myrasec-go/v2/pkg/types"
)

const (
	sslCertificateUpdateRoute = "PUT /domain/1/certificates/5"
	sslCertificateDeleteRoute = "DELETE /domain/1/certificates/5"
)

// sslCertificateStore stands in for certificate 5 of domain 1. Like the API it refuses an update
// whose "modified" value is not the current one, stamps a new one when an update changes the
// subdomains, validates a chain that is sent and refuses the delete while subdomains are assigned.
type sslCertificateStore struct {
	mu sync.Mutex

	subdomains []string
	modified   time.Time
	// expiredChain makes the update refuse every chain that is sent, as for a certificate whose
	// intermediate has expired since the upload.
	expiredChain bool
	// failDeletes is the number of deletes that fail although no subdomain is assigned.
	failDeletes int
	deleted     bool
	requests    []testRequest
}

func newSSLCertificateStore() *sslCertificateStore {
	return &sslCertificateStore{
		subdomains: []string{"example.com", "www.example.com"},
		modified:   time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC),
	}
}

func (s *sslCertificateStore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	body, _ := io.ReadAll(r.Body)
	s.requests = append(s.requests, testRequest{Method: r.Method, Path: r.URL.Path, Body: body})

	w.Header().Set("Content-Type", "application/json")
	refuse := func(status int, field string, message string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error":         true,
			"violationList": []map[string]string{{"propertyPath": field, "message": message}},
		})
	}

	switch r.Method + " " + r.URL.Path {
	case sslCertificateUpdateRoute:
		var sent SSLCertificate
		var fields map[string]json.RawMessage
		if json.Unmarshal(body, &sent) != nil || json.Unmarshal(body, &fields) != nil {
			refuse(http.StatusBadRequest, "", "The request is not readable.")
			return
		}
		if sent.Certificate == nil || sent.Modified == nil || !sent.Modified.Equal(s.modified) {
			refuse(http.StatusBadRequest, "modified", "The certificate was changed in the meantime.")
			return
		}
		if _, ok := fields["intermediates"]; ok && s.expiredChain {
			refuse(http.StatusBadRequest, "intermediates[0].cert", "Intermediate certificate 1 has expired.")
			return
		}

		if !slices.Equal(s.subdomains, sent.Subdomains) {
			s.modified = s.modified.Add(time.Minute)
		}
		s.subdomains = sent.Subdomains

		_ = json.NewEncoder(w).Encode(map[string]any{"error": false, "data": []any{&SSLCertificate{
			Certificate: &Certificate{ID: 5, Modified: &types.DateTime{Time: s.modified}, Subject: "CN=example.com"},
			Subdomains:  s.subdomains,
		}}})
	case sslCertificateDeleteRoute:
		switch {
		case len(s.subdomains) > 0:
			refuse(http.StatusBadRequest, "assignments", "The certificate still has subdomains assigned.")
		case s.failDeletes > 0:
			s.failDeletes--
			refuse(http.StatusInternalServerError, "", "The certificate could not be deleted.")
		default:
			s.deleted = true
			w.WriteHeader(http.StatusNoContent)
		}
	default:
		http.NotFound(w, r)
	}
}

// certificate returns the certificate as a client holds it before the delete: with the stored
// "modified" value, its subdomains, the certificate, the key and a chain.
func (s *sslCertificateStore) certificate() *SSLCertificate {
	s.mu.Lock()
	defer s.mu.Unlock()

	return &SSLCertificate{
		Certificate:   &Certificate{ID: 5, Modified: &types.DateTime{Time: s.modified}, Cert: "-----BEGIN CERTIFICATE-----"},
		Key:           "key",
		Subdomains:    slices.Clone(s.subdomains),
		Intermediates: []SSLIntermediate{{Certificate: &Certificate{Cert: "-----BEGIN CERTIFICATE-----"}}},
	}
}

// state returns what the store holds and the routes of the requests it received, in order.
func (s *sslCertificateStore) state() (subdomains []string, modified time.Time, deleted bool, routes []string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, request := range s.requests {
		routes = append(routes, request.Method+" "+request.Path)
	}

	return slices.Clone(s.subdomains), s.modified, s.deleted, routes
}

// request returns the n-th request the store received.
func (s *sslCertificateStore) request(n int) testRequest {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.requests[n]
}

// TestDeleteSSLCertificateRemovesTheSubdomainsThenDeletes checks the two requests of a delete. The
// API refuses to delete a certificate with subdomains, so the update has to come first. The update
// carries no chain: the store refuses every chain that is sent, like the API does for a certificate
// whose intermediate has expired.
func TestDeleteSSLCertificateRemovesTheSubdomainsThenDeletes(t *testing.T) {
	entryPoints := map[string]func(api *API, cert *SSLCertificate) (*SSLCertificate, error){
		"with context": func(api *API, cert *SSLCertificate) (*SSLCertificate, error) {
			return api.DeleteSSLCertificateContext(context.Background(), cert, 1)
		},
		"deprecated wrapper": func(api *API, cert *SSLCertificate) (*SSLCertificate, error) {
			return api.DeleteSSLCertificate(cert, 1)
		},
	}

	for name, call := range entryPoints {
		t.Run(name, func(t *testing.T) {
			store := newSSLCertificateStore()
			store.expiredChain = true
			api := newTestAPIWithHandler(t, store.ServeHTTP)

			cert := store.certificate()
			before := *cert.Modified

			deleted, err := call(api, cert)
			if err != nil {
				t.Fatalf("Expected not to get an error but got [%s]", err.Error())
			}

			_, modified, gone, routes := store.state()
			if !gone {
				t.Error("Expected the certificate to be deleted")
			}
			if expected := []string{sslCertificateUpdateRoute, sslCertificateDeleteRoute}; !slices.Equal(routes, expected) {
				t.Fatalf("Expected the requests %v but got %v", expected, routes)
			}

			var update map[string]json.RawMessage
			if err := json.Unmarshal(store.request(0).Body, &update); err != nil {
				t.Fatalf("Expected a JSON object as payload of the update: %v", err)
			}
			for _, field := range []string{"id", "modified", "cert", "key"} {
				if _, ok := update[field]; !ok {
					t.Errorf("Expected the update to send [%s]", field)
				}
			}
			for _, field := range []string{"subdomains", "intermediates"} {
				if value, ok := update[field]; ok {
					t.Errorf("Expected the update to send no [%s] but got [%s]", field, value)
				}
			}
			if body := store.request(1).Body; len(body) != 0 {
				t.Errorf("Expected the delete to have no payload but got [%s]", body)
			}

			if deleted == nil || deleted.Certificate == nil || deleted.ID != 5 {
				t.Fatalf("Expected the answer of the update to be returned but got [%+v]", deleted)
			}
			if len(deleted.Subdomains) != 0 {
				t.Errorf("Expected the returned certificate to have no subdomains but got %v", deleted.Subdomains)
			}
			if deleted.Modified == nil || !deleted.Modified.Equal(modified) {
				t.Errorf("Expected the returned certificate to carry [%s] as modified but got [%v]", modified, deleted.Modified)
			}

			if cert.Subdomains == nil || len(cert.Subdomains) != 0 {
				t.Errorf("Expected the passed certificate to have an empty list of subdomains but got %#v", cert.Subdomains)
			}
			if cert.Modified.Equal(before.Time) || !cert.Modified.Equal(modified) {
				t.Errorf("Expected the passed certificate to take [%s] as modified but got [%s]", modified, cert.Modified)
			}
			if cert.Modified == deleted.Modified {
				t.Error("Expected the passed and the returned certificate not to share the modified value")
			}
			if len(cert.Intermediates) != 1 {
				t.Errorf("Expected the chain of the passed certificate to be left alone but got %d entries", len(cert.Intermediates))
			}
		})
	}
}

// TestDeleteSSLCertificateStopsAtARefusedUpdate passes a certificate with an outdated "modified"
// value. The update is refused, so nothing is deleted and the passed certificate stays as it was.
func TestDeleteSSLCertificateStopsAtARefusedUpdate(t *testing.T) {
	store := newSSLCertificateStore()
	api := newTestAPIWithHandler(t, store.ServeHTTP)

	cert := store.certificate()
	outdated := &types.DateTime{Time: cert.Modified.Add(-time.Hour)}
	cert.Modified = outdated

	deleted, err := api.DeleteSSLCertificateContext(context.Background(), cert, 1)

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("Expected the error of the refused update but got [%v]", err)
	}
	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Path != "modified" {
		t.Errorf("Expected the violation of the update but got %+v", apiErr.Violations)
	}
	if deleted != nil {
		t.Errorf("Expected a nil result but got [%+v]", deleted)
	}

	subdomains, _, gone, routes := store.state()
	if gone || len(subdomains) != 2 {
		t.Errorf("Expected the stored certificate to be untouched but got deleted [%t] and subdomains %v", gone, subdomains)
	}
	if expected := []string{sslCertificateUpdateRoute}; !slices.Equal(routes, expected) {
		t.Errorf("Expected the requests %v but got %v", expected, routes)
	}

	if len(cert.Subdomains) != 2 || cert.Modified != outdated {
		t.Errorf("Expected the passed certificate to stay as it was but got subdomains %v and modified [%s]", cert.Subdomains, cert.Modified)
	}
	if strings.Contains(err.Error(), "are removed") {
		t.Errorf("Expected the error of the update not to claim removed subdomains but got %q", err.Error())
	}
}

// TestDeleteSSLCertificateNeedsACertificate passes no certificate and a certificate without its
// attributes. Both have no ID to address, so the call fails before it sends anything.
func TestDeleteSSLCertificateNeedsACertificate(t *testing.T) {
	for name, cert := range map[string]*SSLCertificate{
		"nil":                nil,
		"without attributes": {Subdomains: []string{"www.example.com"}},
	} {
		t.Run(name, func(t *testing.T) {
			store := newSSLCertificateStore()
			api := newTestAPIWithHandler(t, store.ServeHTTP)

			deleted, err := api.DeleteSSLCertificateContext(context.Background(), cert, 1)

			if expected := "missing SSL certificate to delete"; err == nil || err.Error() != expected {
				t.Errorf("Expected the error %q but got [%v]", expected, err)
			}
			if deleted != nil {
				t.Errorf("Expected a nil result but got [%+v]", deleted)
			}
			if _, _, _, routes := store.state(); len(routes) != 0 {
				t.Errorf("Expected no request but got %v", routes)
			}
			if cert != nil && len(cert.Subdomains) != 1 {
				t.Errorf("Expected the passed certificate to stay as it was but got subdomains %v", cert.Subdomains)
			}
		})
	}
}

// TestDeleteSSLCertificateCanBeRepeatedAfterAFailedDelete lets the delete fail once after the
// update went through. The certificate then exists without subdomains and with a new "modified"
// value. The error has to say that the subdomains are gone and still has to hand out the answer of
// the API. Without the new value in the passed certificate the update of the second call is
// refused as outdated.
func TestDeleteSSLCertificateCanBeRepeatedAfterAFailedDelete(t *testing.T) {
	store := newSSLCertificateStore()
	store.failDeletes = 1
	api := newTestAPIWithHandler(t, store.ServeHTTP)

	cert := store.certificate()

	deleted, err := api.DeleteSSLCertificateContext(context.Background(), cert, 1)

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
		t.Fatalf("Expected the error of the failed delete but got [%v]", err)
	}
	if len(apiErr.Violations) != 1 || apiErr.Violations[0].Message != "The certificate could not be deleted." {
		t.Errorf("Expected the violation of the delete but got %+v", apiErr.Violations)
	}
	if prefix := "the subdomains of SSL certificate 5 are removed, the delete failed: "; err.Error() != prefix+apiErr.Error() {
		t.Errorf("Expected the error to start with %q and to end with the answer of the API but got %q", prefix, err.Error())
	}
	if deleted != nil {
		t.Errorf("Expected a nil result but got [%+v]", deleted)
	}

	subdomains, modified, gone, _ := store.state()
	if gone || len(subdomains) != 0 {
		t.Fatalf("Expected the certificate to exist without subdomains but got deleted [%t] and subdomains %v", gone, subdomains)
	}
	if len(cert.Subdomains) != 0 || !cert.Modified.Equal(modified) {
		t.Errorf("Expected the passed certificate to follow the update but got subdomains %v and modified [%s]", cert.Subdomains, cert.Modified)
	}

	deleted, err = api.DeleteSSLCertificateContext(context.Background(), cert, 1)
	if err != nil {
		t.Fatalf("Expected the second call not to fail but got [%s]", err.Error())
	}
	if deleted == nil || deleted.Certificate == nil || deleted.ID != 5 {
		t.Errorf("Expected the answer of the update to be returned but got [%+v]", deleted)
	}

	_, _, gone, routes := store.state()
	if !gone {
		t.Error("Expected the certificate to be deleted by the second call")
	}
	expected := []string{sslCertificateUpdateRoute, sslCertificateDeleteRoute, sslCertificateUpdateRoute, sslCertificateDeleteRoute}
	if !slices.Equal(routes, expected) {
		t.Errorf("Expected the requests %v but got %v", expected, routes)
	}
}

// TestDeleteSSLCertificateNeedsBothOperations removes one of the two operations from the method
// table. The call has to fail before it sends anything: an update without the delete after it
// would only take the subdomains away.
func TestDeleteSSLCertificateNeedsBothOperations(t *testing.T) {
	for _, operation := range []string{"updateSSLCertificate", "deleteSSLCertificate"} {
		t.Run(operation, func(t *testing.T) {
			store := newSSLCertificateStore()
			api := newTestAPIWithHandler(t, store.ServeHTTP)
			delete(api.methods, operation)

			cert := store.certificate()
			deleted, err := api.DeleteSSLCertificateContext(context.Background(), cert, 1)

			expected := "passed action [" + operation + "] is not supported"
			if err == nil || err.Error() != expected {
				t.Errorf("Expected the error %q but got [%v]", expected, err)
			}
			if deleted != nil {
				t.Errorf("Expected a nil result but got [%+v]", deleted)
			}
			if _, _, _, routes := store.state(); len(routes) != 0 {
				t.Errorf("Expected no request but got %v", routes)
			}
			if len(cert.Subdomains) != 2 {
				t.Errorf("Expected the passed certificate to stay as it was but got subdomains %v", cert.Subdomains)
			}
		})
	}
}

func TestDeleteSSLCertificateStopsOnACancelledContext(t *testing.T) {
	t.Run("before the update", func(t *testing.T) {
		store := newSSLCertificateStore()
		api := newTestAPIWithHandler(t, store.ServeHTTP)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		deleted, err := api.DeleteSSLCertificateContext(ctx, store.certificate(), 1)
		if !errors.Is(err, context.Canceled) || deleted != nil {
			t.Errorf("Expected the context error and a nil result but got [%v] and [%+v]", err, deleted)
		}
		if _, _, _, routes := store.state(); len(routes) != 0 {
			t.Errorf("Expected no request but got %v", routes)
		}
	})

	// The context ends once the answer of the update is read, so the delete is the first thing
	// that sees it.
	t.Run("between the update and the delete", func(t *testing.T) {
		store := newSSLCertificateStore()
		api := newTestAPIWithHandler(t, store.ServeHTTP)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		definition := api.methods["updateSSLCertificate"]
		decode := definition.ResponseDecodeFunc
		definition.ResponseDecodeFunc = func(resp *http.Response, definition APIMethod) (any, error) {
			defer cancel()

			return decode(resp, definition)
		}
		api.methods["updateSSLCertificate"] = definition

		cert := store.certificate()
		deleted, err := api.DeleteSSLCertificateContext(ctx, cert, 1)
		if !errors.Is(err, context.Canceled) || deleted != nil {
			t.Errorf("Expected the context error and a nil result but got [%v] and [%+v]", err, deleted)
		}

		subdomains, modified, gone, routes := store.state()
		if gone || len(subdomains) != 0 {
			t.Errorf("Expected the certificate to exist without subdomains but got deleted [%t] and subdomains %v", gone, subdomains)
		}
		if expected := []string{sslCertificateUpdateRoute}; !slices.Equal(routes, expected) {
			t.Errorf("Expected the requests %v but got %v", expected, routes)
		}
		if len(cert.Subdomains) != 0 || !cert.Modified.Equal(modified) {
			t.Errorf("Expected the passed certificate to follow the update but got subdomains %v and modified [%s]", cert.Subdomains, cert.Modified)
		}
	})
}

// TestDeleteSSLCertificateWithAnUpdateAnswerWithoutModified covers an answer of the update that
// names no "modified" value: the passed certificate keeps the one it has.
func TestDeleteSSLCertificateWithAnUpdateAnswerWithoutModified(t *testing.T) {
	answers := map[string]string{
		"without the certificate attributes": `{"error": false, "data": [{"subdomains": []}]}`,
		"without modified":                   `{"error": false, "data": [{"id": 5, "subdomains": []}]}`,
	}

	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			api, requests := newTestAPI(t, map[string]testResponse{
				sslCertificateUpdateRoute: {Status: http.StatusOK, Body: answer},
				sslCertificateDeleteRoute: {Status: http.StatusNoContent, Body: ""},
			})

			cert := newSSLCertificateFixture()
			cert.Modified = types.DateTimeNow()
			cert.Subdomains = []string{"example.com"}
			before := cert.Modified

			deleted, err := api.DeleteSSLCertificateContext(context.Background(), cert, 1)
			if err != nil {
				t.Fatalf("Expected not to get an error but got [%s]", err.Error())
			}
			if deleted == nil {
				t.Fatal("Expected the answer of the update to be returned")
			}
			if cert.Modified != before || len(cert.Subdomains) != 0 {
				t.Errorf("Expected the passed certificate to keep its modified value and lose its subdomains but got [%s] and %v", cert.Modified, cert.Subdomains)
			}
			if sent := requests.last(t); sent.Method != http.MethodDelete || sent.Path != "/domain/1/certificates/5" {
				t.Errorf("Expected DELETE /domain/1/certificates/5 but got %s %s", sent.Method, sent.Path)
			}
		})
	}
}
