package myrasec

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// getSettingsMethods returns Settings related API calls
func getSettingsMethods() map[string]APIMethod {
	return map[string]APIMethod{
		"listSettings": {
			Name:               "listSettings",
			Action:             "domain/%d/%s/settings?flat",
			Method:             http.MethodGet,
			Result:             Settings{},
			ResponseDecodeFunc: decodeSettingsResponse,
		},
		"listSettingsFull": {
			Name:               "listSettingsFull",
			Action:             "domain/%d/%s/settings",
			Method:             http.MethodGet,
			Result:             map[string]any{},
			ResponseDecodeFunc: decodeSettingsResponseFull,
		},
		"updateSettings": {
			Name:               "updateSettings",
			Action:             "domain/%d/%s/settings",
			Method:             http.MethodPost,
			Result:             Settings{},
			ResponseDecodeFunc: decodeSettingsUpdateResponse,
		},
		"updateSettingsPartial": {
			Name:               "updateSettingsPartial",
			Action:             "domain/%d/%s/settings",
			Method:             http.MethodPost,
			Result:             map[string]any{},
			ResponseDecodeFunc: decodeSettingsUpdateResponse,
		},
	}
}

// RedactedSettingsPrivateKey identifies a configured key on APIs with key redaction enabled.
// Only return this marker to an API that supplied it. Older APIs return actual keys
// and may store a fabricated marker literally. Marker support requires an API rollout,
// not just an SDK update. The marker is valid only as the sole slice element;
// sending it back alone preserves the stored keys. Mixed values are rejected.
const RedactedSettingsPrivateKey = "<redacted>"

// Settings represents the comprehensive configuration for a domain or subdomain.
// It controls caching, WAF, security features and upstream balancing behavior.
type Settings struct {
	// AccessLog controls the generation of separate access logs.
	// If enabled, logs from each edge node are aggregated and available via SFTP.
	AccessLog *bool `json:"access_log,omitempty" jsonschema:"Enables separate access logging. If true, logs are saved and downloadable via SFTP from 'custlogs.myracloud.com'."`

	// AntibotPostFlood enables the detection of POST flood attacks.
	// Uses a JavaScript-based puzzle to verify the client.
	AntibotPostFlood *bool `json:"antibot_post_flood,omitempty" jsonschema:"Enables detection of POST floods using a JavaScript Proof-of-Work puzzle."`

	// AntibotPostFloodThreshold sets the trigger frequency for the POST flood puzzle.
	// Higher values mean the puzzle is presented less frequently.
	AntibotPostFloodThreshold int `json:"antibot_post_flood_threshold,omitempty" jsonschema:"Determines the puzzle frequency. Higher values decrease the likelihood/frequency of the puzzle challenge."`

	// AntibotProofOfWork enables general bot detection via JS puzzles.
	AntibotProofOfWork *bool `json:"antibot_proof_of_work,omitempty" jsonschema:"Enables validation of legitimate clients using a JavaScript Proof-of-Work puzzle."`

	// AntibotProofOfWorkThreshold sets the trigger frequency for the general PoW puzzle.
	AntibotProofOfWorkThreshold int `json:"antibot_proof_of_work_threshold,omitempty" jsonschema:"Determines the puzzle frequency for general bot detection. Higher values decrease the likelihood/frequency of the challenge."`

	// AuthorizationCaching enables caching of responses to requests with an Authorization header.
	// The header is not part of the cache key, so a cached response can be served to clients
	// with different or no credentials. Enable it only if the response is the same for all users.
	// Only available when the API has the feature enabled: otherwise the API leaves it out of
	// the answer and refuses a write as an unknown attribute.
	AuthorizationCaching *bool `json:"authorization_caching,omitempty" jsonschema:"Performance toggle: If true, responses to requests with an Authorization header are cached. The header is not part of the cache key, so enable it only if the response is the same for all users. Only available when the API has the feature enabled."`

	// BalancingMethod defines the strategy for distributing requests to upstream servers.
	// Valid values: 'round-robin', 'ip_hash', 'least_conn'.
	BalancingMethod string `json:"balancing_method,omitempty" jsonschema:"The load balancing strategy. Valid values: 'round-robin' (default), 'ip_hash' (sticky IP), 'least_conn' (lowest active connections)."`

	// BlockNotWhitelisted blocks all IPs not explicitly whitelisted in IP filters.
	BlockNotWhitelisted *bool `json:"block_not_whitelisted,omitempty" jsonschema:"Security toggle: If true, blocks ALL IPs that are not explicitly whitelisted in the IP Filter settings."`

	// BlockTorNetwork blocks traffic originating from known Tor exit nodes.
	BlockTorNetwork *bool `json:"block_tor_network,omitempty" jsonschema:"Security toggle: If true, blocks all traffic originating from the Tor anonymity network."`

	// BotBlockAICategory blocks bots of the AI category (crawlers of AI companies).
	BotBlockAICategory *bool `json:"bot_block_ai_category,omitempty" jsonschema:"Bot management toggle: If true, blocks bots classified in the AI category, for example crawlers of AI companies."`

	// BotCalcFingerprint enables the calculation of a client fingerprint for bot detection.
	BotCalcFingerprint *bool `json:"bot_calc_fingerprint,omitempty" jsonschema:"Bot management toggle: If true, a client fingerprint is calculated for bot detection."`

	// BotCustomerRegex0 is the first customer defined regular expression for bot detection.
	// An empty value is omitted from the typed update (omitempty), clear a stored value with
	// UpdateSettingsPartialContext.
	BotCustomerRegex0 string `json:"bot_customer_regex_0,omitempty" jsonschema:"Bot management: first customer defined regular expression used to identify bots."`

	// BotCustomerRegex1 is the second customer defined regular expression for bot detection.
	// An empty value is omitted from the typed update (omitempty), clear a stored value with
	// UpdateSettingsPartialContext.
	BotCustomerRegex1 string `json:"bot_customer_regex_1,omitempty" jsonschema:"Bot management: second customer defined regular expression used to identify bots."`

	// BotCustomerRegex2 is the third customer defined regular expression for bot detection.
	// An empty value is omitted from the typed update (omitempty), clear a stored value with
	// UpdateSettingsPartialContext.
	BotCustomerRegex2 string `json:"bot_customer_regex_2,omitempty" jsonschema:"Bot management: third customer defined regular expression used to identify bots."`

	// BotExternalSessionID names the external session identifier used by the bot management.
	// An empty value is omitted from the typed update (omitempty), clear a stored value with
	// UpdateSettingsPartialContext.
	BotExternalSessionID string `json:"bot_external_session_id,omitempty" jsonschema:"Bot management: name of the external session identifier (for example a cookie) used to correlate requests of a client."`

	// CacheEnabled toggles the caching engine.
	// Requires defined Cache Settings objects to function effectively.
	CacheEnabled *bool `json:"cache_enabled,omitempty" jsonschema:"Master switch for caching. If true, you must also define specific Cache Setting objects for caching to occur."`

	// CacheRevalidate forces revalidation of expired cache items.
	// Uses 'If-Modified-Since' and 'If-None-Match' headers.
	CacheRevalidate *bool `json:"cache_revalidate,omitempty" jsonschema:"If true, expired cache items are revalidated with the origin using conditional HTTP headers (If-Modified-Since/If-None-Match)."`

	// CDN is a deprecated setting.
	// It has no effect and should not be used.
	// Kept as plain bool to avoid breaking consumers on a field that does nothing.
	CDN bool `json:"cdn,omitempty" jsonschema:"Deprecated setting. Has no effect."`

	// ClientMaxBodySize sets the maximum allowed size of the request body.
	// Matches the 'Content-Length' header.
	ClientMaxBodySize int `json:"client_max_body_size,omitempty" jsonschema:"Maximum allowed size of the client request body (in bytes). Requests exceeding this limit are rejected."`

	// CookieName is the name of the cookie used for stickiness.
	// Only used when BalancingMethod is set to 'cookie_based' (custom).
	CookieName string `json:"cookie_name,omitempty" jsonschema:"The specific cookie name to use for session stickiness. Only relevant if balancing_method is set to 'cookie_based'."`

	// CSPNonce enables the replacement of the CSP nonce placeholder (CSPNoncePSK).
	// The placeholder in the Content-Security-Policy header and in the response body is replaced
	// with a new random nonce on every delivery, so pages with a strict policy stay cacheable.
	// Enabling it requires an effective CSPNoncePSK.
	// Only available when the API has the feature enabled: otherwise the API leaves it out of
	// the answer and refuses a write as an unknown attribute.
	CSPNonce *bool `json:"csp_nonce,omitempty" jsonschema:"Security toggle: If true, the CSP nonce placeholder (csp_nonce_psk) in the Content-Security-Policy header and in the response body is replaced with a new random nonce on every delivery. Requires an effective csp_nonce_psk. Only available when the API has the feature enabled."`

	// CSPNoncePSK is the placeholder the origin sends instead of a nonce, in the CSP header
	// and in the nonce attributes of inline scripts and styles. It starts and ends with "!" and
	// has 8 to 126 lowercase letters, digits, "-", "_" or "," in between, for example
	// "!my-placeholder-123!". Treat it like a password: reads return it in clear text.
	// A pointer to an empty string removes the value on this level, nil leaves it untouched.
	// The API refuses the removal while CSPNonce is enabled for a subdomain that would be left
	// without an effective placeholder.
	// Only available when the API has the feature enabled: otherwise the API leaves it out of
	// the answer and refuses a write as an unknown attribute.
	CSPNoncePSK *string `json:"csp_nonce_psk,omitempty" jsonschema:"The CSP nonce placeholder the origin sends instead of a nonce. Starts and ends with '!' and has 8 to 126 lowercase letters, digits, '-', '_' or ',' in between (e.g., '!my-placeholder-123!'). Treat it like a password. An empty string removes the value on this level, which the API refuses while csp_nonce is enabled for a subdomain that would be left without an effective placeholder. Only available when the API has the feature enabled."`

	// DiffieHellmanExchange defines the bit size of DH parameters.
	// Note: Java 6/7 clients do not support >1024 bits.
	DiffieHellmanExchange int `json:"diffie_hellman_exchange,omitempty" jsonschema:"The size of Diffie-Hellman parameters in bits. Standard is 2048. Use 1024 only if legacy Java 6/7 support is required."`

	// DisableForwardFor disables the automatic injection/replacement of the Forwarded-For header.
	DisableForwardFor *bool `json:"disable_forwarded_for,omitempty" jsonschema:"If true, disables the automatic replacement/injection of the 'X-Forwarded-For' header."`

	// EnableOriginSNI allows SNI (Server Name Indication) when connecting to the origin.
	EnableOriginSNI *bool `json:"enable_origin_sni,omitempty" jsonschema:"Enables SNI (Server Name Indication) for upstream SSL handshakes. Required if the origin serves multiple certificates on one IP."`

	// EnforceCacheTTL overrides origin cache headers with Myra settings.
	EnforceCacheTTL *bool `json:"enforce_cache_ttl,omitempty" jsonschema:"If true, ignores the origin's Cache-Control headers and enforces the TTL configured in Myra settings."`

	// ForwardedForReplacement allows setting a custom name for the client IP header.
	ForwardedForReplacement string `json:"forwarded_for_replacement,omitempty" jsonschema:"Allows defining a custom header name to transport the original client IP (replacing standard X-Forwarded-For)."`

	// HSTS enables Strict-Transport-Security.
	// Forces browsers to interact with the domain only via HTTPS.
	HSTS *bool `json:"hsts,omitempty" jsonschema:"Enables HTTP Strict Transport Security (HSTS). Forces browsers to use HTTPS only."`

	// HSTSIncludeSubdomains extends HSTS protection to all subdomains.
	HSTSIncludeSubdomains *bool `json:"hsts_include_subdomains,omitempty" jsonschema:"If true, the HSTS policy applies to all subdomains as well."`

	// HSTSMaxAge defines the duration (in seconds) the HSTS header is valid.
	HSTSMaxAge int `json:"hsts_max_age,omitempty" jsonschema:"The duration (in seconds) for which the browser should remember to force HTTPS."`

	// HSTSPreload allows the domain to be submitted to the global HSTS preload list.
	HSTSPreload *bool `json:"hsts_preload,omitempty" jsonschema:"If true, allows the domain to be included in the browser hardcoded HSTS preload list (requires valid HTTPS setup)."`

	// HTTPOriginPort sets the port for plain HTTP upstream connections.
	HTTPOriginPort int `json:"http_origin_port,omitempty" jsonschema:"The TCP port used to connect to the origin server via plain HTTP (usually 80)."`

	// IgnoreJSessionIDCookie makes the cache ignore the JSESSIONID cookie.
	// Responses with a JSESSIONID cookie are normally not cached. If enabled, the cookie is
	// ignored and the Cache-Control headers of the origin are kept.
	// Only available when the API has the feature enabled: otherwise the API leaves it out of
	// the answer and refuses a write as an unknown attribute.
	IgnoreJSessionIDCookie *bool `json:"ignore_jsessionid_cookie,omitempty" jsonschema:"Performance toggle: If true, the JSESSIONID cookie is ignored for caching and the Cache-Control headers of the origin are kept. By default responses with a JSESSIONID cookie are not cached. Only available when the API has the feature enabled."`

	// IgnoreNoCache forces caching even if the origin sends 'no-cache' headers.
	IgnoreNoCache *bool `json:"ignore_nocache,omitempty" jsonschema:"If true, the system ignores 'Cache-Control: private/no-store/no-cache' headers from the origin and caches content anyway."`

	// ImageOptimization enables lossless compression for JPEG and PNGs.
	ImageOptimization *bool `json:"image_optimization,omitempty" jsonschema:"Enables automatic lossless compression/optimization of JPEG and PNG images."`

	// IPLock prevents accidental IP address changes via the API/GUI.
	// Only available at the general domain level.
	IPLock *bool `json:"ip_lock,omitempty" jsonschema:"Protective lock. If true, prevents changes to the domain's IP configuration. Only available on domain level."`

	// IPv6Active enables IPv6 connectivity for the domain.
	IPv6Active *bool `json:"ipv6_active,omitempty" jsonschema:"Enables IPv6 access for clients. IPv6 traffic is translated to IPv4 if the origin is IPv4-only."`

	// KeepImageMetadata lists the image metadata types that image optimization keeps.
	// Valid values: 'exif', 'icc', 'xmp'. Metadata that is not listed is removed.
	// An empty list keeps no metadata, even when a parent level keeps some. The typed update
	// cannot send an empty list (it is omitted), use UpdateSettingsPartialContext for that.
	// Only available when the API has the feature enabled: otherwise the API leaves it out of
	// the answer and refuses a write as an unknown attribute.
	KeepImageMetadata []string `json:"keep_image_metadata,omitempty" jsonschema:"List of image metadata types that image optimization keeps in optimized images. Valid values: 'exif' (camera and capture data), 'icc' (color profile), 'xmp' (descriptive and rights data). Metadata that is not listed is removed. Only available when the API has the feature enabled."`

	// LimitAllowedHTTPMethod restricts the HTTP methods accepted by the edge.
	// E.g., ["GET", "POST"].
	LimitAllowedHTTPMethod []string `json:"limit_allowed_http_method,omitempty" jsonschema:"List of allowed HTTP methods (e.g., ['GET', 'POST']). All other methods will be blocked (405 Method Not Allowed)."`

	// LimitTLSVersion restricts the allowed TLS protocol versions.
	// E.g., ["TLSv1.2", "TLSv1.3"].
	LimitTLSVersion []string `json:"limit_tls_version,omitempty" jsonschema:"List of allowed TLS versions (e.g., ['TLSv1.2', 'TLSv1.3']). Older versions will be rejected."`

	// LogFormat specifies a custom log line format.
	LogFormat string `json:"log_format,omitempty" jsonschema:"Defines a custom structure for log entries."`

	// MonitoringAlertThreshold sets the error rate (errors/minute) that triggers an alert.
	MonitoringAlertThreshold int `json:"monitoring_alert_threshold,omitempty" jsonschema:"The threshold of errors per minute required to trigger a monitoring email report."`

	// MonitoringContactEMail is a space-separated list of alert recipients.
	MonitoringContactEMail string `json:"monitoring_contact_email,omitempty" jsonschema:"Space-separated list of email addresses to receive monitoring alerts."`

	// MonitoringSendAlert enables upstream error reporting.
	MonitoringSendAlert *bool `json:"monitoring_send_alert,omitempty" jsonschema:"Enables sending of email alerts when upstream errors exceed the defined threshold."`

	// MyraSSLHeader injects 'X-Myra-SSL' to indicate a secure connection to the origin.
	MyraSSLHeader *bool `json:"myra_ssl_header,omitempty" jsonschema:"If true, adds the 'X-Myra-SSL' header to requests forwarded to the origin to indicate the client used HTTPS."`

	// MyraSSLCertificate lists certificates to use for upstream authentication.
	// When replacing certificates, also send matching MyraSSLCertificateKey values;
	// the redaction marker always preserves the stored keys.
	MyraSSLCertificate []string `json:"myra_ssl_certificate,omitempty" jsonschema:"List of SSL Certificates (PEM chain) used for client authentication against the origin server."`

	// MyraSSLCertificateKey accepts private keys for the upstream certificates.
	// APIs with key redaction enabled return one RedactedSettingsPrivateKey whenever
	// keys apply, including inherited keys, regardless of the number of keys.
	// When replacing MyraSSLCertificate, also send matching keys; the marker keeps the stored keys.
	// The marker may only be sent back alone to an API that supplied it; see its documentation.
	// In a partial update, nil removes the stored setting and restores inheritance,
	// while []string{} creates an empty override that shadows inherited keys.
	// This struct omits nil and empty slices when marshaling, preserving the setting.
	MyraSSLCertificateKey []string `json:"myra_ssl_certificate_key,omitempty" jsonschema:"Private keys corresponding to MyraSSLCertificate. APIs with key redaction enabled return <redacted>. Only return a server-supplied marker as the sole element. In partial updates null restores inheritance and [] creates an empty override."`

	// NextUpstream defines conditions to try the next server in the pool.
	// Values: error, timeout, invalid_header, http_500, http_502, etc. 'off' disables it.
	NextUpstream []string `json:"next_upstream,omitempty" jsonschema:"Conditions under which the request is retried on the next upstream server. Examples: 'error', 'timeout', 'http_500'. Use 'off' to disable."`

	// OnlyHTTPS forces all traffic to the origin to use HTTPS.
	OnlyHTTPS *bool `json:"only_https,omitempty" jsonschema:"If true, all requests to the origin are sent via HTTPS, even if the client connected via HTTP."`

	// OriginConnectionHeader defines the 'Connection' header sent to the upstream.
	OriginConnectionHeader string `json:"origin_connection_header,omitempty" jsonschema:"Sets the value of the 'Connection' header sent to the origin (e.g., 'keep-alive' or 'close')."`

	// ProxyCacheBypass defines a cookie name that forces a cache miss.
	ProxyCacheBypass string `json:"proxy_cache_bypass,omitempty" jsonschema:"Name of a cookie. If this cookie is present (and not 0/empty), the cache is bypassed."`

	// ProxyCacheStale defines when to serve stale content on upstream errors.
	// Values: error, timeout, updating, http_500, etc.
	ProxyCacheStale []string `json:"proxy_cache_stale,omitempty" jsonschema:"Conditions under which expired (stale) cache content is delivered if the origin fails. Examples: 'error', 'timeout', 'updating'."`

	// ProxyConnectTimeout is the timeout (seconds) for connecting to the upstream.
	// Max: 60s.
	ProxyConnectTimeout int `json:"proxy_connect_timeout,omitempty" jsonschema:"Timeout in seconds for establishing a TCP connection to the origin. Maximum: 60 seconds."`

	// ProxyHostHeader sets a custom 'Host' header for upstream requests.
	// Default: current subdomain.
	ProxyHostHeader *string `json:"host_header,omitempty" jsonschema:"Overrides the 'Host' header sent to the origin. If null/empty, defaults to the request's subdomain."`

	// ProxyReadTimeout is the timeout (seconds) for reading the upstream response.
	// Applies between two successive read operations.
	ProxyReadTimeout int `json:"proxy_read_timeout,omitempty" jsonschema:"Timeout in seconds for reading the response from the origin (between two successive read operations)."`

	// RequestLimitBlock enables CAPTCHA challenges for rate-limited IPs.
	RequestLimitBlock string `json:"request_limit_block,omitempty" jsonschema:"Controls behavior when limit is reached. If set, users must solve a CAPTCHA to unblock their IP."`

	// RequestLimitLevel sets the max requests per minute per IP.
	RequestLimitLevel int `json:"request_limit_level,omitempty" jsonschema:"Rate limit threshold: Maximum requests allowed per IP per minute. Exceeding this blocks the IP."`

	// RequestLimitReport enables email reporting for rate limits.
	RequestLimitReport *bool `json:"request_limit_report,omitempty" jsonschema:"If true, sends email reports containing IPs that exceeded the request limit."`

	// RequestLimitReportEMail is a space-separated list of rate-limit report recipients.
	RequestLimitReportEMail string `json:"request_limit_report_email,omitempty" jsonschema:"Space-separated list of email addresses to receive request limit reports."`

	// Rewrite enables automated JavaScript optimization (bundling/deferring).
	Rewrite *bool `json:"rewrite,omitempty" jsonschema:"Enables automatic JavaScript optimization (bundling and deferred execution) to improve page load times."`

	// SourceProtocol defines the protocol scheme for upstream connections.
	// Values: 'same' (match client), 'http', 'https'.
	SourceProtocol string `json:"source_protocol,omitempty" jsonschema:"Protocol policy for origin connections. Valid values: 'same' (match client protocol), 'http' (force plain), 'https' (force SSL)."`

	// Spdy enables HTTP/2.
	// Note: Requires HTTPS to be active.
	Spdy *bool `json:"spdy,omitempty" jsonschema:"Enables the HTTP/2 protocol (formerly SPDY). Note: Requires active HTTPS."`

	// SSLClientVerify enables mTLS client certificate verification.
	SSLClientVerify string `json:"ssl_client_verify,omitempty" jsonschema:"Controls Mutual TLS (mTLS). Enables verification of client certificates against trusted CAs."`

	// SSLClientCertificate is a list of trusted CA certificates (PEM) for mTLS.
	SSLClientCertificate []string `json:"ssl_client_certificate,omitempty" jsonschema:"List of trusted CA certificates (PEM format) used to verify client certificates (mTLS)."`

	// SSLClientHeaderVerification is the header name containing the verification result.
	SSLClientHeaderVerification string `json:"ssl_client_header_verification,omitempty" jsonschema:"Header name that will contain the SSL verification status (e.g., 'SUCCESS', 'FAILED') forwarded to the origin."`

	// SSLClientHeaderFingerprint is the header name containing the client cert fingerprint.
	SSLClientHeaderFingerprint string `json:"ssl_client_header_fingerprint,omitempty" jsonschema:"Header name that will contain the SHA fingerprint of the client certificate."`

	// SSLOriginPort sets the port for SSL upstream connections.
	SSLOriginPort int `json:"ssl_origin_port,omitempty" jsonschema:"The TCP port used to connect to the origin server via HTTPS (usually 443)."`

	// WAFAfterWhitelistMatch runs the WAF on requests that matched a whitelist rule.
	WAFAfterWhitelistMatch *bool `json:"waf_after_whitelist_match,omitempty" jsonschema:"Security toggle: If true, HTTPS requests that match a whitelist rule are still inspected by the WAF. By default such requests skip the WAF."`

	// WAFEnable toggles the Web Application Firewall.
	WAFEnable *bool `json:"waf_enable,omitempty" jsonschema:"Master switch: Enables or disables the Web Application Firewall (WAF) for this domain."`

	// WAFLevelsEnable selects the WAF rule sets to apply.
	// E.g., ["wafrules_sql", "wafrules_xss"].
	WAFLevelsEnable []string `json:"waf_levels_enable,omitempty" jsonschema:"List of active WAF rule sets (e.g., ['wafrules_sql', 'wafrules_xss'])."`

	// WAFPolicy defines the default action if a rule matches.
	// Values: 'block', 'allow', 'log'.
	WAFPolicy string `json:"waf_policy,omitempty" jsonschema:"Default action when a WAF rule is triggered. Valid values: 'block', 'allow', 'log'."`
}

// ListSettingsContext returns a Setting struct containing the settings for the passed subdomain
func (api *API) ListSettingsContext(ctx context.Context, domainId int, subDomainName string, params map[string]string) (*Settings, error) {
	if _, ok := api.methods["listSettings"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listSettings")
	}

	definition := api.methods["listSettings"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	res, ok := result.(*Settings)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// ListSettings is equivalent to ListSettingsContext with context.Background().
//
// Deprecated: use ListSettingsContext.
func (api *API) ListSettings(domainId int, subDomainName string, params map[string]string) (*Settings, error) {
	return api.ListSettingsContext(context.Background(), domainId, subDomainName, params)
}

// ListSettingsFullContext returns a Setting struct containing the full hierarchy of the settings
func (api *API) ListSettingsFullContext(ctx context.Context, domainId int, subDomainName string, params map[string]string) (any, error) {
	if _, ok := api.methods["listSettingsFull"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "listSettings")
	}

	definition := api.methods["listSettingsFull"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName)

	result, err := api.call(ctx, definition, params)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// ListSettingsFull is equivalent to ListSettingsFullContext with context.Background().
//
// Deprecated: use ListSettingsFullContext.
func (api *API) ListSettingsFull(domainId int, subDomainName string, params map[string]string) (any, error) {
	return api.ListSettingsFullContext(context.Background(), domainId, subDomainName, params)
}

// UpdateSettingsContext updates the passed settings using the MYRA API.
//
// Deprecated: this method uses the settings of the MYRA API in a wrong way, use UpdateSettingsPartialContext instead.
func (api *API) UpdateSettingsContext(ctx context.Context, settings *Settings, domainId int, subDomainName string) (*Settings, error) {
	if _, ok := api.methods["updateSettings"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "updateSettings")
	}

	definition := api.methods["updateSettings"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName)

	result, err := api.call(ctx, definition, settings)
	if err != nil {
		return nil, err
	}
	res, ok := result.(*Settings)
	if !ok {
		return nil, fmt.Errorf("unexpected result type %T", result)
	}
	return res, nil
}

// UpdateSettings is equivalent to UpdateSettingsContext with context.Background().
//
// Deprecated: this method uses the settings of the MYRA API in a wrong way, use UpdateSettingsPartialContext instead.
func (api *API) UpdateSettings(settings *Settings, domainId int, subDomainName string) (*Settings, error) {
	return api.UpdateSettingsContext(context.Background(), settings, domainId, subDomainName)
}

// UpdateSettingsPartialContext updates the passed settings using the MYRA API
func (api *API) UpdateSettingsPartialContext(ctx context.Context, settings map[string]any, domainId int, subDomainName string) (any, error) {
	if _, ok := api.methods["updateSettingsPartial"]; !ok {
		return nil, fmt.Errorf("passed action [%s] is not supported", "updateSettingsPartial")
	}

	definition := api.methods["updateSettingsPartial"]
	definition.Action = fmt.Sprintf(definition.Action, domainId, subDomainName)

	result, err := api.call(ctx, definition, settings)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateSettingsPartial is equivalent to UpdateSettingsPartialContext with context.Background().
//
// Deprecated: use UpdateSettingsPartialContext.
func (api *API) UpdateSettingsPartial(settings map[string]any, domainId int, subDomainName string) (any, error) {
	return api.UpdateSettingsPartialContext(context.Background(), settings, domainId, subDomainName)
}

// decodeSettingsUpdateResponse decodes the answer of a settings update (subdomain and tag
// settings, typed and partial). The API echoes the submitted attributes that are not null in
// data[0]; it does not return the settings stored on the subdomain or tag. When every
// submitted attribute is null (or none was sent), PHP encodes the empty map as a JSON array
// and the API answers "data":[[]]. This decoder treats that empty array as an empty object,
// so a successful update does not fail with a decoding error.
func decodeSettingsUpdateResponse(resp *http.Response, definition APIMethod) (any, error) {
	res, err := decodeBaseResponse(resp)
	if err != nil {
		return nil, err
	}

	if len(res.Data) > 0 {
		if list, ok := res.Data[0].([]any); ok && len(list) == 0 {
			res.Data[0] = map[string]any{}
		}
	}

	return prepareResult(*res, definition)
}

// decodeSettingsResponse - custom decode function for settings response. Used in the ListSettings action.
func decodeSettingsResponse(resp *http.Response, definition APIMethod) (any, error) {
	var res Settings
	err := json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// decodeSettingsResponseFull - custom decode function for full settings response. Used in the ListSettingsFull action.
func decodeSettingsResponseFull(resp *http.Response, definition APIMethod) (any, error) {
	var res map[string]any
	err := json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		return nil, err
	}
	return &res, nil
}
