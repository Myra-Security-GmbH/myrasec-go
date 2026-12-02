# Subdomain settings

```go
type Settings struct {
	AccessLog                   *bool    `json:"access_log,omitempty"`
	AntibotPostFlood            *bool    `json:"antibot_post_flood,omitempty"`
	AntibotPostFloodThreshold   int      `json:"antibot_post_flood_threshold,omitempty"`
	AntibotProofOfWork          *bool    `json:"antibot_proof_of_work,omitempty"`
	AntibotProofOfWorkThreshold int      `json:"antibot_proof_of_work_threshold,omitempty"`
	AuthorizationCaching        *bool    `json:"authorization_caching,omitempty"`
	BalancingMethod             string   `json:"balancing_method,omitempty"`
	BlockNotWhitelisted         *bool    `json:"block_not_whitelisted,omitempty"`
	BlockTorNetwork             *bool    `json:"block_tor_network,omitempty"`
	BotBlockAICategory          *bool    `json:"bot_block_ai_category,omitempty"`
	BotCalcFingerprint          *bool    `json:"bot_calc_fingerprint,omitempty"`
	BotCustomerRegex0           string   `json:"bot_customer_regex_0,omitempty"`
	BotCustomerRegex1           string   `json:"bot_customer_regex_1,omitempty"`
	BotCustomerRegex2           string   `json:"bot_customer_regex_2,omitempty"`
	BotExternalSessionID        string   `json:"bot_external_session_id,omitempty"`
	CacheEnabled                *bool    `json:"cache_enabled,omitempty"`
	CacheRevalidate             *bool    `json:"cache_revalidate,omitempty"`
	CDN                         bool     `json:"cdn,omitempty"`
	ClientMaxBodySize           int      `json:"client_max_body_size,omitempty"`
	CookieName                  string   `json:"cookie_name,omitempty"`
	CSPNonce                    *bool    `json:"csp_nonce,omitempty"`
	CSPNoncePSK                 *string  `json:"csp_nonce_psk,omitempty"`
	DiffieHellmanExchange       int      `json:"diffie_hellman_exchange,omitempty"`
	DisableForwardFor           *bool    `json:"disable_forwarded_for,omitempty"`
	EnableOriginSNI             *bool    `json:"enable_origin_sni,omitempty"`
	EnforceCacheTTL             *bool    `json:"enforce_cache_ttl,omitempty"`
	ForwardedForReplacement     string   `json:"forwarded_for_replacement,omitempty"`
	HSTS                        *bool    `json:"hsts,omitempty"`
	HSTSIncludeSubdomains       *bool    `json:"hsts_include_subdomains,omitempty"`
	HSTSMaxAge                  int      `json:"hsts_max_age,omitempty"`
	HSTSPreload                 *bool    `json:"hsts_preload,omitempty"`
	HTTPOriginPort              int      `json:"http_origin_port,omitempty"`
	IgnoreJSessionIDCookie      *bool    `json:"ignore_jsessionid_cookie,omitempty"`
	IgnoreNoCache               *bool    `json:"ignore_nocache,omitempty"`
	ImageOptimization           *bool    `json:"image_optimization,omitempty"`
	IPLock                      *bool    `json:"ip_lock,omitempty"`
	IPv6Active                  *bool    `json:"ipv6_active,omitempty"`
	KeepImageMetadata           []string `json:"keep_image_metadata,omitempty"`
	LimitAllowedHTTPMethod      []string `json:"limit_allowed_http_method,omitempty"`
	LimitTLSVersion             []string `json:"limit_tls_version,omitempty"`
	LogFormat                   string   `json:"log_format,omitempty"`
	MonitoringAlertThreshold    int      `json:"monitoring_alert_threshold,omitempty"`
	MonitoringContactEMail      string   `json:"monitoring_contact_email,omitempty"`
	MonitoringSendAlert         *bool    `json:"monitoring_send_alert,omitempty"`
	MyraSSLHeader               *bool    `json:"myra_ssl_header,omitempty"`
	MyraSSLCertificate          []string `json:"myra_ssl_certificate,omitempty"`
	MyraSSLCertificateKey       []string `json:"myra_ssl_certificate_key,omitempty"`
	NextUpstream                []string `json:"next_upstream,omitempty"`
	OnlyHTTPS                   *bool    `json:"only_https,omitempty"`
	OriginConnectionHeader      string   `json:"origin_connection_header,omitempty"`
	ProxyCacheBypass            string   `json:"proxy_cache_bypass,omitempty"`
	ProxyCacheStale             []string `json:"proxy_cache_stale,omitempty"`
	ProxyConnectTimeout         int      `json:"proxy_connect_timeout,omitempty"`
	ProxyHostHeader             *string  `json:"host_header,omitempty"`
	ProxyReadTimeout            int      `json:"proxy_read_timeout,omitempty"`
	RequestLimitBlock           string   `json:"request_limit_block,omitempty"`
	RequestLimitLevel           int      `json:"request_limit_level,omitempty"`
	RequestLimitReport          *bool    `json:"request_limit_report,omitempty"`
	RequestLimitReportEMail     string   `json:"request_limit_report_email,omitempty"`
	Rewrite                     *bool    `json:"rewrite,omitempty"`
	SourceProtocol              string   `json:"source_protocol,omitempty"`
	Spdy                        *bool    `json:"spdy,omitempty"`
	SSLClientVerify             string   `json:"ssl_client_verify,omitempty"`
	SSLClientCertificate        []string `json:"ssl_client_certificate,omitempty"`
	SSLClientHeaderVerification string   `json:"ssl_client_header_verification,omitempty"`
	SSLClientHeaderFingerprint  string   `json:"ssl_client_header_fingerprint,omitempty"`
	SSLOriginPort               int      `json:"ssl_origin_port,omitempty"`
	WAFAfterWhitelistMatch      *bool    `json:"waf_after_whitelist_match,omitempty"`
	WAFEnable                   *bool    `json:"waf_enable,omitempty"`
	WAFLevelsEnable             []string `json:"waf_levels_enable,omitempty"`
	WAFPolicy                   string   `json:"waf_policy,omitempty"`
}
```

| Field | Type | Description|
|---|---|---|
| AccessLog | *bool | Activate separated access log. An access log from each Myra node delivering your website will be saved. You can download the access log files via sftp from custlogs.myracloud.com. |
| AntibotPostFlood | *bool | Detection of POST floods by using a JavaScript based puzzle. |
| AntibotPostFloodThreshold | int | This parameter determines the frequency how often the puzzle has to be solved. The higher the value the less likely the puzzle needs to be solved. |
| AntibotProofOfWork | *bool | Detection of valid clients by using a JavaScript based puzzle. |
| AntibotProofOfWorkThreshold | int | This parameter determines the frequency how often the puzzle has to be solved. The higher the value the less likely the puzzle needs to be solved. |
| AuthorizationCaching | *bool | Enables or disables caching of responses to requests with an `Authorization` header. The header is not part of the cache key, so a cached response may be served to clients with different or no credentials. Enable it only if the response is identical for all users. See [Settings of optional features](#settings-of-optional-features). |
| BalancingMethod | string | Specifies with which method requests are balanced between upstream servers. The default behavior is the round-robin balancing. The value ip_hash will cause Myra to forward the same client IP always to the same upstream server. The value least_conn will cause Myra to forward the request to the upstream server with least connections. |
| BlockNotWhitelisted | *bool | Block all IPs which are not whitelisted in the IP filter settings. |
| BlockTorNetwork | *bool | Block traffic from the TOR network. |
| BotBlockAICategory | *bool | Block bots classified in the AI category, for example crawlers of AI companies. |
| BotCalcFingerprint | *bool | Calculate a client fingerprint for bot detection. |
| BotCustomerRegex0 | string | First customer defined regular expression used to identify bots. |
| BotCustomerRegex1 | string | Second customer defined regular expression used to identify bots. |
| BotCustomerRegex2 | string | Third customer defined regular expression used to identify bots. |
| BotExternalSessionID | string | Name of the external session identifier (for example a cookie) used to correlate requests of a client. |
| CacheEnabled | *bool | Turn caching on or off. If you enable the cache, you also have to define the objects to be cached in the cache settings. |
| CacheRevalidate | *bool | If enabled, expired cache items will be requested with the additional HTTP header "If-Modified-Since" and "If-None-Match". |
| CDN | bool | ~~Should this subdomain be used as Content Delivery Node (CDN). After enabling the CDN you will be able to create buckets and upload files using the Myra upload API.~~ **NOTE:** This setting is deprecated and has no effect anymore. |
| ClientMaxBodySize | int | Sets the maximum allowed size of the client request body, specified in the “Content-Length” request header field. |
| CookieName | string | Specifies the cookie name when balancing_method is cookie_based. |
| CSPNonce | *bool | Enables or disables the replacement of the CSP nonce PSK with a new random nonce on every delivery. Only text responses whose `Content-Security-Policy` header contains the PSK are changed. Not supported together with Caching 3.x (Brotli). See [CSP nonce settings](#csp-nonce-settings). |
| CSPNoncePSK | *string | The placeholder (PSK) the origin sends instead of a nonce. Sensitive. See [CSP nonce settings](#csp-nonce-settings). |
| DiffieHellmanExchange | int | Defines the size of the Diffie-Hellman key exchange parameters in bits. Please, note that Java 6 and 7 do not support Diffie-Hellman parameters larger than 1024 bits. If your server expects to receive connections from java 6 clients and wants to enable PFS, it must provide a DHE parameter of 1024 bits. |
| DisableForwardFor | *bool | Disable the forwarded for replacement. |
| EnableOriginSNI | *bool | Enable or disable origin SNI. |
| EnforceCacheTTL | *bool | Enforce using given cache TTL settings instead of origin cache information. This will set the Cache-Control header max-age to the given TTL. |
| ForwardedForReplacement | string | Set your own X-Forwarded-For header. |
| HSTS | *bool | Enable HSTS protection for a domain. This will tell browsers to use secure https connections only when interacting with your domain. |
| HSTSIncludeSubdomains | *bool | This will extend the HSTS protection for all subdomains. |
| HSTSMaxAge | int | Specified how long the HSTS header is valid before the browser has to revalidate. |
| HSTSPreload | *bool | Allow the domain to be added to the HSTS preload list used by all major browsers (https://hstspreload.appspot.com/). |
| HTTPOriginPort | int | Allows to set a port for communication with origin via HTTP. |
| IgnoreJSessionIDCookie | *bool | Enables or disables ignoring the `JSESSIONID` cookie for caching. Responses with a `JSESSIONID` cookie are normally not cached. When enabled, the cookie is ignored and the `Cache-Control` headers of the origin are kept. See [Settings of optional features](#settings-of-optional-features). |
| IgnoreNoCache | *bool | If activated, no-cache headers (Cache-Control: [private|no-store|no-cache]) will be ignored. |
| ImageOptimization | *bool | Activate lossless optimization of JPEG and PNG images (recommended setting). |
| IPLock | *bool | Prevent accidental IP address changes if activated. This setting is only available on "domain level" (general domain settings). |
| IPv6Active | *bool | Allow connections via IPv6 to your systems. IPv4 connections will be forwarded in any case. |
| KeepImageMetadata | []string | The image metadata types that image optimization keeps in optimized images: `exif` (camera and capture data), `icc` (color profile) and `xmp` (descriptive and rights data). Metadata that is not listed is removed to save space. An empty list keeps no metadata, even when a parent level keeps some. See [Settings of optional features](#settings-of-optional-features). |
| LimitAllowedHTTPMethod | []string | Not selected HTTP methods will be blocked. |
| LimitTLSVersion | []string | Only selected TLS versions will be used. |
| LogFormat | string | Use a different log format. |
| MonitoringAlertThreshold | int | Errors per minute that must occur until a report is sent. |
| MonitoringContactEMail | string | Email addresses, to which monitoring emails should be send. Multiple addresses are separated with a space. |
| MonitoringSendAlert | *bool | Enables / disables the upstream error reporting. |
| MyraSSLHeader | *bool | Activate the X-Myra-SSL Header, which indicates if a request was received via SSL. |
| MyraSSLCertificate | []string | An SSL Certificate (and chain) to be used to make requests on the origin. When replacing certificates, also send the matching keys in MyraSSLCertificateKey; the marker always preserves the stored keys. |
| MyraSSLCertificateKey | []string | Private keys for MyraSSLCertificate. Write-only on APIs with key redaction enabled: reads return RedactedSettingsPrivateKey. See [Private key settings](#private-key-settings) for rollout requirements. |
| NextUpstream | []string | Specify in which case the current upstream should be marked as "down". The values can be arbitrary combined, expect the value "off". |
| OnlyHTTPS | *bool | If activated, Myra will forward all requests to the origin using HTTPS regardless of the used protocol of the originating request. |
| OriginConnectionHeader | string | Sets the Connection header, which is transmitted to the origin with a request. |
| ProxyCacheBypass | string | Defines the name of the cookie which forces Myra to deliver the response not from cache. The values of the cookie must be not empty or equal to 0 to enable bypassing. |
| ProxyCacheStale | []string | Determines in which cases a stale cached response can be used when an error occurs during communication with your server. The values can be arbitrary combined, expect the value "off". |
| ProxyConnectTimeout | int | Defines a timeout in seconds for establishing a connection with the origin server. The timeout cannot be greater than 60 seconds. |
| ProxyHostHeader | *string | Set your own Proxy Host header. The default value is the current subdomain. |
| ProxyReadTimeout | int | Defines a timeout in seconds for reading a response from the proxied server. The timeout is set only between two successive read operations, not for the transmission of the whole response. |
| RequestLimitBlock | string | If activated, the user has to solve a CAPTCHA after exceeding the configured request limit. |
| RequestLimitLevel | int | Define how many requests are allowed from an IP per minute. If this limit is reached, the IP will be blocked. If request_limit_block is enabled, the user can solve a CAPTCHA to unblock his IP address. |
| RequestLimitReport | *bool | If activated, an email will be send containing blocked ip addresses that exceeded the configured request limit. |
| RequestLimitReportEMail | string | Email addresses, to which request limit emails should be send. Multiple addresses are separated with a space. |
| Rewrite | *bool | Enable automated JavaScript optimization. All JavaScript is collected and executed at the end of the page. This significantly decreases the DOM content loaded time. If not all JavaScript files should be collected you can set the value to "regex" and specify the regex to use while matching filenames in the option "rewrite_regex". |
| SourceProtocol | string | Define which protocol should be used when passing a request to your servers. The value "same" will ensure that the same protocol is used as in the originating request to Myra. The "http" and "https" value will force Myra to always use the specified protocol when connecting. |
| Spdy | *bool | Activate the high performance HTTP/2 protocol. Please note that you have to enable HTTPS for Myra to get HTTP/2 enabled. |
| SSLClientVerify | string | Enables verification of client certificates. |
| SSLClientCertificate | []string | Specifies files with trusted CA certificates in the PEM format used to verify client certificates. |
| SSLClientHeaderVerification | string | The name of the header, which contains the SSL verification status. |
| SSLClientHeaderFingerprint | string | Contains the fingerprint of the certificate, the client used to authenticate itself. |
| SSLOriginPort | int | Allows to set a port for communication with origin via SSL. |
| WAFAfterWhitelistMatch | *bool | Enables or disables the WAF for HTTPS requests that match a whitelist rule. Such requests are normally not checked by the WAF; when enabled, they are inspected by the WAF as well. |
| WAFEnable | *bool | Enables or disables the Web Application Firewall. |
| WAFLevelsEnable | []string | Level of applied Web Application Firewall rules. |
| WAFPolicy | string | Default policy for the Web Application Firewall in case of rule error. |


## Settings of optional features
`AuthorizationCaching`, `IgnoreJSessionIDCookie` and `KeepImageMetadata` belong to features that are not enabled on every API installation.

- While a feature is not enabled, the API leaves its settings out of every answer. The fields then stay `nil` (or empty for `KeepImageMetadata`).
- A request that writes such a setting is refused as a whole with the violation `Unknown attribute` for the setting: the other settings of the same request are not saved either. The update returns it as an `*APIError`.
- An empty `KeepImageMetadata` list differs from an unset one: it keeps no metadata, even when the domain or a tag keeps some. The typed update leaves an empty list out of the request, so send it with the partial update:

```go
_, err := api.UpdateSettingsPartialContext(ctx, map[string]any{
	"keep_image_metadata": []string{},
}, domainId, "www.example.com")
if err != nil {
	log.Fatal(err)
}
```

## Read
The listing operation returns a settings object for the given domainId and subdomain name.

### Example
```go
settings, err := api.ListSettingsContext(ctx, domainId, "www.example.com", nil)
if err != nil {
    log.Fatal(err)
}
```

The listing full operation returns an interface of the settings. To get a map (key, value) of the domain settings you have to convert the structure as shown here:
```go
settingsData, err := api.ListSettingsFullContext(ctx, domainId, "www.example.com", nil)
if err != nil {
	log.Fatal(err)
}
allSettings, _ := settingsData.(*map[string]interface{})
domainSettings := (*allSettings)["domain"]
settingsMap, ok := domainSettings.(map[string]interface{})
```

**Note:** To have a consistent API, the ListSettings function allows to pass a params map. But in fact, no params is used/interpreted on this API request.

## Create/Update/Delete
To create/update/delete (sub)domain settings you have to send a `map[string]interface{}` to update or delete attributes.

To create/update you add the specific attribute to the map with the required value.

To delete an attribute you have to add the attribute with `nil`.

Only attributes in the map will be touched in the api.

The result is a `*map[string]any`. When every attribute in the map was set to `nil`, it is an empty map.

The typed `Settings` struct of the deprecated `UpdateSettingsContext` omits empty strings and nil pointers (`omitempty`), so a stored value of a string attribute such as `bot_customer_regex_0` cannot be cleared through it. Use `UpdateSettingsPartialContext` with `nil` to delete the attribute.
### Example
```go
settingsMap := make(map[string]interface{})
settingsMap["only_https"] = true // update/create
settingsMap["myra_ssl_header"] = nil // delete
s, err = api.UpdateSettingsPartialContext(ctx, settingsMap, domainId, "www.example.com")
if err != nil {
    log.Fatal(err)
}
```

## CSP nonce settings

With `csp_nonce` on, the CDN replaces the PSK (`csp_nonce_psk`) in the `Content-Security-Policy` header and in the response body with a new random nonce on every delivery, so pages with a strict Content Security Policy stay cacheable. The origin sends the PSK instead of a nonce, for example `Content-Security-Policy: script-src 'nonce-!my-placeholder-123!'` and `<script nonce="!my-placeholder-123!">`.

Only text responses whose `Content-Security-Policy` header contains the PSK are changed. Every other response is delivered unchanged, PSK included:

- a response whose `Content-Security-Policy` header does not contain the PSK, even when the body does,
- a PSK in any other header, such as `Content-Security-Policy-Report-Only`. Such a header is never changed, also in a response whose `Content-Security-Policy` header is changed: with the PSK in both headers, visitors get a new nonce in `Content-Security-Policy` and the PSK unchanged in `Content-Security-Policy-Report-Only`,
- a response that is not text,
- a request over plain HTTP: only HTTPS responses are changed.

A PSK that reached a visitor unchanged counts as compromised (see [Sensitivity](#sensitivity)), so the origin should send the PSK only in the `Content-Security-Policy` header and the body of responses that the CDN changes, never in another header. The API accepts both settings only where the CSP nonce feature is enabled. Elsewhere a read leaves them out, so the fields stay `nil`, and a request that writes one of them is refused as a whole with the violation `Unknown attribute`: the other settings of the same request are not saved either.

Both settings inherit independently from the tag and the domain (`ALL-<domainId>.`): a subdomain can switch the replacement on and use the domain's PSK.

### Reading: configured or inherited

`ListSettingsContext` returns the effective values. Where nothing is set on any level, they are the defaults (`false` and an empty PSK), so `false` can be set on this level, inherited or the default. To tell a value configured on this level from an inherited one, use `ListSettingsFullContext`: `domain` holds the values stored on the requested level, `parent` the values it inherits.

```go
settingsData, err := api.ListSettingsFullContext(ctx, domainId, "www.example.com", nil)
if err != nil {
	log.Fatal(err)
}
allSettings, ok := settingsData.(*map[string]any)
if !ok || allSettings == nil {
	log.Fatalf("unexpected answer %T", settingsData)
}
configured, _ := (*allSettings)["domain"].(map[string]any)
inherited, _ := (*allSettings)["parent"].(map[string]any)
_, ownSwitch := configured["csp_nonce"]
_, ownPSK := configured["csp_nonce_psk"]
```

### Writing

| Value sent | `csp_nonce` | `csp_nonce_psk` |
| --- | --- | --- |
| key omitted | unchanged | unchanged |
| `true` / `false` | on / off on this level | - |
| a PSK | - | set or rotated on this level |
| `nil` (partial update only) | back to inherit | back to inherit (see the refusals below) |
| `""` | refused by the API | back to inherit (see the refusals below) |

Switching off keeps the PSK. Use `UpdateSettingsPartialContext` (or `UpdateTagSettingsPartialContext`): it sends only the keys of the map, so other settings stay as they are, and `nil` sends a subdomain back to inherit.

Do not send a `Settings` value read with `ListSettingsContext` back with the deprecated `UpdateSettingsContext`, not even to change an unrelated setting. Where the feature is enabled, the read always holds both fields with their effective values (or the defaults `false` and `""`), so the update sends them too:

- The inherited PSK is stored on the subdomain itself, so a later rotation on the domain or the tag no longer reaches it.
- `csp_nonce` is stored on the subdomain itself. If it was `false`, a later switch-on on the domain or a tag no longer reaches the subdomain: the origin then sends the PSK and this subdomain delivers it unchanged.
- On a subdomain that still sets the nonce through a manual configuration, the API refuses the whole request, because it contains the CSP nonce settings.

```go
// enable with a PSK
_, err := api.UpdateSettingsPartialContext(ctx, map[string]any{"csp_nonce": true, "csp_nonce_psk": "!my-placeholder-123!"}, domainId, "www.example.com")

// rotate the PSK only
_, err = api.UpdateSettingsPartialContext(ctx, map[string]any{"csp_nonce_psk": "!my-placeholder-456!"}, domainId, "www.example.com")

// switch off on this level
_, err = api.UpdateSettingsPartialContext(ctx, map[string]any{"csp_nonce": false}, domainId, "www.example.com")

// back to inherit
_, err = api.UpdateSettingsPartialContext(ctx, map[string]any{"csp_nonce": nil, "csp_nonce_psk": nil}, domainId, "www.example.com")

// domain level
_, err = api.UpdateSettingsPartialContext(ctx, map[string]any{"csp_nonce": true, "csp_nonce_psk": "!my-placeholder-123!"}, domainId, fmt.Sprintf("ALL-%d.", domainId))
```

### PSK format and validation

A PSK starts and ends with `!` and has 8 to 126 characters of `a-z`, `0-9`, `_`, `,` and `-` in between (`myrasec.CSPNoncePSKPattern`). The whole value has to match: it is neither trimmed nor lowercased. The update functions check a PSK before they send anything and return `myrasec.ErrInvalidCSPNoncePSK` for an invalid one; `nil` and `""` are not checked, because they remove the PSK. A partial update encodes `csp_nonce_psk` once, checks the encoded value and sends exactly those bytes, so pointers, `json.RawMessage` and types with their own `MarshalJSON` or `MarshalText` are judged by what goes over the wire. That has two consequences:

- A value that encodes to a JSON string is checked as that string, so a `[]byte` (sent as base64) or a `time.Time` (sent as a timestamp) gets `myrasec.ErrInvalidCSPNoncePSK`.
- A value that encodes to `null`, such as a nil pointer, a nil slice or a nil map, sends the level back to inherit.

A value that cannot be encoded or is not sent as a JSON string or `null` is refused with `myrasec.ErrInvalidCSPNoncePSKType`, which names its Go type. The encoder's own error is not passed on, because it can contain the value. `myrasec.ValidateCSPNoncePSK` runs the same check on its own. The error never contains the PSK.

The API also refuses, as an `*myrasec.APIError` with violations:

- switching the replacement on where no PSK applies (`csp_nonce_psk`),
- removing the PSK of the level itself (`""` or `nil`) while the replacement stays on there and no other level provides a PSK (`csp_nonce_psk`),
- removing a domain or tag PSK that a subdomain with the replacement on still uses (`csp_nonce_psk`),
- switching the replacement on for a subdomain that uses Caching 3.x (Brotli), on the subdomain itself or through the domain or a tag (`csp_nonce`),
- any change of `csp_nonce` or `csp_nonce_psk` for a subdomain that still sets the nonce through a manual configuration (`csp_nonce`),
- deleting a settings tag that carries CSP nonce settings, or assigning it to or removing it from a subdomain, when a subdomain would then have the replacement on without a PSK or together with Caching 3.x (Brotli). The tag update or delete returns the violation for the tag's assignments.

### Sensitivity

Anyone who knows the PSK can give injected markup a valid nonce. Generate it randomly with at least 32 characters and treat it like a password: never log it or put it in error messages.

The edge configuration may change only while no response carries a PSK, because the edges load a new configuration at different times. A PSK that reached a visitor unchanged counts as compromised and must never be used again. To rotate the PSK:

1. Let every origin server serve its policy without the PSK (header and body), clear the cache and wait until it took effect.
2. Save the new PSK and wait until the configuration build is done for every affected subdomain and has reached the edges.
3. Put the new PSK on the origin, header and body in one deploy.

Switch the replacement off only after the origin serves its policy without the PSK and the cache is cleared. Switching it on again keeps the stored PSK: do that only if that PSK was never sent to a visitor unchanged, otherwise save a new PSK first. The settings descriptions in the MYRA API documentation describe the build status checks for step 2.

## Private key settings

The following marker contract requires an API deployment with private key redaction enabled. Installing this SDK does not enable it on the server. Older API deployments return actual private keys and may store a fabricated `<redacted>` value literally. Only send a marker back to an API that returned it; never replace a key with this constant locally.

On supporting deployments, `myra_ssl_certificate_key` is write-only. Reads return the single element `["<redacted>"]` whenever a key applies, whether stored at this level or inherited, regardless of how many keys are stored. When no key applies, the field stays empty. The marker does not preserve the key count and cannot be paired with certificates by index. `RedactedSettingsPrivateKey` identifies this marker. It contains no key material and cannot be used as a private key.

Sending the server-supplied marker back preserves the stored keys, so updating another setting does not require entering them again. The marker is valid only as the single element: appending a new key to it is rejected. To replace keys, send the complete new set without the marker. When replacing `MyraSSLCertificate`, send the matching keys too: the marker always preserves the stored keys, even when the certificates change.

With `UpdateSettingsPartialContext`, `"myra_ssl_certificate_key": nil` removes the stored setting so inherited keys apply again. An explicit `[]string{}` creates an empty override that shadows inherited keys. Omitting the field preserves it. The typed `Settings` struct uses `omitempty`, so nil and empty slices there are omitted rather than changing the setting.
