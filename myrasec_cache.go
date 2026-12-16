package myrasec

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// responseCache holds a cached HTTP response with expiration metadata.
type responseCache struct {
	Key     string
	Created int64
	Expire  int64
	Body    any
}

// isExpired checks if the cached response is expired
func (c *responseCache) isExpired() bool {
	return c.Expire < time.Now().Unix()
}

// cacheVariant names what a method definition makes of a response: its name and the type
// it decodes into. The cache stores decoded responses, so two definitions that read the
// same URL and decode it differently (listTagSettings and listTagSettingsMap) must not get
// each other's entry.
func cacheVariant(definition APIMethod) string {
	return fmt.Sprintf("%s\x00%T", definition.Name, definition.Result)
}

// inCache reports whether a valid (unexpired, non-empty) response of the passed definition
// for the passed request is stored in the cache.
func (api *API) inCache(req *http.Request, definition APIMethod) bool {
	return api.fromCache(req, definition) != nil
}

// fromCache returns the cached response of the passed definition for the passed request,
// or nil when there is none or the entry expired. An expired entry is removed. Lookup,
// expiry check and removal happen under one lock so a concurrent flush cannot slip in
// between.
func (api *API) fromCache(req *http.Request, definition APIMethod) any {
	s := BuildCacheKey(req)
	variant := cacheVariant(definition)

	api.muCache.Lock()
	defer api.muCache.Unlock()

	c, ok := api.cache[s][variant]
	if !ok {
		return nil
	}

	if c.isExpired() {
		delete(api.cache[s], variant)
		if len(api.cache[s]) == 0 {
			delete(api.cache, s)
		}
		return nil
	}

	return c.Body
}

// sharedRead is a cachable GET that is on its way. Callers of the same request that arrive
// in the meantime wait for it instead of sending the request again, see startRead.
type sharedRead struct {
	// done is closed when the read ended. res is set before that.
	done chan struct{}
	// generation is the generation of the cache the read started in
	generation uint64
	// res is the response of the read, nil when it brought none
	res any
}

// sharedReadKey names the reads that can share a response: the same URL, decoded by the
// same method definition, like the entries of the cache.
func sharedReadKey(req *http.Request, definition APIMethod) string {
	return BuildCacheKey(req) + "\x00" + cacheVariant(definition)
}

// startRead decides how a cachable GET gets its response. A response the cache holds is
// returned at once. Otherwise the caller either waits for a read of the same request that
// is on its way or becomes the one that sends it.
//
// Callers that run side by side, like the refresh of many objects that are read from the
// same list, all miss the cache at the same moment. Without this they would each wait for
// the rate limiter and send the same request, one after the other.
//
// The results:
//   - res or err is set: the response of the cache or of the read the caller waited for, or
//     the error of the context of the caller, which ended the wait.
//   - read is set: the caller sends the request and has to end the read with endRead.
//   - nothing is set: the read the caller waited for brought no response. The caller sends
//     its own request, an error is not shared: it can come from the context of the other
//     caller, and a failure that is passed on would fail callers that had succeeded alone.
//
// generation is the generation of the cache the request of the caller belongs to.
//
// A caller only waits for a read of the current generation of the cache. Every write
// starts a new one. A read that was on its way before the write can hold the state from
// before it, so a caller that arrives after the write sends its own request and callers
// after it wait for that one.
func (api *API) startRead(ctx context.Context, req *http.Request, definition APIMethod) (res any, read *sharedRead, generation uint64, err error) {
	if res := api.fromCache(req, definition); res != nil {
		return res, nil, 0, nil
	}

	key := sharedReadKey(req, definition)

	api.muCache.Lock()
	running, ok := api.reads[key]
	if !ok || running.generation != api.cacheGen {
		read = &sharedRead{done: make(chan struct{}), generation: api.cacheGen}
		if api.reads == nil {
			api.reads = make(map[string]*sharedRead)
		}
		api.reads[key] = read
		api.muCache.Unlock()

		return nil, read, read.generation, nil
	}
	api.muCache.Unlock()

	select {
	case <-running.done:
	case <-ctx.Done():
		return nil, nil, 0, ctx.Err()
	}

	if running.res != nil {
		return running.res, nil, 0, nil
	}

	return nil, nil, api.cacheGeneration(), nil
}

// endRead ends a read that startRead handed out and passes its response on to the callers
// that wait for it. A nil response tells them to send their own request.
func (api *API) endRead(req *http.Request, definition APIMethod, read *sharedRead, res any) {
	key := sharedReadKey(req, definition)

	api.muCache.Lock()
	// After a write the entry can belong to a later read of the same request.
	if api.reads[key] == read {
		delete(api.reads, key)
	}
	api.muCache.Unlock()

	read.res = res
	close(read.done)
}

// cacheGeneration returns the current generation of the cache. Every flush and every
// removal of an entry starts a new one.
func (api *API) cacheGeneration() uint64 {
	api.muCache.Lock()
	defer api.muCache.Unlock()

	return api.cacheGen
}

// cacheResponse stores the response body of the passed definition in the cache
func (api *API) cacheResponse(req *http.Request, definition APIMethod, resp any) {
	api.cacheResponseOfGeneration(req, definition, resp, api.cacheGeneration())
}

// cacheResponseOfGeneration stores the response body in the cache, unless the cache was
// flushed since the passed generation was read. A caller reads the generation before it
// sends the request. A response that was requested before a flush can hold the state from
// before the write that caused the flush, it must not come back into the cache.
func (api *API) cacheResponseOfGeneration(req *http.Request, definition APIMethod, resp any, generation uint64) {
	if !api.caching {
		return
	}

	s := BuildCacheKey(req)
	api.muCache.Lock()
	defer api.muCache.Unlock()

	if api.cacheGen != generation {
		return
	}

	if api.cache[s] == nil {
		api.cache[s] = make(map[string]*responseCache)
	}

	api.cache[s][cacheVariant(definition)] = &responseCache{
		Key:     s,
		Created: time.Now().Unix(),
		Expire:  time.Now().Add(time.Second * time.Duration(api.cacheTTL)).Unix(),
		Body:    resp,
	}
}

// isCachable checks if the passed request is cachable - only GET requests are cachable right now
func isCachable(req *http.Request) bool {
	return req.Method == http.MethodGet
}

// RemoveFromCache removes what is cached for a single URL, see BuildCacheKey for the key
func (api *API) RemoveFromCache(s string) {
	api.muCache.Lock()
	delete(api.cache, s)
	api.cacheGen++
	api.muCache.Unlock()
}

// PruneCache removes all entries from the response cache.
func (api *API) PruneCache() {
	api.muCache.Lock()
	api.cache = make(map[string]map[string]*responseCache)
	api.cacheGen++
	api.muCache.Unlock()
}

// BuildCacheKey generates a SHA256 hash from the request URL to use as a cache key. The
// cache keeps the responses of a URL under this key, one per method definition that read it.
func BuildCacheKey(req *http.Request) string {
	return BuildSHA256(req.URL.String())
}
