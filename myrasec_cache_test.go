package myrasec

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func TestIsExpired(t *testing.T) {
	expired := responseCache{
		Key:     "1",
		Created: time.Now().Unix(),
		Expire:  time.Now().Unix() - 1,
		Body:    nil,
	}

	if !expired.isExpired() {
		t.Errorf("Expected that the cache is expired")
	}

	valid := responseCache{
		Key:     "1",
		Created: time.Now().Unix(),
		Expire:  time.Now().Add(time.Second * 1).Unix(),
		Body:    nil,
	}

	if valid.isExpired() {
		t.Errorf("Expected that the cache is valid/not expired")
	}
}

func TestInCache(t *testing.T) {
	api, _ := New("abc123", "123abc")
	api.EnableCaching()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://apiv2.myracloud.com/domains", nil)

	if api.inCache(req, APIMethod{}) {
		t.Errorf("Expected not to find the passed request in the cache")
	}

	api.cacheResponse(req, APIMethod{}, "CONTENT")

	if !api.inCache(req, APIMethod{}) {
		t.Errorf("Expected to find the passed request in the cache")
	}

	for k := range api.cache {
		api.RemoveFromCache(k)
	}

	if api.inCache(req, APIMethod{}) {
		t.Errorf("Expected not to find the passed request in the cache (cleared cache)")
	}
}

func TestFromCache(t *testing.T) {
	api, _ := New("abc123", "123abc")
	api.EnableCaching()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://apiv2.myracloud.com/domains", nil)
	api.cacheResponse(req, APIMethod{}, "CONTENT")

	v := api.fromCache(req, APIMethod{})
	if v != "CONTENT" {
		t.Errorf("Expected to get [%s] but got [%s]", "CONTENT", v)
	}

	for k := range api.cache {
		api.RemoveFromCache(k)
	}

	api.cacheTTL = -10
	api.cacheResponse(req, APIMethod{}, "CONTENT")

	v = api.fromCache(req, APIMethod{})
	if v != nil {
		t.Errorf("Expected not to get a expired cache result")
	}

	if len(api.cache) > 0 {
		t.Errorf("Expected not to have any element in the cache")
	}
}

func TestCacheResponse(t *testing.T) {
	api, _ := New("abc123", "123abc")

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://apiv2.myracloud.com/domains", nil)
	api.cacheResponse(req, APIMethod{}, "CONTENT")

	if len(api.cache) > 0 {
		t.Errorf("Expected not to have anything in the cache as caching is not enabled")
	}

	api.EnableCaching()
	api.cacheResponse(req, APIMethod{}, "CONTENT")

	if len(api.cache) != 1 {
		t.Errorf("Expected to have one single element in the cache but got %d", len(api.cache))
	}
}

// Two definitions that read one URL keep their own entry, an expired one leaves the other.
func TestCacheKeepsOneResponsePerDefinition(t *testing.T) {
	api, _ := New("abc123", "123abc")
	api.EnableCaching()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://apiv2.myracloud.com/tag/1/settings", nil)
	object := APIMethod{Name: "listTagSettings", Result: Settings{}}
	asMap := APIMethod{Name: "listTagSettingsMap", Result: map[string]any{}}

	api.cacheResponse(req, object, "OBJECT")
	if api.inCache(req, asMap) {
		t.Errorf("Expected the response of one definition not to be served to another one on the same URL")
	}

	api.cacheResponse(req, asMap, "MAP")
	if v := api.fromCache(req, object); v != "OBJECT" {
		t.Errorf("Expected to get [OBJECT] but got [%v]", v)
	}
	if v := api.fromCache(req, asMap); v != "MAP" {
		t.Errorf("Expected to get [MAP] but got [%v]", v)
	}
	if len(api.cache) != 1 {
		t.Errorf("Expected one cache key for the URL but got %d", len(api.cache))
	}

	api.cache[BuildCacheKey(req)][cacheVariant(object)].Expire = time.Now().Unix() - 1
	if api.inCache(req, object) {
		t.Errorf("Expected the expired entry not to be served")
	}
	if v := api.fromCache(req, asMap); v != "MAP" {
		t.Errorf("Expected the entry of the other definition to stay, got [%v]", v)
	}

	api.RemoveFromCache(BuildCacheKey(req))
	if api.inCache(req, asMap) || len(api.cache) != 0 {
		t.Errorf("Expected RemoveFromCache to remove everything cached for the URL")
	}
}

// Definitions without a name are told apart by the type they decode into.
func TestCacheVariant(t *testing.T) {
	if cacheVariant(APIMethod{Result: Settings{}}) == cacheVariant(APIMethod{Result: map[string]any{}}) {
		t.Errorf("Expected definitions with different result types to differ")
	}
	if cacheVariant(APIMethod{Name: "a", Result: Settings{}}) == cacheVariant(APIMethod{Name: "b", Result: Settings{}}) {
		t.Errorf("Expected definitions with different names to differ")
	}
}

func TestIsCachable(t *testing.T) {
	var req *http.Request

	req, _ = http.NewRequestWithContext(context.Background(), http.MethodGet, "https://apiv2.myracloud.com/domains", nil)
	if !isCachable(req) {
		t.Errorf("Expected the request to be cachable as it is [%s]", req.Method)
	}

	req, _ = http.NewRequestWithContext(context.Background(), http.MethodDelete, "https://apiv2.myracloud.com/domains", nil)
	if isCachable(req) {
		t.Errorf("Expected the request not to be cachable as it is [%s]", req.Method)
	}

	req, _ = http.NewRequestWithContext(context.Background(), http.MethodPost, "https://apiv2.myracloud.com/domains", nil)
	if isCachable(req) {
		t.Errorf("Expected the request not to be cachable as it is [%s]", req.Method)
	}

	req, _ = http.NewRequestWithContext(context.Background(), http.MethodPut, "https://apiv2.myracloud.com/domains", nil)
	if isCachable(req) {
		t.Errorf("Expected the request not to be cachable as it is [%s]", req.Method)
	}
}

func TestRemoveFromCache(t *testing.T) {
	api, _ := New("abc123", "123abc")
	api.EnableCaching()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://apiv2.myracloud.com/domains", nil)
	api.cacheResponse(req, APIMethod{}, "CONTENT")

	if len(api.cache) != 1 {
		t.Errorf("Expected to have a single element in the cache")
	}

	for k := range api.cache {
		api.RemoveFromCache(k)
	}

	if len(api.cache) != 0 {
		t.Errorf("Expected not to have any element in the cache")
	}
}

func TestPruneCache(t *testing.T) {
	api, _ := New("abc123", "123abc")
	api.EnableCaching()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://apiv2.myracloud.com/domains", nil)
	api.cacheResponse(req, APIMethod{}, "CONTENT")

	if len(api.cache) != 1 {
		t.Errorf("Expected to have a single element in the cache")
	}

	api.PruneCache()

	if len(api.cache) != 0 {
		t.Errorf("Expected not to have any element in the cache")
	}
}

func TestBuildCacheKey(t *testing.T) {
	api, _ := New("abc123", "123abc")
	api.EnableCaching()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://apiv2.myracloud.com/domains", nil)
	sha := BuildSHA256(req.URL.String())
	key := BuildCacheKey(req)

	if sha != key {
		t.Errorf("Expected to have key and sha the same value")
	}
}

// cacheTestServer answers every route of a DNS record with a canned body and records
// the methods it received.
func cacheTestServer(t *testing.T) (*API, func() []string) {
	t.Helper()

	return cacheTestServerWithHandler(t, nil)
}

// cacheTestServerWithHandler is cacheTestServer with a handler that runs after the request
// was recorded. The canned body is skipped when the handler returns true.
func cacheTestServerWithHandler(t *testing.T, handler func(w http.ResponseWriter, r *http.Request) bool) (*API, func() []string) {
	t.Helper()

	var mu sync.Mutex
	var received []string

	api := newTestAPIWithHandler(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		received = append(received, r.Method+" "+r.URL.Path)
		mu.Unlock()

		if handler != nil && handler(w, r) {
			return
		}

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
	api.EnableCaching()
	api.SetCachingTTL(60)

	return api, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), received...)
	}
}

// TestCacheServesRepeatedGET is the positive case: the second GET of the same URL is
// answered from the cache.
func TestCacheServesRepeatedGET(t *testing.T) {
	api, received := cacheTestServer(t)
	ctx := context.Background()

	for range 2 {
		if _, err := api.GetDNSRecordContext(ctx, 1, 5); err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
	}

	if got := received(); len(got) != 1 {
		t.Errorf("Expected the server to receive one GET but got %v", got)
	}
}

// TestNoCacheMethodSkipsCache covers both halves of APIMethod.NoCache: the response of a GET
// of such a method is not stored in the cache and the GET is not answered from an entry the
// cache holds for its URL.
func TestNoCacheMethodSkipsCache(t *testing.T) {
	api, received := cacheTestServer(t)
	ctx := context.Background()

	definition := api.methods["getDNSRecord"]
	definition.Action = fmt.Sprintf(definition.Action, 1, 5)
	definition.NoCache = true

	if _, err := api.call(ctx, definition, map[string]string{}); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(api.cache) != 0 {
		t.Errorf("Expected the response not to be stored in the cache but got %d entries", len(api.cache))
	}

	// The read of the cacheable method leaves an entry for the same URL in the cache.
	if _, err := api.GetDNSRecordContext(ctx, 1, 5); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if _, err := api.call(ctx, definition, map[string]string{}); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	want := []string{"GET /domain/1/dns-records/5", "GET /domain/1/dns-records/5", "GET /domain/1/dns-records/5"}
	if got := received(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the server to receive %v but got %v", want, got)
	}
}

// TestCacheNeverServesWrites is the regression test for writes on a URL that was read
// before: PUT and DELETE share the URL of the GET and must reach the API nonetheless.
func TestCacheNeverServesWrites(t *testing.T) {
	api, received := cacheTestServer(t)
	ctx := context.Background()

	rec, err := api.GetDNSRecordContext(ctx, 1, 5)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	updated, err := api.UpdateDNSRecordContext(ctx, rec, 1)
	if err != nil {
		t.Fatalf("Unexpected error updating: %v", err)
	}
	if updated.Value != "2.2.2.2" {
		t.Errorf("Expected the update to return the API response but got value [%s]", updated.Value)
	}

	if _, err := api.DeleteDNSRecordContext(ctx, rec, 1); err != nil {
		t.Fatalf("Unexpected error deleting: %v", err)
	}

	want := []string{"GET /domain/1/dns-records/5", "PUT /domain/1/dns-records/5", "DELETE /domain/1/dns-records/5"}
	if got := received(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the server to receive %v but got %v", want, got)
	}
}

// TestCacheNeverServesCreate covers the POST on a collection URL that was listed before.
func TestCacheNeverServesCreate(t *testing.T) {
	api, received := cacheTestServer(t)
	ctx := context.Background()

	if _, err := api.ListDNSRecordsContext(ctx, 1, map[string]string{}); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	created, err := api.CreateDNSRecordContext(ctx, &DNSRecord{Name: "www.example.com.", Value: "2.2.2.2", RecordType: "A", TTL: 300}, 1)
	if err != nil {
		t.Fatalf("Unexpected error creating: %v", err)
	}
	if created.ID != 5 {
		t.Errorf("Expected the created record from the API response but got ID [%d]", created.ID)
	}

	want := []string{"GET /domain/1/dns-records", "POST /domain/1/dns-records"}
	if got := received(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the server to receive %v but got %v", want, got)
	}
}

// TestWriteFlushesCache checks that a read after a write is not served from the cache.
func TestWriteFlushesCache(t *testing.T) {
	api, received := cacheTestServer(t)
	ctx := context.Background()

	rec, err := api.GetDNSRecordContext(ctx, 1, 5)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if _, err := api.UpdateDNSRecordContext(ctx, rec, 1); err != nil {
		t.Fatalf("Unexpected error updating: %v", err)
	}
	if _, err := api.GetDNSRecordContext(ctx, 1, 5); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	want := []string{"GET /domain/1/dns-records/5", "PUT /domain/1/dns-records/5", "GET /domain/1/dns-records/5"}
	if got := received(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the server to receive %v but got %v", want, got)
	}
}

// TestRejectedWriteFlushesCache checks that a write the API answered with an error
// flushes the cache like a successful one.
func TestRejectedWriteFlushesCache(t *testing.T) {
	api, received := cacheTestServerWithHandler(t, func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodPut {
			return false
		}

		w.WriteHeader(http.StatusBadRequest)
		return true
	})
	ctx := context.Background()

	rec, err := api.GetDNSRecordContext(ctx, 1, 5)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if _, err := api.UpdateDNSRecordContext(ctx, rec, 1); err == nil {
		t.Fatal("Expected the rejected update to return an error")
	}
	if _, err := api.GetDNSRecordContext(ctx, 1, 5); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	want := []string{"GET /domain/1/dns-records/5", "PUT /domain/1/dns-records/5", "GET /domain/1/dns-records/5"}
	if got := received(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the server to receive %v but got %v", want, got)
	}
}

// TestWriteWithoutAnswerFlushesCache covers a write whose answer never arrives: the API
// can have applied it nonetheless, so the cache is flushed.
func TestWriteWithoutAnswerFlushesCache(t *testing.T) {
	api, received := cacheTestServerWithHandler(t, func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodPut {
			return false
		}

		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Errorf("Unexpected error hijacking the connection: %v", err)
			return true
		}
		_ = conn.Close()

		return true
	})
	ctx := context.Background()

	rec, err := api.GetDNSRecordContext(ctx, 1, 5)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if _, err := api.UpdateDNSRecordContext(ctx, rec, 1); err == nil {
		t.Fatal("Expected the update without an answer to return an error")
	}
	if _, err := api.GetDNSRecordContext(ctx, 1, 5); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	want := []string{"GET /domain/1/dns-records/5", "PUT /domain/1/dns-records/5", "GET /domain/1/dns-records/5"}
	if got := received(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the server to receive %v but got %v", want, got)
	}
}

// TestWriteWhileCachingDisabledFlushesCache checks that an entry cached before
// DisableCaching is not served after EnableCaching when a write happened in between.
func TestWriteWhileCachingDisabledFlushesCache(t *testing.T) {
	api, received := cacheTestServer(t)
	ctx := context.Background()

	rec, err := api.GetDNSRecordContext(ctx, 1, 5)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	api.DisableCaching()
	if _, err := api.UpdateDNSRecordContext(ctx, rec, 1); err != nil {
		t.Fatalf("Unexpected error updating: %v", err)
	}
	api.EnableCaching()

	if _, err := api.GetDNSRecordContext(ctx, 1, 5); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	want := []string{"GET /domain/1/dns-records/5", "PUT /domain/1/dns-records/5", "GET /domain/1/dns-records/5"}
	if got := received(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the server to receive %v but got %v", want, got)
	}
}

// TestReadInFlightDuringWriteIsNotCached covers a GET that was sent before a write and is
// answered after it. Its response holds the state from before the write and must not be
// cached, the flush of the write happened before it arrived.
func TestReadInFlightDuringWriteIsNotCached(t *testing.T) {
	readSent := make(chan struct{})
	releaseRead := make(chan struct{})
	var firstRead sync.Once

	api, received := cacheTestServerWithHandler(t, func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == http.MethodGet {
			firstRead.Do(func() {
				close(readSent)
				<-releaseRead
			})
		}

		return false
	})
	ctx := context.Background()

	readDone := make(chan error, 1)
	go func() {
		_, err := api.GetDNSRecordContext(ctx, 1, 5)
		readDone <- err
	}()

	<-readSent
	_, err := api.UpdateDNSRecordContext(ctx, &DNSRecord{ID: 5, Name: "www.example.com.", Value: "2.2.2.2", RecordType: "A", TTL: 300}, 1)
	close(releaseRead)
	if err != nil {
		t.Fatalf("Unexpected error updating: %v", err)
	}
	if err := <-readDone; err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if _, err := api.GetDNSRecordContext(ctx, 1, 5); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	want := []string{"GET /domain/1/dns-records/5", "PUT /domain/1/dns-records/5", "GET /domain/1/dns-records/5"}
	if got := received(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the server to receive %v but got %v", want, got)
	}
}

// sharedReadServer is cacheTestServerWithHandler for the tests of the shared reads. The
// server holds the first GET until release is called and answers it with the result of
// first when that is set. sent is closed when that GET arrived. The client waits for no
// rate limit, so the callers that send their own request do not line up.
func sharedReadServer(t *testing.T, first func(w http.ResponseWriter) bool) (api *API, received func() []string, sent chan struct{}, release func()) {
	t.Helper()

	sent = make(chan struct{})
	held := make(chan struct{})
	var released sync.Once
	release = func() { released.Do(func() { close(held) }) }

	// The later requests must not wait for the first one, so no sync.Once around the wait.
	var later atomic.Bool
	api, received = cacheTestServerWithHandler(t, func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodGet || later.Swap(true) {
			return false
		}

		close(sent)
		<-held

		return first != nil && first(w)
	})
	api.limiter = rate.NewLimiter(rate.Inf, 1)
	// A test that fails early must not leave the server waiting for its handler. Registered
	// after the server, so it runs before the server is closed.
	t.Cleanup(release)

	return api, received, sent, release
}

// sharedReadSettle gives the callers that were started time to reach the read that is on
// its way. A caller that is late is served by the cache or sends its own request, so the
// tests hold either way. The wait makes them cover the callers that wait.
const sharedReadSettle = 50 * time.Millisecond

// TestConcurrentReadsShareOneRequest covers callers that ask for the same URL side by side:
// all of them miss the cache, one sends the request and the others get its response.
func TestConcurrentReadsShareOneRequest(t *testing.T) {
	const callers = 8

	api, received, sent, release := sharedReadServer(t, nil)
	ctx := context.Background()

	records := make([]*DNSRecord, callers)
	errs := make([]error, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Go(func() {
			records[i], errs[i] = api.GetDNSRecordContext(ctx, 1, 5)
		})
	}

	<-sent
	time.Sleep(sharedReadSettle)
	release()
	wg.Wait()

	for i := range callers {
		if errs[i] != nil || records[i] == nil || records[i].ID != 5 {
			t.Errorf("Caller %d got record %v and error %v, expected the record 5", i, records[i], errs[i])
		}
	}
	if got := received(); len(got) != 1 {
		t.Errorf("Expected the server to receive one GET but got %v", got)
	}
}

// TestReadsOfOtherURLsAreNotShared covers that only the callers of the same URL share a
// request.
func TestReadsOfOtherURLsAreNotShared(t *testing.T) {
	api, received, sent, release := sharedReadServer(t, nil)
	ctx := context.Background()

	held := make(chan error, 1)
	go func() {
		_, err := api.GetDNSRecordContext(ctx, 1, 5)
		held <- err
	}()
	<-sent

	// The read of another record is answered while the first one is still held.
	if _, err := api.GetDNSRecordContext(ctx, 1, 6); err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	release()
	if err := <-held; err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	want := []string{"GET /domain/1/dns-records/5", "GET /domain/1/dns-records/6"}
	if got := received(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the server to receive %v but got %v", want, got)
	}
}

// TestReadAfterWriteDoesNotShareEarlierRead covers a GET that arrives after a write while a
// GET of the same URL from before the write is still on its way. The earlier response can
// hold the state from before the write, so the later caller must send its own request.
func TestReadAfterWriteDoesNotShareEarlierRead(t *testing.T) {
	const before, after = "1.1.1.1", "2.2.2.2"
	record := func(value string) string {
		return fmt.Sprintf(`{"error":false,"data":[{"id":5,"name":"www.example.com.","value":%q,"recordType":"A","ttl":300}]}`, value)
	}

	sent := make(chan struct{})
	held := make(chan struct{})
	var released sync.Once
	release := func() { released.Do(func() { close(held) }) }

	var later atomic.Bool
	api, received := cacheTestServerWithHandler(t, func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodGet {
			return false
		}

		// The first GET reads the record before the write and is answered after it.
		value := after
		if !later.Swap(true) {
			value = before
			close(sent)
			<-held
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(record(value)))

		return true
	})
	api.limiter = rate.NewLimiter(rate.Inf, 1)
	t.Cleanup(release)
	ctx := context.Background()

	early := make(chan *DNSRecord, 1)
	go func() {
		got, _ := api.GetDNSRecordContext(ctx, 1, 5)
		early <- got
	}()
	<-sent

	if _, err := api.UpdateDNSRecordContext(ctx, &DNSRecord{ID: 5, Name: "www.example.com.", Value: after, RecordType: "A", TTL: 300}, 1); err != nil {
		t.Fatalf("Unexpected error updating: %v", err)
	}

	late := make(chan *DNSRecord, 1)
	go func() {
		got, _ := api.GetDNSRecordContext(ctx, 1, 5)
		late <- got
	}()

	select {
	case got := <-late:
		if got == nil || got.Value != after {
			t.Errorf("Expected the read after the write to return the value %s but got %v", after, got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("The read after the write waited for the read from before it")
	}

	release()
	if got := <-early; got == nil || got.Value != before {
		t.Errorf("Expected the read from before the write to return the value %s but got %v", before, got)
	}

	// The cache holds the response of the read after the write, not the earlier one that
	// arrived later.
	got, err := api.GetDNSRecordContext(ctx, 1, 5)
	if err != nil || got.Value != after {
		t.Errorf("Expected the cache to hold the value %s but got %v and error %v", after, got, err)
	}

	want := []string{"GET /domain/1/dns-records/5", "PUT /domain/1/dns-records/5", "GET /domain/1/dns-records/5"}
	if got := received(); !reflect.DeepEqual(got, want) {
		t.Errorf("Expected the server to receive %v but got %v", want, got)
	}
}

// TestFailedReadIsNotShared covers a read that ends with an error while others wait for it.
// The error is not passed on: every caller that waited sends its own request.
func TestFailedReadIsNotShared(t *testing.T) {
	const waiting = 3

	api, received, sent, release := sharedReadServer(t, func(w http.ResponseWriter) bool {
		w.WriteHeader(http.StatusInternalServerError)
		return true
	})
	ctx := context.Background()

	failed := make(chan error, 1)
	go func() {
		_, err := api.GetDNSRecordContext(ctx, 1, 5)
		failed <- err
	}()
	<-sent

	errs := make([]error, waiting)
	var wg sync.WaitGroup
	for i := range waiting {
		wg.Go(func() {
			_, errs[i] = api.GetDNSRecordContext(ctx, 1, 5)
		})
	}

	time.Sleep(sharedReadSettle)
	release()
	wg.Wait()

	var apiErr *APIError
	if err := <-failed; !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected the held read to fail with the status 500 but got %v", err)
	}
	for i, err := range errs {
		if err != nil {
			t.Errorf("Caller %d got the error %v, expected it to succeed with its own request", i, err)
		}
	}
	if got := received(); len(got) != 1+waiting {
		t.Errorf("Expected the server to receive %d GET but got %v", 1+waiting, got)
	}
}

// TestCancelledReadIsNotShared covers the caller that sends the request and gives up: the
// callers that wait for it have their own context and must not fail with its error.
func TestCancelledReadIsNotShared(t *testing.T) {
	api, received, sent, release := sharedReadServer(t, nil)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cancelled := make(chan error, 1)
	go func() {
		_, err := api.GetDNSRecordContext(ctx, 1, 5)
		cancelled <- err
	}()
	<-sent

	waited := make(chan error, 1)
	go func() {
		_, err := api.GetDNSRecordContext(context.Background(), 1, 5)
		waited <- err
	}()

	time.Sleep(sharedReadSettle)
	cancel()

	if err := <-cancelled; !errors.Is(err, context.Canceled) {
		t.Errorf("Expected the cancelled read to fail with context.Canceled but got %v", err)
	}
	if err := <-waited; err != nil {
		t.Errorf("Expected the caller that waited to succeed with its own request but got %v", err)
	}
	release()

	if got := received(); len(got) != 2 {
		t.Errorf("Expected the server to receive two GET but got %v", got)
	}
}

// TestWaitForSharedReadEndsWithContext covers a caller whose context ends while it waits
// for the read of another caller.
func TestWaitForSharedReadEndsWithContext(t *testing.T) {
	api, received, sent, release := sharedReadServer(t, nil)

	held := make(chan error, 1)
	go func() {
		_, err := api.GetDNSRecordContext(context.Background(), 1, 5)
		held <- err
	}()
	<-sent

	ctx, cancel := context.WithTimeout(context.Background(), sharedReadSettle)
	defer cancel()
	if _, err := api.GetDNSRecordContext(ctx, 1, 5); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Expected context.DeadlineExceeded but got %v", err)
	}

	release()
	if err := <-held; err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if got := received(); len(got) != 1 {
		t.Errorf("Expected the server to receive one GET but got %v", got)
	}
}

// TestReadsAreNotSharedWithoutCaching covers that a client without caching sends every
// request: its callers did not ask for a response another caller gets as well.
func TestReadsAreNotSharedWithoutCaching(t *testing.T) {
	const callers = 3

	var arrived sync.WaitGroup
	arrived.Add(callers)
	all := make(chan struct{})
	go func() {
		arrived.Wait()
		close(all)
	}()

	api, received := cacheTestServerWithHandler(t, func(http.ResponseWriter, *http.Request) bool {
		arrived.Done()
		// Every request is held until all of them arrived. With a shared read only one would.
		select {
		case <-all:
		case <-time.After(5 * time.Second):
		}

		return false
	})
	api.DisableCaching()
	api.limiter = rate.NewLimiter(rate.Inf, 1)

	var wg sync.WaitGroup
	for range callers {
		wg.Go(func() {
			_, _ = api.GetDNSRecordContext(context.Background(), 1, 5)
		})
	}
	wg.Wait()

	if got := received(); len(got) != callers {
		t.Errorf("Expected the server to receive %d GET but got %v", callers, got)
	}
}
