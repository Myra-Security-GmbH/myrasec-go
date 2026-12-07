package myrasec

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// languageTestServer answers every request like the DNS record routes do and records the
// method and the raw query of what it received.
func languageTestServer(t *testing.T) (*API, func() []string) {
	t.Helper()

	var mu sync.Mutex
	var received []string

	api := newTestAPIWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		received = append(received, r.Method+" "+r.URL.RawQuery)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"error":false,"data":[{"id":5,"name":"www.example.com.","value":"1.1.1.1","recordType":"A","ttl":300}]}`))
		default:
			_, _ = w.Write([]byte(`{"error":false,"targetObject":[{"id":5,"name":"www.example.com.","value":"2.2.2.2","recordType":"A","ttl":300}]}`))
		}
	})

	return api, func() []string {
		mu.Lock()
		defer mu.Unlock()
		got := append([]string(nil), received...)
		received = nil
		return got
	}
}

// languages returns the values of the query parameter "language" of a recorded request.
func languages(t *testing.T, recorded string) []string {
	t.Helper()

	_, rawQuery, _ := strings.Cut(recorded, " ")
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		t.Fatalf("Unexpected query [%s]: %s", rawQuery, err)
	}

	return query["language"]
}

func TestLanguageIsSentWithEveryRequest(t *testing.T) {
	api, received := languageTestServer(t)
	if err := api.SetLanguage("de"); err != nil {
		t.Fatalf("Unexpected error: %s", err)
	}

	record := &DNSRecord{ID: 5, Name: "www.example.com.", Value: "2.2.2.2", RecordType: "A", TTL: 300}
	calls := map[string]func() error{
		"GET without parameters": func() error { _, err := api.ListDNSRecords(1, nil); return err },
		"GET with parameters": func() error {
			_, err := api.ListDNSRecords(1, map[string]string{"pageSize": "1", "search": "a b&c"})
			return err
		},
		"POST": func() error {
			_, err := api.CreateDNSRecord(&DNSRecord{Name: "www", Value: "2.2.2.2", RecordType: "A", TTL: 300}, 1)
			return err
		},
		"PUT":    func() error { _, err := api.UpdateDNSRecord(record, 1); return err },
		"DELETE": func() error { _, err := api.DeleteDNSRecord(record, 1); return err },
	}

	for name, call := range calls {
		if err := call(); err != nil {
			t.Errorf("%s: unexpected error: %s", name, err)
		}

		got := received()
		if len(got) != 1 {
			t.Errorf("%s: expected one request but got %v", name, got)
			continue
		}

		if values := languages(t, got[0]); len(values) != 1 || values[0] != "de" {
			t.Errorf("%s: expected the request to carry language=de once, got [%s]", name, got[0])
		}
	}
}

// The other parameters of a call arrive unchanged next to the language.
func TestLanguageKeepsTheQueryOfTheCall(t *testing.T) {
	api, received := languageTestServer(t)
	_ = api.SetLanguage("de")

	if _, err := api.ListDNSRecords(1, map[string]string{"pageSize": "1", "search": "a b&c"}); err != nil {
		t.Fatalf("Unexpected error: %s", err)
	}

	got := received()
	if len(got) != 1 || got[0] != "GET pageSize=1&search=a+b%26c&language=de" {
		t.Errorf("Expected the parameters of the call followed by the language, got %v", got)
	}

	// A query that is part of the route (settings?flat) stays as it is.
	u, _ := url.Parse("https://apiv2.myracloud.com/domain/1/www.example.com/settings?flat")
	api.addLanguage(u)
	if u.RawQuery != "flat&language=de" {
		t.Errorf("Expected [flat&language=de] but got [%s]", u.RawQuery)
	}
}

func TestLanguageIsNotSent(t *testing.T) {
	api, received := languageTestServer(t)

	check := func(name string, params map[string]string, want []string) {
		t.Helper()

		if _, err := api.ListDNSRecords(1, params); err != nil {
			t.Fatalf("%s: unexpected error: %s", name, err)
		}

		got := received()
		if len(got) != 1 {
			t.Fatalf("%s: expected one request but got %v", name, got)
		}

		values := languages(t, got[0])
		if len(values) != len(want) || (len(want) == 1 && values[0] != want[0]) {
			t.Errorf("%s: expected the languages %v but got [%s]", name, want, got[0])
		}
	}

	check("default language", nil, nil)

	_ = api.SetLanguage("de")
	_ = api.SetLanguage("en")
	check("back to the default language", map[string]string{"pageSize": "1"}, nil)

	// The field is exported and can hold anything, only listed languages are sent.
	api.Language = "fr&page=2"
	check("language that is not supported", nil, nil)

	_ = api.SetLanguage("de")
	check("parameter of the call wins", map[string]string{"language": "en"}, []string{"en"})
}

// The cache key is the URL, which holds the language: a read in another language is not
// answered from the cache.
func TestLanguageHasItsOwnCacheEntries(t *testing.T) {
	api, received := languageTestServer(t)
	api.EnableCaching()

	read := func() {
		t.Helper()
		if _, err := api.ListDNSRecords(1, nil); err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}
	}

	read()
	read()
	_ = api.SetLanguage("de")
	read()
	read()

	if got := received(); len(got) != 2 {
		t.Errorf("Expected one request per language, got %v", got)
	}
}

// With an API key the query is part of the signed string, the language has to be in it
// before the request is signed.
func TestLanguageIsPartOfTheSignedRequest(t *testing.T) {
	var query, authorization string

	api := newTestAPIWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		query, authorization = r.URL.RawQuery, r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"error":false,"data":[]}`))
	})
	api.token, api.key, api.secret = "", "abc123", "123abc"
	_ = api.SetLanguage("de")

	if _, err := api.ListDNSRecords(1, nil); err != nil {
		t.Fatalf("Unexpected error: %s", err)
	}

	if query != "language=de" || authorization == "" {
		t.Errorf("Expected a signed request with the query [language=de], got [%s] (signed: %t)", query, authorization != "")
	}
}
