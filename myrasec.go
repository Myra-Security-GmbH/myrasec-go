package myrasec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/Myra-Security-GmbH/signature"
)

const (
	// APIBaseURL is the base URL template for the MYRA API.
	APIBaseURL = "https://apiv2.myracloud.com/%s"
	// DefaultAPILanguage is the default language for API responses.
	DefaultAPILanguage = "en"
	// DefaultAPIUserAgent is the default User-Agent header sent with API requests.
	DefaultAPIUserAgent = "myrasec-go"
	// DefaultCachingTTL is the default cache time-to-live in seconds.
	DefaultCachingTTL = 10
	// DefaultRetryCount is the default number of total attempts for a request.
	DefaultRetryCount = 1
	// DefaultRetrySleep is the default base in seconds of the wait between the attempts of a
	// retried request, see SetRetrySleep and the Retries section in docs/setup.md.
	DefaultRetrySleep = 0
	// DefaultRateLimit is the default number of requests per second a client sends at most,
	// see SetRateLimit.
	DefaultRateLimit = 5
	// ErrorMsgRateLimitReached is the error message returned when the rate limiter blocks a request.
	ErrorMsgRateLimitReached = "rate limit reached - too many requests"
)

// APILanguages defines the supported languages for API responses.
var APILanguages = map[string]bool{
	"en": true,
	"de": true,
}

// API holds the configuration for the current API client.
type API struct {
	BaseURL   string
	Language  string
	UserAgent string

	key    string
	secret string
	token  string

	cache    map[string]map[string]*responseCache
	cacheGen uint64
	// reads are the cachable GET requests that are on their way, see startRead
	reads    map[string]*sharedRead
	muCache  *sync.Mutex
	caching  bool
	cacheTTL int

	headers http.Header
	client  *http.Client
	limiter *rate.Limiter

	// insecureHTTP allows requests to plain HTTP endpoints outside the local machine.
	insecureHTTP bool
	maxRetries   int
	retrySleep   int

	methods map[string]APIMethod
}

// Response defines a response, returned by the MYRA API
type Response struct {
	Error         bool         `json:"error,omitempty"`
	ViolationList []*Violation `json:"violationList,omitempty"`
	ErrorMessage  string       `json:"errorMessage,omitempty"`
	WarningList   []*Warning   `json:"warningList,omitempty"`
	TargetObject  []any        `json:"targetObject,omitempty"`
	Data          []any        `json:"data,omitempty"`
	List          []any        `json:"list,omitempty"`
	Result        []any        `json:"result,omitempty"`
	Page          int          `json:"page,omitempty"`
	Count         int          `json:"count,omitempty"`
	PageSize      int          `json:"pageSize,omitempty"`
	Domain        []any        `json:"domain,omitempty"`
}

// Violation defines a violation VO, returned by the MYRA API.
// Code identifies the kind of violation independent of the language of the message. It is set
// on the validation errors of many endpoints, not only the SSL certificate upload (for example
// DOMAIN_NAME_REQUIRED when a domain is created without a name), and the API attaches the
// Translations of the message to such coded violations as well. Parameters are mostly set by the
// SSL certificate upload. Each field is empty when the API sent none.
type Violation struct {
	Path         string                             `json:"propertyPath,omitempty"`
	Message      string                             `json:"message,omitempty"`
	Code         string                             `json:"code,omitempty"`
	Translations map[string]string                  `json:"translations,omitempty"`
	Parameters   SSLCertificateValidationParameters `json:"parameters,omitempty"`
}

// Warning defines a warning VO, returned by the MYRA API next to a successful result.
// It carries the same fields as a Violation; a warning never fails the request.
type Warning struct {
	Path         string                             `json:"propertyPath,omitempty"`
	Message      string                             `json:"message,omitempty"`
	Code         string                             `json:"code,omitempty"`
	Translations map[string]string                  `json:"translations,omitempty"`
	Parameters   SSLCertificateValidationParameters `json:"parameters,omitempty"`
}

// APIError is returned when the MYRA API rejects a request, either with a non-successful
// HTTP status code or with an error envelope (error: true) in a successful response.
// Use errors.As to inspect the status code, e.g. to detect a 403 that the API returns
// when the organization lacks a feature or the user lacks a permission.
//
// ValidateSSLCertificateContext is the exception to the error envelope rule: the API
// answers an upload it would refuse with a successful status, error: true and the
// validation result. The function then returns that result with Valid false and a nil
// error, not an APIError. Check Valid and Findings of the result there. Of the answers
// with a successful status, only an error envelope without a result is returned as an
// APIError.
type APIError struct {
	// StatusCode is the HTTP status code of the response.
	StatusCode int
	// ErrorMessage is the errorMessage attribute of the API response, if the response carried one.
	ErrorMessage string
	// Violations are the violationList entries of the API response, if the response carried any.
	Violations []*Violation
	// Warnings are the warningList entries of the API response. A rejected SSL certificate upload
	// returns its warnings next to the blocking violations, so they can be shown together.
	Warnings []*Warning
	// Body is the raw response body of a non-successful response. It is empty for access
	// denied responses (the API answers them without a body) and for error envelopes in
	// successful responses.
	Body string
}

// Error formats the status code and, when present, the violations and error message of the
// response. An error envelope in a successful response renders the violations and message only.
func (e *APIError) Error() string {
	detail := formatAPIErrorMessage(e.ErrorMessage, e.Violations)

	if e.StatusCode < http.StatusBadRequest {
		if detail == "" {
			return "The API returned an error."
		}

		return detail
	}

	msg := fmt.Sprintf("%s (%d)", http.StatusText(e.StatusCode), e.StatusCode)
	if detail == "" {
		return msg
	}

	return fmt.Sprintf("%s:\n%s", msg, detail)
}

// newAPIError builds an APIError from a non-successful response. The API answers access
// denied with an empty body and proxies may answer with HTML, so a body that is empty or
// not a JSON error envelope yields an APIError carrying the status code and the raw body only.
func newAPIError(resp *http.Response) *APIError {
	apiErr := &APIError{StatusCode: resp.StatusCode}

	body, err := io.ReadAll(resp.Body)
	if err != nil || len(bytes.TrimSpace(body)) == 0 {
		return apiErr
	}

	apiErr.Body = string(body)

	var res Response
	if err := json.Unmarshal(body, &res); err != nil {
		return apiErr
	}

	apiErr.ErrorMessage = res.ErrorMessage
	apiErr.Violations = res.ViolationList
	apiErr.Warnings = res.WarningList

	return apiErr
}

// newAPIErrorFromEnvelope builds an APIError from the error envelope (error: true) of a
// response whose status code was successful.
func newAPIErrorFromEnvelope(statusCode int, errorMessage string, violations []*Violation) *APIError {
	return &APIError{
		StatusCode:   statusCode,
		ErrorMessage: errorMessage,
		Violations:   violations,
	}
}

// New returns a new MYRA API Client
func New(key, secret string) (*API, error) {
	if key == "" || secret == "" {
		return nil, errors.New("missing API credentials")
	}

	return buildApi(key, secret, ""), nil
}

// NewWithToken returns a new MYRA API Client using API token authentication.
func NewWithToken(token string) (*API, error) {
	if token == "" {
		return nil, errors.New("missing API token")
	}

	return buildApi("", "", token), nil
}

func buildApi(key, secret, token string) *API {
	return &API{
		BaseURL:    getEnvOrDefault("MYRASEC_GO_BASE_URL", APIBaseURL),
		Language:   getEnvOrDefault("MYRASEC_GO_LANGUAGE", DefaultAPILanguage),
		UserAgent:  getEnvOrDefault("MYRASEC_GO_USER_AGENT", DefaultAPIUserAgent),
		key:        key,
		secret:     secret,
		token:      token,
		cache:      make(map[string]map[string]*responseCache),
		muCache:    &sync.Mutex{},
		caching:    false,
		cacheTTL:   0,
		headers:    make(http.Header),
		client:     &http.Client{Timeout: 30 * time.Second, CheckRedirect: checkRedirect},
		limiter:    newLimiter(DefaultRateLimit),
		maxRetries: DefaultRetryCount,
		retrySleep: DefaultRetrySleep,
		methods:    initializeMethods(),
	}
}

// EnableCaching enables the response cache with a TTL of DefaultCachingTTL seconds.
//
// Only the decoded responses of GET requests are cached, keyed by the request URL and the
// method that decoded them. A cached response is served for a GET of the same method and
// URL until its TTL expires; no other request is ever answered from the cache. Every request other than GET flushes the
// whole cache once it was sent, whatever its outcome, so a read that follows a write of
// this client is not answered with a response from before that write.
//
// Callers that ask for the same URL with the same method side by side share one request:
// the first one sends it and the others wait for its response instead of sending the
// request again. A caller that arrives after a write of this client does not wait for a
// request from before that write, and an error is never shared: after a failed request
// every caller that waited sends its own.
//
// A GET of a method with NoCache set, like the export of the audit log, is neither cached
// nor answered from the cache, and its callers share no request.
func (api *API) EnableCaching() {
	api.caching = true
	api.cacheTTL = DefaultCachingTTL
}

// DisableCaching disables the response cache. Entries already cached are not served
// while the cache is disabled. They stay in memory until PruneCache is called or the
// next request other than GET flushes them.
func (api *API) DisableCaching() {
	api.caching = false
	api.cacheTTL = 0
}

// SetCachingTTL sets the TTL (in seconds) of new cache entries. Call it after
// EnableCaching, which resets the TTL to DefaultCachingTTL. Entries already cached keep
// their TTL.
func (api *API) SetCachingTTL(ttl int) {
	api.cacheTTL = ttl
}

// SetUserAgent sets the User-Agent for the API.
func (api *API) SetUserAgent(userAgent string) {
	api.UserAgent = userAgent
}

// SetLanguage changes the language the API answers in: the messages of violations and
// warnings and the translated fields of some objects. The client sends it with every
// request as the query parameter "language". The default language is not sent, the API
// answers in it by itself. A parameter "language" passed to a single call wins over it.
func (api *API) SetLanguage(language string) error {
	if _, ok := APILanguages[language]; !ok {
		return fmt.Errorf("passed language [\"%s\"] is not supported", language)
	}

	api.Language = language

	return nil
}

// addLanguage adds the language of the client to the query of the passed URL. It leaves the
// URL alone for the default language, for a language APILanguages does not list (the
// Language field can be set without SetLanguage) and when the caller passed the parameter.
// The parameter is appended to the raw query, the rest of the query stays as it was built.
func (api *API) addLanguage(u *url.URL) {
	if api.Language == DefaultAPILanguage || !APILanguages[api.Language] || u.Query().Has("language") {
		return
	}

	param := "language=" + url.QueryEscape(api.Language)
	if u.RawQuery == "" {
		u.RawQuery = param
		return
	}

	u.RawQuery += "&" + param
}

// SetMaxRetries sets the number of attempts (in total) for a request whose response carries one
// of the retried statuses, see the Retries section in docs/setup.md for the statuses and the
// methods. Any other failure gets a single attempt regardless of n.
func (api *API) SetMaxRetries(n int) {
	api.maxRetries = n
}

// SetRetrySleep sets the wait in seconds before the second attempt of a retried request. The
// wait doubles with every further attempt, see docs/setup.md for the statuses that are retried.
func (api *API) SetRetrySleep(n int) {
	api.retrySleep = n
}

// SetRateLimit sets how many requests per second the client sends at most, the default is
// DefaultRateLimit. A request above the limit is not refused, it waits for its turn. A value
// of 0 or less removes the limit, the client then sends every request at once.
//
// The limit paces all requests of this client, the attempts of a retried request included.
// Set it before the client sends requests, like the other settings of the client.
func (api *API) SetRateLimit(requestsPerSecond float64) {
	api.limiter = newLimiter(requestsPerSecond)
}

// newLimiter returns a limiter that lets the passed number of requests per second through,
// one at a time. Anything that is not above 0 means no limit, and so does a value that
// reaches rate.Inf, which is the largest float64 and not infinity.
func newLimiter(requestsPerSecond float64) *rate.Limiter {
	limit := rate.Inf
	if requestsPerSecond > 0 && requestsPerSecond < float64(rate.Inf) {
		limit = rate.Limit(requestsPerSecond)
	}

	return rate.NewLimiter(limit, 1)
}

// SetProxy allows to set a custom proxyURL for the api client.
// Must be used after SetHTTPClient when SetHTTPClient is used.
func (api *API) SetProxy(proxyURL string) error {
	if proxyURL == "" {
		api.client.Transport = nil
		return nil
	}

	transport := &http.Transport{}
	if api.client.Transport != nil {
		var ok bool

		t, ok := api.client.Transport.(*http.Transport)
		if !ok {
			return fmt.Errorf("the client transport is not an http.Transport: %T", api.client.Transport)
		}

		transport = t.Clone()
	}

	purl, err := url.Parse(proxyURL)
	if err != nil {
		return fmt.Errorf("error setting proxy url [%q] is not a valid url: %v", proxyURL, err)
	}

	transport.Proxy = http.ProxyURL(purl)

	api.client.Transport = transport

	return nil
}

// SetHTTPClient sets the HTTP client used by the api client.
// Must be used before SetProxy if SetProxy is used.
//
// A client without a redirect policy (CheckRedirect is nil) is copied and the copy gets the
// policy of this library, which refuses redirects to another host and from HTTPS to plain
// HTTP. A client with its own CheckRedirect is used as is.
func (api *API) SetHTTPClient(client *http.Client) error {
	if client == nil {
		return errors.New("nil http client")
	}

	if client.CheckRedirect == nil {
		withPolicy := *client
		withPolicy.CheckRedirect = checkRedirect
		client = &withPolicy
	}

	api.client = client

	return nil
}

// SetInsecureHTTP allows requests to plain HTTP endpoints on hosts other than the local
// machine. By default such requests fail with ErrInsecureEndpoint because the API key and
// signature or the API token would be sent in clear text. Plain HTTP to localhost or a
// loopback address is always allowed, so local test servers need no opt-in.
func (api *API) SetInsecureHTTP(allow bool) {
	api.insecureHTTP = allow
}

// call executes/sends the request to the MYRA API. The ctx bounds the rate limiter wait,
// the retry sleep and the HTTP request itself.
func (api *API) call(ctx context.Context, definition APIMethod, payload ...any) (any, error) {
	// A cancelled or expired context fails before anything else, including a cache hit.
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	req, err := api.prepareRequest(ctx, definition, payload...)
	if err != nil {
		return nil, err
	}

	// Only GET responses are cached, and only a GET may be served from the cache. The cache
	// key does not hold the HTTP method, so without this check a PUT or DELETE on a URL
	// that was read shortly before would be answered from the cache and never reach the
	// API. A method with NoCache set is left out: it is not looked up below and its
	// response is not stored.
	if !api.caching || !isCachable(req) || definition.NoCache {
		return api.perform(ctx, req, definition, false, 0, payload...)
	}

	res, read, generation, err := api.startRead(ctx, req, definition)
	if read == nil {
		if res != nil || err != nil {
			return res, err
		}

		// The read this caller waited for brought no response to share.
		return api.perform(ctx, req, definition, true, generation, payload...)
	}

	// Only the response of a read that succeeded is passed on. After an error, and after a
	// panic on the way, the callers that wait send their own request.
	var shared any
	defer func() { api.endRead(req, definition, read, shared) }()

	res, err = api.perform(ctx, req, definition, true, generation, payload...)
	if err == nil {
		shared = res
	}

	return res, err
}

// perform sends the request and decodes the response. A response to a cachable request is
// stored in the cache unless the cache was flushed since the passed generation was read: a
// flush in the meantime means the response may hold state from before a write, see
// cacheResponseOfGeneration. The caller reads the generation before the request is sent.
func (api *API) perform(ctx context.Context, req *http.Request, definition APIMethod, cachable bool, generation uint64, payload ...any) (any, error) {
	// Every request other than GET may change state the cache still holds, including
	// state of other resources (a DNS record creates a subdomain, a domain owns everything
	// below it). The cache is flushed once the request was sent, whatever came back: the
	// API can have applied a write whose answer was an error or never arrived. It is
	// flushed with caching disabled too, entries from before DisableCaching would be
	// served again after EnableCaching otherwise.
	if !isCachable(req) {
		defer api.PruneCache()
	}

	resp, err := api.sendRequest(ctx, definition, payload...)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if !intInSlice(resp.StatusCode, []int{
		http.StatusOK,
		http.StatusCreated,
		http.StatusAccepted,
		http.StatusNoContent,
	}) {
		return nil, newAPIError(resp)
	}

	if definition.ResponseDecodeFunc != nil {
		res, err := definition.ResponseDecodeFunc(resp, definition)
		if err == nil && cachable {
			api.cacheResponseOfGeneration(req, definition, res, generation)
		}

		return res, err
	}

	res, err := decodeDefaultResponse(resp, definition)
	if err == nil && cachable {
		api.cacheResponseOfGeneration(req, definition, res, generation)
	}

	return res, err
}

// sendRequest performs the concrete send-action
func (api *API) sendRequest(ctx context.Context, definition APIMethod, payload ...any) (*http.Response, error) {
	var retries int

	for {
		req, err := api.prepareRequest(ctx, definition, payload...)
		if err != nil {
			return nil, err
		}

		// A cancelled or expired context is reported as such. The limiter also fails without
		// waiting when the wait for the next token would exceed the deadline of the context;
		// that is a deadline error as well, the message names the cause.
		if err = api.limiter.Wait(ctx); err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}

			return nil, fmt.Errorf("%s: %w", ErrorMsgRateLimitReached, context.DeadlineExceeded)
		}

		var request *http.Request

		if api.key != "" && api.secret != "" {
			sig := signature.New(api.secret, api.key, req)

			request, err = sig.Append()
			if err != nil {
				return nil, err
			}
		}

		if api.token != "" {
			req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", api.token))
			request = req
		}

		if request == nil {
			return nil, errors.New("problem creating the request. Check API credentials")
		}

		resp, err := api.client.Do(request)
		if err != nil {
			return resp, err
		}

		retries++

		if !retryableStatus(request.Method, resp.StatusCode, resp.Header.Get("Retry-After") != "") || retries >= api.maxRetries {
			return resp, nil
		}

		delay := api.retryDelay(resp.StatusCode, resp.Header, retries)

		// The next attempt waits for the delay and then for the rate limiter. A wait that
		// reaches past the deadline of the context would end in a deadline error that hides
		// the status the API sent. The response is reported instead.
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= delay+api.limiterWait(time.Now().Add(delay)) {
			return resp, nil
		}

		// The response is discarded. Drain a bounded part of the body so the connection can be
		// reused, then release it.
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxDrainBytes))
		_ = resp.Body.Close()

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}

// decodeDefaultResponse handles the default decoding of a response.
func decodeDefaultResponse(resp *http.Response, definition APIMethod) (any, error) {
	if definition.Method == http.MethodDelete {
		return nil, nil
	}

	res, err := decodeBaseResponse(resp)
	if err != nil {
		return nil, err
	}

	return prepareResult(*res, definition)
}

// decodeSingleElementResponse decodes the response for a single element (like GetDomain or GetDNSRecord)
func decodeSingleElementResponse(resp *http.Response, definition APIMethod) (any, error) {
	res, err := decodeBaseResponse(resp)
	if err != nil {
		return nil, err
	}

	return prepareSingleElementResult(*res, definition)
}

// decodeObjectDataResponse decodes a response whose "data" is a JSON object rather than an
// array, so the standard decoders cannot be used. The permission check
// ({"isAuthorized": bool}) and the value lists of the WAF answer this way.
func decodeObjectDataResponse(resp *http.Response, definition APIMethod) (any, error) {
	var raw struct {
		Error         bool            `json:"error"`
		ErrorMessage  string          `json:"errorMessage"`
		ViolationList []*Violation    `json:"violationList,omitempty"`
		Data          json.RawMessage `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	if raw.Error {
		return nil, newAPIErrorFromEnvelope(resp.StatusCode, raw.ErrorMessage, raw.ViolationList)
	}

	if definition.Result == nil {
		return raw.Data, nil
	}

	if len(raw.Data) == 0 {
		return nil, fmt.Errorf("empty data in API response")
	}

	retValue := reflect.New(reflect.TypeOf(definition.Result))
	res := retValue.Interface()
	if err := json.NewDecoder(bytes.NewReader(raw.Data)).Decode(res); err != nil {
		return nil, err
	}
	return res, nil
}

// decodeBaseResponse decodes the passed http.Response to a Response struct for further processing
func decodeBaseResponse(resp *http.Response) (*Response, error) {
	var res Response
	err := json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		return nil, err
	}

	if res.Error {
		apiErr := newAPIErrorFromEnvelope(resp.StatusCode, res.ErrorMessage, res.ViolationList)
		apiErr.Warnings = res.WarningList

		return nil, apiErr
	}

	return &res, nil
}

// formatAPIErrorMessage renders the violationList and errorMessage of an API error response,
// one entry per line. It returns an empty string when the response carried neither.
func formatAPIErrorMessage(errorMessage string, violations []*Violation) string {
	var msg strings.Builder
	for _, v := range violations {
		fmt.Fprintf(&msg, "%s\n", formatFinding(v.Path, v.Message, v.Code))
	}
	if errorMessage != "" {
		fmt.Fprintf(&msg, "%s\n", errorMessage)
	}
	return msg.String()
}

// formatFinding renders one violation or warning as "path: message [CODE]". The path is left out
// for global findings (e.g. "Wrong format for provided dates!") and the code when the API sent none.
func formatFinding(path, message, code string) string {
	text := message
	if path != "" {
		text = path + ": " + text
	}
	if code != "" {
		text += " [" + code + "]"
	}

	return text
}

// String renders the warning as "path: message [CODE]".
func (w *Warning) String() string {
	return formatFinding(w.Path, w.Message, w.Code)
}

// prepareRequest builds an HTTP request bound to ctx from the given API method definition and payload.
func (api *API) prepareRequest(ctx context.Context, definition APIMethod, payload ...any) (*http.Request, error) {
	var err error
	var req *http.Request

	baseURL := api.BaseURL
	if definition.BaseURL != "" {
		baseURL = definition.BaseURL
	}
	apiURL := fmt.Sprintf(baseURL, definition.Action)
	switch definition.Method {
	case http.MethodGet:
		req, err = api.prepareGETRequest(ctx, apiURL, payload...)
	case http.MethodPost:
		req, err = api.preparePOSTRequest(ctx, apiURL, payload...)
	case http.MethodPut:
		req, err = api.preparePUTRequest(ctx, apiURL, payload...)
	case http.MethodDelete:
		req, err = api.prepareDELETERequest(ctx, apiURL, payload...)
	default:
		req, err = nil, fmt.Errorf("passed APIMethod definition has a not supported HTTP method - [%s] is not supported", definition.Method)
	}

	if err != nil {
		return nil, err
	}

	if err := api.checkScheme(req.URL); err != nil {
		return nil, err
	}

	api.addLanguage(req.URL)

	req.Header.Set("Content-Type", "application/json")

	if api.UserAgent != "" {
		req.Header.Set("User-Agent", api.UserAgent)
	}

	if definition.AdditionalHeaders != nil {
		for k, v := range definition.AdditionalHeaders {
			req.Header.Set(k, v)
		}
	}

	return req, err
}

// prepareGETRequest handles/prepares GET requests
func (api *API) prepareGETRequest(ctx context.Context, apiURL string, payload ...any) (*http.Request, error) {
	if len(payload) <= 0 {
		return http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	}

	if len(payload) > 1 {
		return nil, fmt.Errorf("unable to handle more than one payload in a GET call - payload should be a map[string]string")
	}

	baseURL, err := url.Parse(apiURL)
	if err != nil {
		return nil, err
	}

	queryMap, ok := payload[0].(map[string]string)
	if !ok {
		return nil, fmt.Errorf("GET request payload must be map[string]string, got %T", payload[0])
	}
	params := baseURL.Query()
	for k, v := range queryMap {
		params.Add(k, v)
	}

	baseURL.RawQuery = params.Encode()

	return http.NewRequestWithContext(ctx, http.MethodGet, baseURL.String(), nil)
}

// preparePOSTRequest handles/prepares POST requests
func (api *API) preparePOSTRequest(ctx context.Context, apiURL string, payload ...any) (*http.Request, error) {
	data, err := preparePayload(payload...)
	if err != nil {
		return nil, err
	}

	return http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewBuffer(data))
}

// preparePUTRequest handles/prepares PUT requests
func (api *API) preparePUTRequest(ctx context.Context, apiURL string, payload ...any) (*http.Request, error) {
	data, err := preparePayload(payload...)
	if err != nil {
		return nil, err
	}

	return http.NewRequestWithContext(ctx, http.MethodPut, apiURL, bytes.NewBuffer(data))
}

// prepareDELETERequest handles/prepares DELETE requests
func (api *API) prepareDELETERequest(ctx context.Context, apiURL string, payload ...any) (*http.Request, error) {
	data, err := preparePayload(payload...)
	if err != nil {
		return nil, err
	}

	return http.NewRequestWithContext(ctx, http.MethodDelete, apiURL, bytes.NewBuffer(data))
}

// prepareResult prepares the response for further processing
func prepareResult(response Response, definition APIMethod) (any, error) {
	var result any
	if response.TargetObject != nil {
		if len(response.TargetObject) == 0 {
			return nil, fmt.Errorf("empty TargetObject in API response")
		}
		result = response.TargetObject[0]
	} else if response.List != nil {
		result = response.List
	} else if response.Data != nil {
		if definition.Method == http.MethodGet {
			result = response.Data
		} else {
			if len(response.Data) == 0 {
				return nil, fmt.Errorf("empty Data in API response")
			}
			result = response.Data[0]
		}
	} else if response.Result != nil {
		result = response.Result
	}

	tmp, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}

	if definition.Result == nil {
		return tmp, nil
	}

	decoder := json.NewDecoder(bytes.NewReader(tmp))
	retValue := reflect.New(reflect.TypeOf(definition.Result))
	res := retValue.Interface()
	err = decoder.Decode(res)

	return res, err
}

// prepareSingleElementResult extracts and decodes a single element from the API response.
func prepareSingleElementResult(response Response, definition APIMethod) (any, error) {
	if len(response.Data) == 0 {
		return nil, fmt.Errorf("unable to detect element in API response")
	}

	result := response.Data[0]

	tmp, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}

	if definition.Result == nil {
		return tmp, nil
	}

	decoder := json.NewDecoder(bytes.NewReader(tmp))
	retValue := reflect.New(reflect.TypeOf(definition.Result))
	res := retValue.Interface()
	err = decoder.Decode(res)

	return res, err
}

// preparePayload serializes the given payload to JSON bytes for use in HTTP request bodies.
func preparePayload(payload ...any) ([]byte, error) {
	var pl any
	pl = payload
	if len(payload) == 1 {
		pl = payload[0]
	}

	var data []byte
	var err error

	switch v := pl.(type) {
	case []byte:
		data = v
	default:
		data, err = json.Marshal(pl)
	}

	if err != nil {
		return nil, err
	}

	return data, nil
}

// returns the value of the passed environment variable (key) or - if not found - the fallback
func getEnvOrDefault(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}

	return fallback
}
